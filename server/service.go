package main

import (
	"github.com/muxin/casbin-demo/pkg/model"
	"gorm.io/gorm"
)

// --- Users ---

func listUsers() ([]model.User, error) {
	var users []model.User
	result := db.Preload("Groups").Preload("Roles").Find(&users)
	return users, result.Error
}

func createUser(u *model.User) error {
	return db.Create(u).Error
}

func updateUser(u *model.User) error {
	return db.Model(u).Updates(u).Error
}

func deleteUser(id uint) error {
	return db.Transaction(func(tx *gorm.DB) error {
		// 1. Delete User
		if err := tx.Delete(&model.User{}, id).Error; err != nil {
			return err
		}
		// 2. Cascade: Delete UserRole bindings
		if err := tx.Where("user_id = ?", id).Delete(&model.UserRole{}).Error; err != nil {
			return err
		}
		// 3. Cascade: Delete UserGroup bindings
		if err := tx.Where("user_id = ?", id).Delete(&model.UserGroup{}).Error; err != nil {
			return err
		}
		return nil
	})
}

func addUserToGroup(userID, groupID uint) error {
	// Check duplicates? GORM unique index handles it if defined, strictly UserGroup has composite PK so it should fail if exists.
	binding := model.UserGroup{UserID: userID, GroupID: groupID}
	return db.Create(&binding).Error
}

func removeUserFromGroup(userID, groupID uint) error {
	return db.Where("user_id = ? AND group_id = ?", userID, groupID).Delete(&model.UserGroup{}).Error
}

func addUserRole(userID, roleID uint) error {
	binding := model.UserRole{UserID: userID, RoleID: roleID}
	return db.Create(&binding).Error
}

func removeUserRole(userID, roleID uint) error {
	return db.Where("user_id = ? AND role_id = ?", userID, roleID).Delete(&model.UserRole{}).Error
}

// --- Groups ---

func listGroups() ([]model.Group, error) {
	var groups []model.Group
	result := db.Preload("Users").Preload("Roles").Find(&groups)
	return groups, result.Error
}

func createGroup(g *model.Group) error {
	return db.Create(g).Error
}

func updateGroup(g *model.Group) error {
	return db.Model(g).Updates(g).Error
}

func deleteGroup(id uint) error {
	return db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Delete(&model.Group{}, id).Error; err != nil {
			return err
		}
		// Cascade: UserGroup
		if err := tx.Where("group_id = ?", id).Delete(&model.UserGroup{}).Error; err != nil {
			return err
		}
		// Cascade: GroupRole
		if err := tx.Where("group_id = ?", id).Delete(&model.GroupRole{}).Error; err != nil {
			return err
		}
		return nil
	})
}

func addGroupRole(groupID, roleID uint) error {
	binding := model.GroupRole{GroupID: groupID, RoleID: roleID}
	return db.Create(&binding).Error
}

func removeGroupRole(groupID, roleID uint) error {
	return db.Where("group_id = ? AND role_id = ?", groupID, roleID).Delete(&model.GroupRole{}).Error
}

// --- Roles ---

func listRoles() ([]model.Role, error) {
	var roles []model.Role
	result := db.Find(&roles)
	return roles, result.Error
}

func createRole(r *model.Role) error {
	return db.Create(r).Error
}

func updateRole(r *model.Role) error {
	return db.Model(r).Updates(r).Error
}

func deleteRole(id uint) error {
	return db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Delete(&model.Role{}, id).Error; err != nil {
			return err
		}
		// Cascade: UserRole
		if err := tx.Where("role_id = ?", id).Delete(&model.UserRole{}).Error; err != nil {
			return err
		}
		// Cascade: GroupRole
		if err := tx.Where("role_id = ?", id).Delete(&model.GroupRole{}).Error; err != nil {
			return err
		}
		// Cascade: RolePermission
		if err := tx.Where("role_id = ?", id).Delete(&model.RolePermission{}).Error; err != nil {
			return err
		}
		return nil
	})
}

func listRolePermissions(roleID uint) ([]model.RolePermission, error) {
	var perms []model.RolePermission
	err := db.Where("role_id = ?", roleID).Find(&perms).Error
	return perms, err
}

func addRolePermission(p *model.RolePermission) error {
	return db.Create(p).Error
}

func updateRolePermission(p *model.RolePermission) error {
	return db.Model(p).Updates(p).Error
}

func deleteRolePermission(id uint) error {
	return db.Delete(&model.RolePermission{}, id).Error
}

// --- Resources ---

func listResources() ([]model.Resource, error) {
	var resources []model.Resource
	err := db.Find(&resources).Error
	return resources, err
}

func createResource(r *model.Resource) error {
	return db.Create(r).Error
}

func updateResource(r *model.Resource) error {
	return db.Model(r).Updates(r).Error
}

func deleteResource(id uint) error {
	return db.Transaction(func(tx *gorm.DB) error {
		var r model.Resource
		if err := tx.First(&r, id).Error; err != nil {
			return err
		}

		if err := tx.Delete(&r).Error; err != nil {
			return err
		}

		// Cascade: Delete RolePermissions that refer to this resource type
		// logic: ResourceType == r.Type
		// Note: We are deleting ALL permissions for this resource type, regardless of ResourceName (instance).
		// This conforms to the idea that if the Resource Type definition is gone, permissions for it might be invalid.
		if err := tx.Where("resource_type = ?", r.Type).Delete(&model.RolePermission{}).Error; err != nil {
			return err
		}
		return nil
	})
}
