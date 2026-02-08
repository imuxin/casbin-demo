package main

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/muxin/casbin-demo/pkg/iam"
	"github.com/muxin/casbin-demo/pkg/model"

	"github.com/casbin/casbin/v3"
	gormadapter "github.com/casbin/gorm-adapter/v3"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var (
	db       *gorm.DB
	enforcer *casbin.Enforcer
)

func main() {
	var err error
	// 1. Setup Business Database (SQLite)
	db, err = gorm.Open(sqlite.Open("system.db"), &gorm.Config{})
	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}
	// Migrate schema
	if err := db.AutoMigrate(&model.User{}, &model.Group{}, &model.Role{}, &model.Resource{}, &model.UserRole{}, &model.UserGroup{}, &model.GroupRole{}, &model.RolePermission{}); err != nil {
		panic(err)
	}

	// 2. Setup Casbin
	a, err := gormadapter.NewAdapter("sqlite3", "system.db")
	if err != nil {
		log.Fatalf("error creating adapter: %v", err)
	}

	enforcer, err = casbin.NewEnforcer("model.conf", a)
	if err != nil {
		log.Fatalf("error creating enforcer: %v", err)
	}

	// 3. Register Handlers
	mux := http.NewServeMux()

	// Users
	mux.HandleFunc("GET /api/users", handleListUsers)
	mux.HandleFunc("POST /api/users", handleCreateUser)
	mux.HandleFunc("PUT /api/users/{id}", handleUpdateUser)
	mux.HandleFunc("DELETE /api/users/{id}", handleDeleteUser)
	mux.HandleFunc("POST /api/users/{id}/groups", handleAddUserGroup)
	mux.HandleFunc("DELETE /api/users/{id}/groups/{groupId}", handleRemoveUserGroup)
	mux.HandleFunc("POST /api/users/{id}/roles", handleAddUserRole)
	mux.HandleFunc("DELETE /api/users/{id}/roles/{roleId}", handleRemoveUserRole)

	// Groups
	mux.HandleFunc("GET /api/groups", handleListGroups)
	mux.HandleFunc("POST /api/groups", handleCreateGroup)
	mux.HandleFunc("PUT /api/groups/{id}", handleUpdateGroup)
	mux.HandleFunc("DELETE /api/groups/{id}", handleDeleteGroup)
	mux.HandleFunc("POST /api/groups/{id}/users", handleAddGroupUser)
	mux.HandleFunc("DELETE /api/groups/{id}/users/{userId}", handleRemoveGroupUser)
	mux.HandleFunc("POST /api/groups/{id}/roles", handleAddGroupRole)
	mux.HandleFunc("DELETE /api/groups/{id}/roles/{roleId}", handleRemoveGroupRole)

	// Resources
	mux.HandleFunc("GET /api/resources", handleListResources)
	mux.HandleFunc("POST /api/resources", handleCreateResource)
	mux.HandleFunc("PUT /api/resources/{id}", handleUpdateResource)
	mux.HandleFunc("DELETE /api/resources/{id}", handleDeleteResource)

	// Roles
	mux.HandleFunc("GET /api/roles", handleListRoles)
	mux.HandleFunc("POST /api/roles", handleCreateRole)
	mux.HandleFunc("PUT /api/roles/{id}", handleUpdateRole)
	mux.HandleFunc("DELETE /api/roles/{id}", handleDeleteRole)
	// Role Permissions
	mux.HandleFunc("GET /api/roles/{id}/permissions", handleListRolePermissions)
	mux.HandleFunc("POST /api/roles/{id}/permissions", handleAddRolePermission)
	mux.HandleFunc("PUT /api/roles/{id}/permissions/{permId}", handleUpdateRolePermission)
	mux.HandleFunc("DELETE /api/roles/{id}/permissions/{permId}", handleDeleteRolePermission)

	// Resources (Managed mostly via RolePermissions but we might want a listing if the requirement implies a resource registry)
	// The requirement says "Manage Resource List... create and delete resources".
	// Looking at models, we don't have a specific `Resource` table, just `RolePermission` checking strings.
	// But `RolePermission` has `ResourceType` and `ResourceName`.
	// If the user wants to "Manage Resources", maybe they want a registry of known resources?
	// Or maybe just unique ResourceType/ResourceName pairs from permissions?
	// For now, I will assume we might need a dedicated table or just manage the strings.
	// However, looking at seeded data: `k8s/Service`.
	// The requirement says: "Manage resource list. Create and delete resources. Deleting resource will cascade delete relations."
	// I should probably add a Resource model or just simulate it.
	// Let's check `pkg/model` again explicitly. It does NOT have a Resource model.
	// I will add a simple Resource model representation in the API or just infer it?
	// "Create and delete resources" implies a persistent list.
	// I'll create a `Resource` struct in the server code or just manage it as a concept if I can't change the package model easily (I can, but I should be careful).
	// Actually I can add `type Resource struct` to `pkg/model/types.go` as it seems missing but requested.
	// Let's add it to `pkg/model` first.

	// Middleware
	handler := corsMiddleware(mux)

	log.Println("Server running on :8080")
	if err := http.ListenAndServe(":8080", handler); err != nil {
		log.Fatal(err)
	}
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// Global Sync helper
func triggerSync() {
	if err := iam.RunFullSync(enforcer, db); err != nil {
		log.Printf("Sync error: %v", err)
	}
}

func jsonResponse(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

func errorResponse(w http.ResponseWriter, code int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{"error": message})
}
