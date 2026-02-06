package iam

import (
	"fmt"
	"strings"

	"github.com/muxin/casbin-demo/pkg/model"

	"gorm.io/gorm"
)

// Helper: Get all effective role IDs for a user
func getRoleIDsForUser(db *gorm.DB, user model.User) ([]uint, error) {
	var roleIDs []uint

	// 1. Direct Roles
	var userRoleIDs []uint
	if err := db.Model(&model.UserRole{}).Where("user_id = ?", user.ID).Pluck("role_id", &userRoleIDs).Error; err != nil {
		return nil, err
	}
	roleIDs = append(roleIDs, userRoleIDs...)

	// 2. Group Roles
	var groupRoleIDs []uint
	if err := db.Table("user_groups").
		Joins("join group_roles on user_groups.group_id = group_roles.group_id").
		Where("user_groups.user_id = ?", user.ID).
		Pluck("group_roles.role_id", &groupRoleIDs).Error; err != nil {
		return nil, err
	}
	roleIDs = append(roleIDs, groupRoleIDs...)

	// 3. Implicit 'public-viewer' Role
	var publicRole model.Role
	if err := db.Where("name = ?", "public-viewer").First(&publicRole).Error; err == nil {
		roleIDs = append(roleIDs, publicRole.ID)
	}

	return roleIDs, nil
}

// GetUserAggregatedPermissions returns a list of "cluster:resource:action" strings
// It ignores specific namespaces and resource names, aggregating by type.
func GetUserAggregatedPermissions(db *gorm.DB, username string) ([]string, error) {
	// 1. Get User ID
	var user model.User
	if err := db.Where("username = ?", username).First(&user).Error; err != nil {
		return nil, err
	}

	// 2. Find all Role IDs for this user
	roleIDs, err := getRoleIDsForUser(db, user)
	if err != nil {
		return nil, err
	}
	if len(roleIDs) == 0 {
		return []string{}, nil
	}

	// 3. Fetch Permissions for these Roles
	type PermRow struct {
		Cluster      string
		ResourceType string
		Actions      string
	}
	var rows []PermRow
	if err := db.Model(&model.RolePermission{}).
		Where("role_id IN ?", roleIDs).
		Select("cluster, resource_type, actions").
		Scan(&rows).Error; err != nil {
		return nil, err
	}

	// 4. Aggregate and Format
	type Triple struct {
		Cluster  string
		Resource string
		Action   string
	}
	var triples []Triple

	seen := make(map[string]bool)

	for _, r := range rows {
		// Actions might be "read|write" or "read"
		actions := strings.Split(strings.ReplaceAll(r.Actions, ",", "|"), "|")

		for _, action := range actions {
			if action == "" {
				continue
			}
			t := Triple{r.Cluster, r.ResourceType, action}
			key := fmt.Sprintf("%s:%s:%s", t.Cluster, t.Resource, t.Action)

			if !seen[key] {
				triples = append(triples, t)
				seen[key] = true
			}
		}
	}

	// Filter subsumed permissions
	var result []string
	for _, t1 := range triples {
		redundant := false
		for _, t2 := range triples {
			if t1 == t2 {
				continue
			}
			// Check if t2 covers t1
			coversCluster := (t2.Cluster == "*" || t2.Cluster == t1.Cluster)
			coversResource := (t2.Resource == "*" || t2.Resource == t1.Resource)
			// Action must match exactly (we already split them)
			coversAction := (t2.Action == t1.Action)

			if coversCluster && coversResource && coversAction {
				redundant = true
				break
			}
		}

		if !redundant {
			result = append(result, fmt.Sprintf("%s:%s:%s", t1.Cluster, t1.Resource, t1.Action))
		}
	}

	return result, nil
}

