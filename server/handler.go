package main

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/muxin/casbin-demo/pkg/model"
)

// --- Users ---

func handleListUsers(w http.ResponseWriter, r *http.Request) {
	users, err := listUsers()
	if err != nil {
		errorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}
	jsonResponse(w, users)
}

func handleCreateUser(w http.ResponseWriter, r *http.Request) {
	var u model.User
	if err := json.NewDecoder(r.Body).Decode(&u); err != nil {
		errorResponse(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	if err := createUser(&u); err != nil {
		errorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}
	jsonResponse(w, u)
}

func handleUpdateUser(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, _ := strconv.Atoi(idStr)

	var u model.User
	if err := json.NewDecoder(r.Body).Decode(&u); err != nil {
		errorResponse(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	u.ID = uint(id)

	if err := updateUser(&u); err != nil {
		errorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}
	jsonResponse(w, u)
}

func handleDeleteUser(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, _ := strconv.Atoi(idStr)
	if err := deleteUser(uint(id)); err != nil {
		errorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusOK)
}

func handleAddUserGroup(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	userID, _ := strconv.Atoi(idStr)

	type Request struct {
		GroupID uint `json:"groupId"`
	}
	var req Request
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		errorResponse(w, http.StatusBadRequest, "Invalid body")
		return
	}

	if err := addUserToGroup(uint(userID), req.GroupID); err != nil {
		errorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusOK)
}

func handleRemoveUserGroup(w http.ResponseWriter, r *http.Request) {
	userIdStr := r.PathValue("id")
	groupIdStr := r.PathValue("groupId")
	userID, _ := strconv.Atoi(userIdStr)
	groupID, _ := strconv.Atoi(groupIdStr)

	if err := removeUserFromGroup(uint(userID), uint(groupID)); err != nil {
		errorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusOK)
}

func handleAddUserRole(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	userID, _ := strconv.Atoi(idStr)

	type Request struct {
		RoleID uint `json:"roleId"`
	}
	var req Request
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		errorResponse(w, http.StatusBadRequest, "Invalid body")
		return
	}

	if err := addUserRole(uint(userID), req.RoleID); err != nil {
		errorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusOK)
}

func handleRemoveUserRole(w http.ResponseWriter, r *http.Request) {
	userIdStr := r.PathValue("id")
	roleIdStr := r.PathValue("roleId")
	userID, _ := strconv.Atoi(userIdStr)
	roleID, _ := strconv.Atoi(roleIdStr)

	if err := removeUserRole(uint(userID), uint(roleID)); err != nil {
		errorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusOK)
}

// --- Groups ---

func handleListGroups(w http.ResponseWriter, r *http.Request) {
	groups, err := listGroups()
	if err != nil {
		errorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}
	jsonResponse(w, groups)
}

func handleCreateGroup(w http.ResponseWriter, r *http.Request) {
	var g model.Group
	if err := json.NewDecoder(r.Body).Decode(&g); err != nil {
		errorResponse(w, http.StatusBadRequest, "Invalid body")
		return
	}
	if err := createGroup(&g); err != nil {
		errorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}
	jsonResponse(w, g)
}

func handleUpdateGroup(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, _ := strconv.Atoi(idStr)

	var g model.Group
	if err := json.NewDecoder(r.Body).Decode(&g); err != nil {
		errorResponse(w, http.StatusBadRequest, "Invalid body")
		return
	}
	g.ID = uint(id)

	if err := updateGroup(&g); err != nil {
		errorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}
	jsonResponse(w, g)
}

func handleDeleteGroup(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, _ := strconv.Atoi(idStr)
	if err := deleteGroup(uint(id)); err != nil {
		errorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusOK)
}

func handleAddGroupUser(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	groupID, _ := strconv.Atoi(idStr)

	type Request struct {
		UserID uint `json:"userId"`
	}
	var req Request
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		errorResponse(w, http.StatusBadRequest, "Invalid body")
		return
	}
	// Note: Reuse addUserToGroup logic, just direction
	if err := addUserToGroup(req.UserID, uint(groupID)); err != nil {
		errorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusOK)
}

func handleRemoveGroupUser(w http.ResponseWriter, r *http.Request) {
	groupIdStr := r.PathValue("id")
	userIdStr := r.PathValue("userId")
	groupID, _ := strconv.Atoi(groupIdStr)
	userID, _ := strconv.Atoi(userIdStr)

	if err := removeUserFromGroup(uint(userID), uint(groupID)); err != nil {
		errorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusOK)
}

func handleAddGroupRole(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	groupID, _ := strconv.Atoi(idStr)

	type Request struct {
		RoleID uint `json:"roleId"`
	}
	var req Request
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		errorResponse(w, http.StatusBadRequest, "Invalid body")
		return
	}
	if err := addGroupRole(uint(groupID), req.RoleID); err != nil {
		errorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusOK)
}

