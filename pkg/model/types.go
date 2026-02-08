package model

// User ...
type User struct {
	ID       uint    `gorm:"primaryKey"`
	Username string  `gorm:"unique;not null"`
	Groups   []Group `gorm:"many2many:user_groups;"`
	Roles    []Role  `gorm:"many2many:user_roles;"`
}

// Role ...
type Role struct {
	ID          uint   `gorm:"primaryKey"`
	Name        string `gorm:"unique;not null"`
	Description string
}

// RolePermission ...
type RolePermission struct {
	ID           uint   `gorm:"primaryKey"`
	RoleID       uint   `gorm:"not null"`
	Cluster      string `gorm:"not null"`
	Namespace    string // Empty string or NULL implies Cluster level
	ResourceType string `gorm:"not null"`
	ResourceName string `gorm:"not null"`
	Actions      string `gorm:"not null"` // "read", "read|write"
}

// UserRole ...
type UserRole struct {
	UserID uint `gorm:"primaryKey"`
	RoleID uint `gorm:"primaryKey"`
}

// Group ...
type Group struct {
	ID          uint   `gorm:"primaryKey"`
	Name        string `gorm:"unique;not null"`
	Description string
	Users       []User `gorm:"many2many:user_groups;"`
	Roles       []Role `gorm:"many2many:group_roles;"`
}

// UserGroup User -> Group
type UserGroup struct {
	UserID  uint `gorm:"primaryKey"`
	GroupID uint `gorm:"primaryKey"`
}

// GroupRole Group -> Role
type GroupRole struct {
	GroupID uint `gorm:"primaryKey"`
	RoleID  uint `gorm:"primaryKey"`
}

// ScopeRelation ...
type ScopeRelation struct {
	ParentScope string `gorm:"primaryKey"`
	ChildScope  string `gorm:"primaryKey"`
}

// Resource ...
type Resource struct {
	ID uint `gorm:"primaryKey"`
	// The requirement says "Deleting resource after cascade delete resource binding relative data".
	// In the existing RolePermission, we have ResourceType and ResourceName.
	// If the user treats "Resource" as a concrete thing, maybe it is (Type, Name) tuple?
	// Or maybe just a registry of Resource Names?
	// "Manage resource list. Create and delete resources."
	// Let's assume a Resource Logic Entity defined by Type and Name?
	// Or maybe just a simple ID/Name for now?
	// The user request says: "Resource Menu -> Manage Resource List. Create/Delete. Cascade delete bindings."
	// Binding is likely RolePermission.
	// RolePermission has `ResourceType` and `ResourceName`.
	// Let's define Resource as just that tuple, or a single string key?
	// Let's go with Type + Name to match RolePermission.
	// User request: "Database Resource table no longer needs Name, only Type and supported actions."
	// Changing Resource to be a ResourceType definition.
	Type    string `gorm:"unique;not null"` // e.g. "k8s"
	Name    string `gorm:"not null"`        // e.g. "Pod"
	Actions string `gorm:"not null"`        // e.g. "read|write|delete"
}
