package main

import (
	"fmt"
	"log"

	"os"

	"github.com/casbin/casbin/v3"
	gormadapter "github.com/casbin/gorm-adapter/v3"
	_ "gorm.io/driver/sqlite"
)

func main() {
	// Clean up previous db
	os.Remove("casbin.db")

	// Initialize Gorm adapter with SQLite
	// This will automatically create the database file and tables if they don't exist
	a, err := gormadapter.NewAdapter("sqlite3", "casbin.db")
	if err != nil {
		log.Fatalf("error creating adapter: %v", err)
	}

	// Initialize Casbin Enforcer with the model and adapter
	e, err := casbin.NewEnforcer("model.conf", a)
	if err != nil {
		log.Fatalf("error creating enforcer: %v", err)
	}

	// Load the policy from DB
	err = e.LoadPolicy()
	if err != nil {
		log.Fatalf("error loading policy: %v", err)
	}

	// Clear existing policies to ensure idempotency for this demo
	// In a real application, you wouldn't clear policies on every run
	// but for this demo, we want to start fresh to match the spec
	// Note: In a production scenario, you would manage policies via API or UI
	// instead of hardcoding them in main.
	// For now, let's just make sure we add only if they don't exist or just append.
	// However, simple way is to know we are in a demo mode.
	// Let's print existing rules first
	// rules := e.GetPolicy()
	// fmt.Println("Current Policies:", rules)

	// Add Domain Inheritance (g2)
	// namespace -> cluster
	addPolicySafe(e, "g2", "cluster-a:default", "cluster-a")
	addPolicySafe(e, "g2", "cluster-a:kube-system", "cluster-a")
	addPolicySafe(e, "g2", "cluster-b:prod", "cluster-b")

	// Add Policies (p)
	// Cluster Admin: cluster-admin -> cluster-a -> k8s/Service:* -> (read|write)
	addPolicySafe(e, "p", "cluster-admin", "cluster-a", "k8s/Service:*", "(read|write)")
	// Namespace Editor: ns-editor -> cluster-a:default -> k8s/Service:* -> (read|write)
	addPolicySafe(e, "p", "ns-editor", "cluster-a:default", "k8s/Service:*", "(read|write)")
	// Service Owner: svc-owner -> cluster-a:default -> k8s/Service:payment -> (read|write)
	addPolicySafe(e, "p", "svc-owner", "cluster-a:default", "k8s/Service:payment", "(read|write)")
	// Platform Admin: platform-admin -> * -> k8s/Service:* -> (read|write)
	addPolicySafe(e, "p", "platform-admin", "*", "k8s/Service:*", "(read|write)")

	// Add User-Role Bindings (g)
	addPolicySafe(e, "g", "alice", "cluster-admin")
	addPolicySafe(e, "g", "bob", "ns-editor")
	addPolicySafe(e, "g", "carol", "svc-owner")
	addPolicySafe(e, "g", "dave", "platform-admin")

	// Add User Groups (also using g)
	// Group: dev-team -> Role: ns-editor
	addPolicySafe(e, "g", "dev-team", "ns-editor")
	// User: eve -> Group: dev-team
	addPolicySafe(e, "g", "eve", "dev-team")

	// Save the policy back to DB
	err = e.SavePolicy()
	if err != nil {
		log.Fatalf("error saving policy: %v", err)
	}

	fmt.Println("Policy initialization complete.")
	fmt.Println("Policies:")
	if policies, err := e.GetPolicy(); err == nil {
		for _, p := range policies {
			fmt.Printf("p: %v\n", p)
		}
	}
	fmt.Println("Grouping Policies:")
	if groupingPolicies, err := e.GetGroupingPolicy(); err == nil {
		for _, g := range groupingPolicies {
			fmt.Printf("g: %v\n", g)
		}
	}
	if g2Policies, err := e.GetNamedGroupingPolicy("g2"); err == nil {
		for _, g := range g2Policies {
			fmt.Printf("g2: %v\n", g)
		}
	}

	// Verify "One Real Auth"
	sub := "alice"
	dom := "cluster-a:default"
	obj := "k8s/Service:payment"
	act := "write"

	fmt.Printf("\n--- Verifying Request ---\n")
	fmt.Printf("Subject: %s\n", sub)
	fmt.Printf("Domain:  %s\n", dom)
	fmt.Printf("Object:  %s\n", obj)
	fmt.Printf("Action:  %s\n", act)

	ok, err := e.Enforce(sub, dom, obj, act)
	if err != nil {
		log.Fatalf("error checking permission: %v", err)
	}

	if ok {
		fmt.Println("Result:  ✅ ALLOW")
	} else {
		fmt.Println("Result:  ❌ DENY")
	}

	// Double check Bob (Namespace Editor)
	sub = "bob"
	fmt.Printf("\n--- Verifying Request ---\n")
	fmt.Printf("Subject: %s\n", sub)
	fmt.Printf("Domain:  %s\n", dom)
	fmt.Printf("Object:  %s\n", obj)
	fmt.Printf("Action:  %s\n", act)
	ok, _ = e.Enforce(sub, dom, obj, act)
	if ok {
		fmt.Println("Result:  ✅ ALLOW")
	} else {
		fmt.Println("Result:  ❌ DENY")
	}

	// Double check Carol (Service Owner) on wrong object
	sub = "carol"
	obj = "k8s/Service:other"
	fmt.Printf("\n--- Verifying Request ---\n")
	fmt.Printf("Subject: %s\n", sub)
	fmt.Printf("Domain:  %s\n", dom)
	fmt.Printf("Object:  %s\n", obj)
	fmt.Printf("Action:  %s\n", act)
	ok, _ = e.Enforce(sub, dom, obj, act)
	if ok {
		fmt.Println("Result:  ✅ ALLOW")
	} else {
		fmt.Println("Result:  ❌ DENY") // Should be DENY
	}

	// Verify Dave (Platform Admin) on Cluster A
	sub = "dave"
	dom = "cluster-a:default"
	obj = "k8s/Service:payment"
	fmt.Printf("\n--- Verifying Request ---\n")
	fmt.Printf("Subject: %s\n", sub)
	fmt.Printf("Domain:  %s\n", dom)
	fmt.Printf("Object:  %s\n", obj)
	fmt.Printf("Action:  %s\n", act)
	ok, _ = e.Enforce(sub, dom, obj, act)
	if ok {
		fmt.Println("Result:  ✅ ALLOW")
	} else {
		fmt.Println("Result:  ❌ DENY")
	}

	// Verify Dave (Platform Admin) on Cluster B
	sub = "dave"
	dom = "cluster-b:prod"
	obj = "k8s/Service:payment"
	fmt.Printf("\n--- Verifying Request ---\n")
	fmt.Printf("Subject: %s\n", sub)
	fmt.Printf("Domain:  %s\n", dom)
	fmt.Printf("Object:  %s\n", obj)
	fmt.Printf("Action:  %s\n", act)
	if ok {
		fmt.Println("Result:  ✅ ALLOW")
	} else {
		fmt.Println("Result:  ❌ DENY")
	}

	// Verify Eve (Member of dev-team -> ns-editor)
	// dev-team has ns-editor role on cluster-a:default
	sub = "eve"
	dom = "cluster-a:default"
	obj = "k8s/Service:payment" // ns-editor has access to *
	fmt.Printf("\n--- Verifying Request ---\n")
	fmt.Printf("Subject: %s\n", sub)
	fmt.Printf("Domain:  %s\n", dom)
	fmt.Printf("Object:  %s\n", obj)
	fmt.Printf("Action:  %s\n", act)
	ok, _ = e.Enforce(sub, dom, obj, act)
	if ok {
		fmt.Println("Result:  ✅ ALLOW")
	} else {
		fmt.Println("Result:  ❌ DENY")
	}
}

// addPolicySafe is a helper to add rules only if they don't existing (though AddPolicy handles duplication usually, this is for clarity)
func addPolicySafe(e *casbin.Enforcer, sec string, rules ...string) {
	// e.AddPolicy / AddNamedPolicy / AddGroupingPolicy etc.
	// Casbin AddPolicy is usually safe (returns false if exists)
	var ok bool
	var err error

	if sec == "p" {
		params := make([]interface{}, len(rules))
		for i, v := range rules {
			params[i] = v
		}
		ok, err = e.AddPolicy(params...)
	} else if sec == "g" || sec == "g2" {
		params := make([]interface{}, len(rules))
		for i, v := range rules {
			params[i] = v
		}
		ok, err = e.AddNamedGroupingPolicy(sec, params...)
	}

	if err != nil {
		log.Printf("Error adding policy %v: %v", rules, err)
	} else if !ok {
		// log.Printf("Policy already exists: %v", rules)
	} else {
		fmt.Printf("Added: %s %v\n", sec, rules)
	}
}
