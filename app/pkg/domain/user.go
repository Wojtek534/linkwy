package domain

import "slices"

// UserRole is what an account may do on a server.
type UserRole string

// The roles an account can hold.
const (
	UserRoleAdmin UserRole = "admin"
	UserRoleUser  UserRole = "user"
)

// UserRoles lists every UserRole.
var UserRoles = []UserRole{
	UserRoleAdmin,
	UserRoleUser,
}

// IsValid reports whether r is one of the UserRoles.
func (r UserRole) IsValid() bool {
	return slices.Contains(UserRoles, r)
}

// Values returns every UserRole as a plain string, which is how a schema's column lists them.
func (UserRole) Values() []string {
	return Values(UserRoles)
}

// LocalUserEmail is the address of the desktop's one local user, who never signs in: a name no mail can reach.
const LocalUserEmail = "local@linkwy.invalid"
