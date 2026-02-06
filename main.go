package main

import (
	"fmt"
	"log"
	"os"

	"github.com/muxin/casbin-demo/pkg/iam"
	"github.com/muxin/casbin-demo/pkg/model" // Use the new model package

	"github.com/casbin/casbin/v3"
	gormadapter "github.com/casbin/gorm-adapter/v3"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func main() {
	// 1. Setup Business Database (SQLite)
	os.Remove("system.db") // Reset for demo

	db, err := gorm.Open(sqlite.Open("system.db"), &gorm.Config{})
	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}

	// Auto Migrate Business Tables
	// Note: We use the structs from pkg/model
	err = db.AutoMigrate(
		&model.User{}, &model.Role{}, &model.RolePermission{},
		&model.UserRole{}, &model.ScopeRelation{},
		&model.Group{}, &model.UserGroup{}, &model.GroupRole{},
	)
	if err != nil {
		log.Fatalf("failed to migrate business schema: %v", err)
	}

	// 2. Setup Casbin
	a, err := gormadapter.NewAdapter("sqlite3", "system.db")
	if err != nil {
		log.Fatalf("error creating adapter: %v", err)
	}

	e, err := casbin.NewEnforcer("model.conf", a)
	if err != nil {
		log.Fatalf("error creating enforcer: %v", err)
	}

	// 3. Seed Business Data
	fmt.Println("--- Seeding Business Data ---")

	// Roles
	rAdmin := model.Role{Name: "cluster-admin"}
	rEditor := model.Role{Name: "ns-editor"}
	rOwner := model.Role{Name: "svc-owner"}
	rPlatform := model.Role{Name: "platform-admin"}
	db.Create(&rAdmin)
	db.Create(&rEditor)
	db.Create(&rOwner)
	db.Create(&rPlatform)

	// Users
	uAlice := model.User{Username: "alice"}
	uBob := model.User{Username: "bob"}
	uCarol := model.User{Username: "carol"}
	uDave := model.User{Username: "dave"}

	uEve := model.User{Username: "eve"}     // For Group test
	uFrank := model.User{Username: "frank"} // For Public test
	db.Create(&uAlice)
	db.Create(&uBob)
	db.Create(&uCarol)
	db.Create(&uDave)
	db.Create(&uEve)
	db.Create(&uFrank)

	// Groups
	gDevTeam := model.Group{Name: "dev-team"}
	db.Create(&gDevTeam)

	// User -> Role Bindings
	db.Create(&model.UserRole{UserID: uAlice.ID, RoleID: rAdmin.ID})
	db.Create(&model.UserRole{UserID: uBob.ID, RoleID: rEditor.ID})
	db.Create(&model.UserRole{UserID: uCarol.ID, RoleID: rOwner.ID})
	db.Create(&model.UserRole{UserID: uDave.ID, RoleID: rPlatform.ID})

	// User -> Group Bindings (Eve -> DevTeam)
	db.Create(&model.UserGroup{UserID: uEve.ID, GroupID: gDevTeam.ID})

	// Group -> Role Bindings (DevTeam -> NSEditor)
	db.Create(&model.GroupRole{GroupID: gDevTeam.ID, RoleID: rEditor.ID})

	// Role Permissions (The Core)
	// Cluster Admin: cluster-a, *, k8s/Service, *, read|write
	db.Create(&model.RolePermission{
		RoleID: rAdmin.ID, Cluster: "cluster-a", Namespace: "*",
		ResourceType: "k8s/Service", ResourceName: "*", Actions: "read|write",
	})
	// Namespace Editor: cluster-a, default, k8s/Service, *, read|write
	db.Create(&model.RolePermission{
		RoleID: rEditor.ID, Cluster: "cluster-a", Namespace: "default",
		ResourceType: "k8s/Service", ResourceName: "*", Actions: "read|write",
	})
	// Service Owner: cluster-a, default, k8s/Service, payment, read|write
	db.Create(&model.RolePermission{
		RoleID: rOwner.ID, Cluster: "cluster-a", Namespace: "default",
		ResourceType: "k8s/Service", ResourceName: "payment", Actions: "read|write",
	})
	// Platform Admin: *, *, k8s/Service, *, read|write
	db.Create(&model.RolePermission{
		RoleID: rPlatform.ID, Cluster: "*", Namespace: "*",
		ResourceType: "*", ResourceName: "*", Actions: "read|write|delete",
	})

	// Public Viewer: *, *, k8s/Service, *, read
	rPublic := model.Role{Name: "public-viewer"}
	db.Create(&rPublic)

	db.Create(&model.RolePermission{
		RoleID: rPublic.ID, Cluster: "*", Namespace: "*",
		ResourceType: "*", ResourceName: "*", Actions: "read",
	})

	// Scope Relations (Cluster <-> Namespace)
	db.Create(&model.ScopeRelation{ParentScope: "cluster-a", ChildScope: "cluster-a:default"})
	db.Create(&model.ScopeRelation{ParentScope: "cluster-a", ChildScope: "cluster-a:kube-system"})
	db.Create(&model.ScopeRelation{ParentScope: "cluster-b", ChildScope: "cluster-b:prod"})

	fmt.Println("Business Data Seeded.")

	// 4. Run Sync (The "Translation" Layer)
	fmt.Println("--- Syncing to Casbin ---")
	if err := iam.RunFullSync(e, db); err != nil {
		log.Fatalf("Sync failed: %v", err)
	}

	// 5. Verification
	fmt.Println("--- Verification Start ---")

	// Helper to Verify
	verify := func(sub, dom, obj, act string) {
		fmt.Printf("Check: %s runs %s on %s in %s -> ", sub, act, obj, dom)
		ok, _ := e.Enforce(sub, dom, obj, act)
		if ok {
			fmt.Println("✅ ALLOW")
		} else {
			fmt.Println("❌ DENY")
		}
	}

	// 1. Alice (Cluster Admin) -> cluster-a:default
	verify("alice", "cluster-a:default", "k8s/Service:payment", "write")

	// 2. Bob (NS Editor) -> cluster-a:default
	verify("bob", "cluster-a:default", "k8s/Service:payment", "write")

	// 3. Carol (SVC Owner) -> payment vs other
	verify("carol", "cluster-a:default", "k8s/Service:payment", "write")
	verify("carol", "cluster-a:default", "k8s/Service:other", "write")

	// 4. Dave (Platform Admin) -> cluster-b:prod
	verify("dave", "cluster-b:prod", "k8s/Service:payment", "write")

	// 5. Eve (Group: dev-team -> Role: ns-editor) -> cluster-a:default
	verify("eve", "cluster-a:default", "k8s/Service:payment", "write")

	// 6. Frank (Brand new user, NO roles) -> Default "public-viewer" access
	verify("frank", "cluster-a:default", "k8s/Service:payment", "read")
	verify("frank", "cluster-a:default", "k8s/Service:payment", "write")

	// 7. Get User Aggregated Permissions
	fmt.Println("\n--- Aggregated Permissions ---")
	printPerms := func(u string) {
		perms, err := iam.GetUserAggregatedPermissions(db, u)
		if err != nil {
			fmt.Printf("Error getting perms for %s: %v\n", u, err)
			return
		}
		fmt.Printf("User: %s\n", u)
		for _, p := range perms {
			fmt.Printf("  - %s\n", p)
		}
	}

	printPerms("dave")  // Platform Admin
	printPerms("alice") // Admin
	printPerms("carol") // Owner
	printPerms("eve")   // Group member
	printPerms("frank") // Public only

	// 8. Get User Cluster Permissions
	printClusterPerms := func(u, c string) {
		fmt.Printf("\n--- Cluster Permissions (%s, %s) ---\n", u, c)
		cPerms, err := iam.GetUserClusterPermissions(db, u, c)
		if err != nil {
			fmt.Printf("Error: %v\n", err)
			return
		}
		for _, p := range cPerms {
			fmt.Printf("  - %s\n", p)
		}
	}

	printClusterPerms("dave", "cluster-a")
	printClusterPerms("alice", "cluster-a")
	printClusterPerms("carol", "cluster-a")
	

	// 9. Get User Resource Actions
	fmt.Println("\n--- Resource Actions ---")
	checkActions := func(u, c, ns, rt, rn string) {
		acts, err := iam.GetUserResourceActions(db, u, c, ns, rt, rn)
		if err != nil {
			fmt.Printf("Error: %v\n", err)
			return
		}
		fmt.Printf("User %s on %s/%s in %s:%s -> Actions: [%s]\n", u, rt, rn, c, ns, acts)
	}

	checkActions("alice", "cluster-a", "default", "k8s/Service", "payment") // Cluster Admin -> read|write (from *)
	checkActions("carol", "cluster-a", "default", "k8s/Service", "payment") // Owner -> read|write
	checkActions("carol", "cluster-a", "default", "k8s/Service", "other")   // Owner -> read (from public)
	checkActions("frank", "cluster-a", "default", "k8s/Service", "payment") // Public -> read
}