func handleRemoveGroupRole(w http.ResponseWriter, r *http.Request) {
	groupIdStr := r.PathValue("id")
	roleIdStr := r.PathValue("roleId")
	groupID, _ := strconv.Atoi(groupIdStr)
	roleID, _ := strconv.Atoi(roleIdStr)

	if err := removeGroupRole(uint(groupID), uint(roleID)); err != nil {
		errorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusOK)
}

// --- Roles ---

func handleListRoles(w http.ResponseWriter, r *http.Request) {
	roles, err := listRoles()
	if err != nil {
		errorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}
	jsonResponse(w, roles)
}

func handleCreateRole(w http.ResponseWriter, r *http.Request) {
	var role model.Role
	if err := json.NewDecoder(r.Body).Decode(&role); err != nil {
		errorResponse(w, http.StatusBadRequest, "Body error")
		return
	}
	if err := createRole(&role); err != nil {
		errorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}
	jsonResponse(w, role)
}

func handleUpdateRole(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, _ := strconv.Atoi(idStr)

	var role model.Role
	if err := json.NewDecoder(r.Body).Decode(&role); err != nil {
		errorResponse(w, http.StatusBadRequest, "Body error")
		return
	}
	role.ID = uint(id)

	if err := updateRole(&role); err != nil {
		errorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}
	jsonResponse(w, role)
}

func handleDeleteRole(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, _ := strconv.Atoi(idStr)
	if err := deleteRole(uint(id)); err != nil {
		errorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusOK)
}

func handleListRolePermissions(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, _ := strconv.Atoi(idStr)
	perms, err := listRolePermissions(uint(id))
	if err != nil {
		errorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}
	jsonResponse(w, perms)
}

func handleAddRolePermission(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	roleID, _ := strconv.Atoi(idStr)

	var p model.RolePermission
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		errorResponse(w, http.StatusBadRequest, "Body error")
		return
	}
	p.RoleID = uint(roleID)

	if err := addRolePermission(&p); err != nil {
		errorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}
	jsonResponse(w, p)
}

func handleUpdateRolePermission(w http.ResponseWriter, r *http.Request) {
	// Not strictly requested but good for "Editing role resource permissions"
	permIdStr := r.PathValue("permId")
	permID, _ := strconv.Atoi(permIdStr)

	var p model.RolePermission
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		errorResponse(w, http.StatusBadRequest, "Body error")
		return
	}
	p.ID = uint(permID)

	if err := updateRolePermission(&p); err != nil {
		errorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}
	jsonResponse(w, p)
}

func handleDeleteRolePermission(w http.ResponseWriter, r *http.Request) {
	permIdStr := r.PathValue("permId")
	permID, _ := strconv.Atoi(permIdStr)

	if err := deleteRolePermission(uint(permID)); err != nil {
		errorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusOK)
}

// --- Resources ---

func handleListResources(w http.ResponseWriter, r *http.Request) {
	list, err := listResources()
	if err != nil {
		errorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}
	jsonResponse(w, list)
}

func handleCreateResource(w http.ResponseWriter, r *http.Request) {
	var res model.Resource
	if err := json.NewDecoder(r.Body).Decode(&res); err != nil {
		errorResponse(w, http.StatusBadRequest, "Body error")
		return
	}
	if err := createResource(&res); err != nil {
		errorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}
	jsonResponse(w, res)
}

func handleUpdateResource(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, _ := strconv.Atoi(idStr)

	var res model.Resource
	if err := json.NewDecoder(r.Body).Decode(&res); err != nil {
		errorResponse(w, http.StatusBadRequest, "Body error")
		return
	}
	res.ID = uint(id)

	if err := updateResource(&res); err != nil {
		errorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}
	jsonResponse(w, res)
}

func handleDeleteResource(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, _ := strconv.Atoi(idStr)
	if err := deleteResource(uint(id)); err != nil {
		errorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusOK)
}
