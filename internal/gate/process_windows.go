package gate

import (
	"fmt"
	"os/exec"
	"syscall"
	"unsafe"
)

var (
	kernel32                 = syscall.NewLazyDLL("kernel32.dll")
	createJobObject          = kernel32.NewProc("CreateJobObjectW")
	setInformationJobObject  = kernel32.NewProc("SetInformationJobObject")
	assignProcessToJobObject = kernel32.NewProc("AssignProcessToJobObject")
	terminateJobObject       = kernel32.NewProc("TerminateJobObject")
	ntResumeProcess          = syscall.NewLazyDLL("ntdll.dll").NewProc("NtResumeProcess")
)

const (
	jobObjectExtendedLimitInformation = 9
	jobObjectLimitKillOnJobClose      = 0x2000
	processSetQuota                   = 0x0100
	processSuspendResume              = 0x0800
	createSuspended                   = 0x0004
)

// JOBOBJECT_EXTENDED_LIMIT_INFORMATION.
type jobExtendedLimits struct {
	perProcessUserTime, perJobUserTime int64
	limitFlags                         uint32
	minWorkingSet, maxWorkingSet       uintptr
	activeProcessLimit                 uint32
	affinity                           uintptr
	priorityClass, schedulingClass     uint32
	ioCounters                         [6]uint64
	processMemory, jobMemory           uintptr
	peakProcessMemory, peakJobMemory   uintptr
}

// processTree is a job object: Windows ends its processes when the last handle
// closes, so also when hotam itself dies. The command starts suspended and runs
// only once it is in the job, so no child of it can slip out.
type processTree struct {
	cmd *exec.Cmd
	job syscall.Handle
}

// assignToJob is replaced by a test that makes it fail.
var assignToJob = func(job, process syscall.Handle) error {
	if ok, _, err := assignProcessToJobObject.Call(uintptr(job), uintptr(process)); ok == 0 {
		return err
	}
	return nil
}

func newProcessTree(cmd *exec.Cmd) (*processTree, error) {
	job, _, err := createJobObject.Call(0, 0)
	if job == 0 {
		return nil, fmt.Errorf("create a job object: %w", err)
	}
	limits := jobExtendedLimits{limitFlags: jobObjectLimitKillOnJobClose}
	ok, _, err := setInformationJobObject.Call(job, jobObjectExtendedLimitInformation,
		uintptr(unsafe.Pointer(&limits)), unsafe.Sizeof(limits))
	if ok == 0 {
		_ = syscall.CloseHandle(syscall.Handle(job))
		return nil, fmt.Errorf("limit a job object: %w", err)
	}
	if cmd.SysProcAttr == nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{}
	}
	cmd.SysProcAttr.CreationFlags |= createSuspended
	return &processTree{cmd: cmd, job: syscall.Handle(job)}, nil
}

// started takes the suspended process into the job and lets it run.
func (t *processTree) started() error {
	process, err := syscall.OpenProcess(processSetQuota|processSuspendResume|syscall.PROCESS_TERMINATE, false, uint32(t.cmd.Process.Pid))
	if err != nil {
		return fmt.Errorf("open the started process: %w", err)
	}
	defer func() { _ = syscall.CloseHandle(process) }()
	if err := assignToJob(t.job, process); err != nil {
		return fmt.Errorf("take the started process into a job: %w", err)
	}
	if status, _, _ := ntResumeProcess.Call(uintptr(process)); status != 0 {
		return fmt.Errorf("resume the started process: status %#x", status)
	}
	return nil
}

func (t *processTree) kill() { _, _, _ = terminateJobObject.Call(uintptr(t.job), 1) }

func (t *processTree) close() { _ = syscall.CloseHandle(t.job) }