// GetUserClusterPermissions returns permissions for a specific cluster.
// Returns format: "{ResourceType}:{Actions}"
// Logic: If a permission has cluster="*" OR cluster==targetCluster, it is included.
// Subsumption: If "*:*" exists, it subsumes "Type:Name".
// Logic update: ResourceName is ignored/removed from output. Aggregation is on ResourceType level.
func GetUserClusterPermissions(db *gorm.DB, username, targetCluster string) ([]string, error) {
	// 1. Get User ID
	var user model.User
	if err := db.Where("username = ?", username).First(&user).Error; err != nil {
		return nil, err
	}

	roleIDs, err := getRoleIDsForUser(db, user)
	if err != nil {
		return nil, err
	}
	if len(roleIDs) == 0 {
		return []string{}, nil
	}

	// 2. Fetch Permissions matching cluster
	type PermRow struct {
		Cluster      string
		ResourceType string
		ResourceName string
		Actions      string
	}
	var rows []PermRow
	// We want rules where cluster is * OR cluster is targetCluster
	if err := db.Model(&model.RolePermission{}).
		Where("role_id IN ? AND (cluster = ? OR cluster = '*')", roleIDs, targetCluster).
		Select("cluster, resource_type, resource_name, actions").
		Scan(&rows).Error; err != nil {
		return nil, err
	}

	// 3. Normalize to Tuples
	type Tuple struct {
		ResourceType string
		Action       string
	}
	var tuples []Tuple
	seen := make(map[string]bool)

	for _, r := range rows {
		actions := strings.Split(strings.ReplaceAll(r.Actions, ",", "|"), "|")
		for _, action := range actions {
			if action == "" {
				continue
			}

			t := Tuple{r.ResourceType, action}
			// Key for de-duplication
			key := fmt.Sprintf("%s:%s", t.ResourceType, t.Action)

			if !seen[key] {
				tuples = append(tuples, t)
				seen[key] = true
			}
		}
	}

	// 4. Subsumption Logic
	// Logic: If we have "Type:*" for an action, it subsumes "Type:Name" for that action.
	// Logic: If we have "*:*" for an action, it subsumes ALL resources for that action.

	var finalTuples []Tuple
	for _, t1 := range tuples {
		redundant := false
		for _, t2 := range tuples {
			if t1 == t2 {
				continue
			}

			// Check if t2 covers t1

			// Resource Type coverage
			coversType := (t2.ResourceType == "*" || t2.ResourceType == t1.ResourceType)

			// Action match
			coversAction := (t2.Action == t1.Action)

			if coversType && coversAction {
				redundant = true
				break
			}
		}
		if !redundant {
			finalTuples = append(finalTuples, t1)
		}
	}

	// 5. Format Output: "{ResourceType}:{Action}"
	var result []string
	for _, t := range finalTuples {
		result = append(result, fmt.Sprintf("%s:%s", t.ResourceType, t.Action))
	}
	return result, nil
}

// GetUserResourceActions returns the aggregated actions for a specific resource instance.
// format: "action1|action2"
func GetUserResourceActions(db *gorm.DB, username, cluster, namespace, resType, resName string) (string, error) {
	// 1. Get User
	var user model.User
	if err := db.Where("username = ?", username).First(&user).Error; err != nil {
		return "", err
	}
	roleIDs, err := getRoleIDsForUser(db, user)
	if err != nil {
		return "", err
	}
	if len(roleIDs) == 0 {
		return "", nil
	}

	// 2. Fetch Relevant Rules
	// We need rules that cover this specific access request.
	// Cluster: * OR exact
	// Namespace: "" (cluster-level) OR exact
	// BUT wait, role definition of namespace: "Empty string or NULL implies Cluster level".
	// If a rule has Namespace="default", it ONLY applies to default.
	// If a rule has Namespace="", it applies to the whole cluster (including default)?
	// Usually in RBAC, ClusterRole (ns="") applies to all. Role (ns="x") applies to x.
	// Let's assume standard RBAC:
	// Rule(ns="") covers Request(ns="anything")?
	// OR does Rule(ns="") mean "Cluster Scoped Resources" only?
	// In our `domain()` logic earlier: `cluster:ns`. If ns is empty, `cluster`.
	// Casbin matcher: `g2(r.dom, p.dom)`.
	// Where `p.dom` comes from `domain(rp.Cluster, rp.Namespace)`.
	// If rp.Namespace is empty, p.dom is `cluster`.
	// If r.dom is `cluster:default`.
	// Is `cluster:default` a child of `cluster`? Yes, we seeded ScopeRelation for that!
	// So: Rule with empty NS covers checks in specific NS.

	// So query criteria:
	// Cluster IN (target, *)
	// Namespace IN (target, "") -- Assuming empty implies global/parent.
	// ResourceType IN (target, *)
	// ResourceName IN (target, *)

	var rows []model.RolePermission
	err = db.Where("role_id IN ?", roleIDs).
		Where("cluster = ? OR cluster = '*'", cluster).
		Where("namespace = ? OR namespace = '' OR namespace = '*'", namespace).
		Where("resource_type = ? OR resource_type = '*'", resType).
		Where("resource_name = ? OR resource_name = '*'", resName).
		Find(&rows).Error

	if err != nil {
		return "", err
	}

	// 3. Collect Actions
	actionSet := make(map[string]bool)
	for _, r := range rows {
		acts := strings.Split(strings.ReplaceAll(r.Actions, ",", "|"), "|")
		for _, a := range acts {
			if a != "" {
				actionSet[a] = true
			}
		}
	}

	// 4. Join
	var actions []string
	for a := range actionSet {
		actions = append(actions, a)
	}
	// Sort for deterministic output? Not strictly required but good for tests.
	// Let's just return pipe separated.
	return strings.Join(actions, "|"), nil
}
