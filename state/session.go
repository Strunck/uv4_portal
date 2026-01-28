package state

type Session struct {
	UserID    string
	UserName  string
	AuthToken string
	Base      string
	Role      Role
	Plc       ServerState
}

type Role struct {
	Name  string
	Level Level
}

type Level uint8

const (
	DeniedRole Level = iota
	GuestRole
	UserRole
	ServiceRole
)
