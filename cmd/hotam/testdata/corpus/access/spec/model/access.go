package model

// Role is what a person may do in the document store.
type Role string

const (
	Viewer Role = "viewer"
	Editor Role = "editor"
	Admin  Role = "admin"
)

// Action is something a person asks to do with a document.
type Action string

const (
	Read   Action = "read"
	Write  Action = "write"
	Delete Action = "delete"
	Share  Action = "share"
)

// grants is the access matrix: the actions each role may take on any document.
var grants = map[Role][]Action{
	Viewer: {Read},
	Editor: {Read, Write, Share},
	Admin:  {Read, Write, Delete, Share},
}

// Request is one person asking to take one action on a document they may own.
type Request struct {
	Role   Role
	Action Action
	Owner  bool
}

// A request is allowed when the role grants the action, or when the owner shares their own document
// not: A request is refused when the role does not grant the action and it is not the owner sharing
func (r Request) Allowed() bool { return granted(r.Role, r.Action) || (r.Owner && r.Action == Share) }

func granted(role Role, action Action) bool {
	for _, a := range grants[role] {
		if a == action {
			return true
		}
	}
	return false
}
