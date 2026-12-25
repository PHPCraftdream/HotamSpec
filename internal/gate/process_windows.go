package gate

import (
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
)

const (
	jobObjectExtendedLimitInformation = 9
	jobObjectLimitKillOnJobClose      = 0x2000
	processSetQuota                   = 0x0100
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
// closes, so also when hotam itself dies. Without a job (0) only the command
// itself is killed.
type processTree struct {
	cmd *exec.Cmd
	job syscall.Handle
}

func newProcessTree(cmd *exec.Cmd) *processTree {
	t := &processTree{cmd: cmd}
	job, _, _ := createJobObject.Call(0, 0)
	if job == 0 {
		return t
	}
	limits := jobExtendedLimits{limitFlags: jobObjectLimitKillOnJobClose}
	ok, _, _ := setInformationJobObject.Call(job, jobObjectExtendedLimitInformation,
		uintptr(unsafe.Pointer(&limits)), unsafe.Sizeof(limits))
	if ok == 0 {
		_ = syscall.CloseHandle(syscall.Handle(job))
		return t
	}
	t.job = syscall.Handle(job)
	return t
}

func (t *processTree) started() {
	if t.job == 0 {
		return
	}
	process, err := syscall.OpenProcess(processSetQuota|syscall.PROCESS_TERMINATE, false, uint32(t.cmd.Process.Pid))
	if err != nil {
		return
	}
	defer func() { _ = syscall.CloseHandle(process) }()
	_, _, _ = assignProcessToJobObject.Call(uintptr(t.job), uintptr(process))
}

func (t *processTree) kill() {
	if t.job != 0 {
		_, _, _ = terminateJobObject.Call(uintptr(t.job), 1)
	}
}

func (t *processTree) close() {
	if t.job != 0 {
		_ = syscall.CloseHandle(t.job)
	}
}
