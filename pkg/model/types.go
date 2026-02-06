package model

// User ...
type User struct {
	ID       uint   `gorm:"primaryKey"`
	Username string `gorm:"unique;not null"`
}

// Role ...
type Role struct {
	ID   uint   `gorm:"primaryKey"`
	Name string `gorm:"unique;not null"`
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
	ID   uint   `gorm:"primaryKey"`
	Name string `gorm:"unique;not null"`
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
