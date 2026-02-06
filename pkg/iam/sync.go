package iam

import (
	"strings"

	"github.com/muxin/casbin-demo/pkg/model"

	"github.com/casbin/casbin/v3"
	"gorm.io/gorm"
)

// domain helper: cluster + namespace -> casbin domain
func domain(cluster, namespace string) string {
	if namespace == "" || namespace == "*" {
		return cluster
	}
	return cluster + ":" + namespace
}

// SyncAllPolicies: RolePermission -> p policies
func SyncAllPolicies(e *casbin.Enforcer, db *gorm.DB) error {
	// 1. Clear existing policies in Casbin
	e.ClearPolicy()

	// 2. Query RolePermission joined with Role
	type Result struct {
		RoleName     string
		Cluster      string
		Namespace    string
		ResourceType string
		ResourceName string
		Actions      string
	}

	var results []Result
	err := db.Table("role_permissions").
		Select("roles.name as role_name, role_permissions.cluster, role_permissions.namespace, role_permissions.resource_type, role_permissions.resource_name, role_permissions.actions").
		Joins("join roles on role_permissions.role_id = roles.id").
		Scan(&results).Error
	if err != nil {
		return err
	}

	for _, r := range results {
		dom := domain(r.Cluster, r.Namespace)
		obj := r.ResourceType + ":" + r.ResourceName
		act := strings.ReplaceAll(r.Actions, ",", "|")
		e.AddPolicy(r.RoleName, dom, obj, act)
	}

	return e.SavePolicy()
}

// SyncScopes: ScopeRelation -> g2 policies (domain inheritance)
func SyncScopes(e *casbin.Enforcer, db *gorm.DB) error {
	var relations []model.ScopeRelation
	if err := db.Find(&relations).Error; err != nil {
		return err
	}
	for _, rel := range relations {
		// g2, child, parent
		e.AddNamedGroupingPolicy("g2", rel.ChildScope, rel.ParentScope)
	}
	return nil
}

// SyncUserRoles: UserRole -> g policies
func SyncUserRoles(e *casbin.Enforcer, db *gorm.DB) error {
	type Result struct {
		Username string
		RoleName string
	}
	var results []Result
	err := db.Table("user_roles").
		Select("users.username, roles.name as role_name").
		Joins("join users on user_roles.user_id = users.id").
		Joins("join roles on user_roles.role_id = roles.id").
		Scan(&results).Error
	if err != nil {
		return err
	}

	for _, r := range results {
		// g, user, role
		e.AddGroupingPolicy(r.Username, r.RoleName)
	}
	return nil
}

// SyncUserGroups: UserGroup -> g policies (user -> group)
func SyncUserGroups(e *casbin.Enforcer, db *gorm.DB) error {
	type Result struct {
		Username  string
		GroupName string
	}
	var results []Result
	err := db.Table("user_groups").
		Select("users.username, groups.name as group_name").
		Joins("join users on user_groups.user_id = users.id").
		Joins("join groups on user_groups.group_id = groups.id").
		Scan(&results).Error
	if err != nil {
		return err
	}

	for _, r := range results {
		// g, user, group
		e.AddGroupingPolicy(r.Username, r.GroupName)
	}
	return nil
}

// SyncGroupRoles: GroupRole -> g policies (group -> role)
func SyncGroupRoles(e *casbin.Enforcer, db *gorm.DB) error {
	type Result struct {
		GroupName string
		RoleName  string
	}
	var results []Result
	err := db.Table("group_roles").
		Select("groups.name as group_name, roles.name as role_name").
		Joins("join groups on group_roles.group_id = groups.id").
		Joins("join roles on group_roles.role_id = roles.id").
		Scan(&results).Error
	if err != nil {
		return err
	}

	for _, r := range results {
		// g, group, role
		e.AddGroupingPolicy(r.GroupName, r.RoleName)
	}
	return nil
}

// RunFullSync orchestrates the sync
func RunFullSync(e *casbin.Enforcer, db *gorm.DB) error {
	if err := SyncAllPolicies(e, db); err != nil {
		return err
	}
	if err := SyncScopes(e, db); err != nil {
		return err
	}
	if err := SyncUserRoles(e, db); err != nil {
		return err
	}
	if err := SyncUserGroups(e, db); err != nil {
		return err
	}
	if err := SyncGroupRoles(e, db); err != nil {
		return err
	}
	return e.SavePolicy()
}
