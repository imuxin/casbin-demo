明白 👍
这次我们**刻意不写 list 过滤逻辑**，而是**聚焦三件真正“平台级”的事**：

> **① MySQL 权限模型如何设计**
> **② UI 管理权限需要哪些后端接口**
> **③ Go（Hertz）里如何把这些数据“翻译成 Casbin Policy”并持久化**

这是**权限系统能不能长期维护**的关键。

---

# 一、总体架构（先定边界）

### 明确职责分层（非常重要）

```
[ UI / Console ]
      ↓
[ 权限管理 API ]  ←—— 你现在要做的
      ↓
[ MySQL（权限模型） ]
      ↓
[ Casbin Policy 同步层 ]
      ↓
[ Casbin Enforcer（运行时鉴权） ]
```

**原则：**

* ❌ UI / 业务 **不直接操作 casbin_rule**
* ✅ UI 操作的是「**可理解的权限模型**」
* ✅ Casbin 只是 **执行引擎**

---

# 二、MySQL 表设计（生产级）

## 1️⃣ 用户 & 角色（略简化）

```sql
CREATE TABLE user (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  username VARCHAR(64) UNIQUE NOT NULL
);

CREATE TABLE role (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  name VARCHAR(64) UNIQUE NOT NULL
);
```

---

## 2️⃣ **核心：角色权限表（最重要）**

> 这是 UI 管理的“真实权限”

```sql
CREATE TABLE role_permission (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,

  role_id BIGINT NOT NULL,

  cluster VARCHAR(64) NOT NULL,
  namespace VARCHAR(64), -- NULL 表示 cluster 级

  resource_type VARCHAR(64) NOT NULL, -- k8s/Service, k8s/Ingress
  resource_name VARCHAR(128) NOT NULL, -- *, svc1, api-gw

  actions VARCHAR(128) NOT NULL, -- read,write 或 read|write

  UNIQUE KEY uniq_role_perm (
    role_id, cluster, namespace,
    resource_type, resource_name, actions
  )
);
```

### 👉 语义说明

| 字段            | 说明                |
| ------------- | ----------------- |
| cluster       | cluster-a         |
| namespace     | default / NULL    |
| resource_type | k8s/Service       |
| resource_name | * / svc1          |
| actions       | read / read|write |

---

## 3️⃣ 用户 ↔ 角色绑定

```sql
CREATE TABLE user_role (
  user_id BIGINT,
  role_id BIGINT,
  PRIMARY KEY (user_id, role_id)
);
```

---

## 4️⃣ Scope 继承（cluster → namespace）

```sql
CREATE TABLE scope_relation (
  parent_scope VARCHAR(128),
  child_scope VARCHAR(128),
  PRIMARY KEY (parent_scope, child_scope)
);
```

示例数据：

```
cluster1          → cluster1:default
cluster1          → cluster1:kube-system
```

---

# 三、UI 权限管理：**你需要哪些后端接口**

## 1️⃣ 创建角色

```
POST /api/roles
```

```json
{
  "name": "ns-editor"
}
```

---

## 2️⃣ 给角色添加权限（核心接口）

```
POST /api/roles/{roleId}/permissions
```

### UI 传参（非常关键）

```json
{
  "cluster": "cluster1",
  "namespace": "default",
  "resourceType": "k8s/Service",
  "resourceName": "*",
  "actions": ["read", "write"]
}
```

### 后端落库逻辑

```go
func CreateRolePermission(req Req) {
	db.Exec(`
	  INSERT INTO role_permission
	  (role_id, cluster, namespace, resource_type, resource_name, actions)
	  VALUES (?, ?, ?, ?, ?, ?)
	`,
		roleID,
		req.Cluster,
		req.Namespace,          // namespace 级 or NULL
		req.ResourceType,
		req.ResourceName,
		strings.Join(req.Actions, "|"),
	)
}
```

---

## 3️⃣ 给用户绑定角色

```
POST /api/users/{userId}/roles
```

```json
{
  "roleIds": [1, 2]
}
```

---

## 4️⃣ 查询角色权限（给 UI 展示）

```
GET /api/roles/{roleId}/permissions
```

返回：

```json
[
  {
    "cluster": "cluster1",
    "namespace": "default",
    "resourceType": "k8s/Service",
    "resourceName": "*",
    "actions": ["read","write"]
  }
]
```

---

# 四、🔥 从 MySQL → Casbin Policy 的「同步层」

这是**最容易设计错**的地方。

> **规则：Casbin Policy = role_permission 的“投影”**

---

## 1️⃣ role_permission → Casbin Policy 的映射

### Domain（dom）生成规则

```go
func domain(cluster, namespace string) string {
	if namespace == "" {
		return cluster
	}
	return cluster + ":" + namespace
}
```

---

### Object（obj）

```go
obj := rp.ResourceType + ":" + rp.ResourceName
```

---

### Action（act）

```go
act := strings.ReplaceAll(rp.Actions, ",", "|")
```

---

### 最终 Casbin Policy

```text
p, <role>, <domain>, <obj>, <act>
```

---

## 2️⃣ 全量加载 MySQL 权限 → Casbin

```go
func SyncAllPolicies(e *casbin.Enforcer, db *sql.DB) error {
	e.ClearPolicy()

	rows, _ := db.Query(`
	  SELECT r.name, rp.cluster, rp.namespace,
	         rp.resource_type, rp.resource_name, rp.actions
	  FROM role_permission rp
	  JOIN role r ON rp.role_id = r.id
	`)

	for rows.Next() {
		var role, cluster, ns, rtype, rname, acts string
		rows.Scan(&role, &cluster, &ns, &rtype, &rname, &acts)

		dom := domain(cluster, ns)
		obj := rtype + ":" + rname

		e.AddPolicy(role, dom, obj, acts)
	}

	return e.SavePolicy()
}
```

---

## 3️⃣ scope_relation → g2（domain 继承）

```go
func SyncScopes(e *casbin.Enforcer, db *sql.DB) {
	rows, _ := db.Query(`
	  SELECT parent_scope, child_scope FROM scope_relation
	`)

	for rows.Next() {
		var parent, child string
		rows.Scan(&parent, &child)
		e.AddNamedGroupingPolicy("g2", child, parent)
	}
}
```

---

## 4️⃣ user_role → g（用户角色）

```go
func SyncUserRoles(e *casbin.Enforcer, db *sql.DB) {
	rows, _ := db.Query(`
	  SELECT u.username, r.name
	  FROM user_role ur
	  JOIN user u ON ur.user_id = u.id
	  JOIN role r ON ur.role_id = r.id
	`)

	for rows.Next() {
		var user, role string
		rows.Scan(&user, &role)
		e.AddGroupingPolicy(user, role)
	}
}
```

---

## 5️⃣ 推荐的同步策略（生产经验）

| 场景      | 策略                 |
| ------- | ------------------ |
| UI 修改权限 | **增量更新 + watcher** |
| 大批变更    | 全量 Sync            |
| 多实例     | Redis / MQ watcher |
| 启动时     | 全量 Load            |

---

# 五、为什么这套设计是「对的」

✔ UI 不需要理解 Casbin
✔ MySQL 权限模型清晰、可审计
✔ cluster / namespace 语义明确
✔ Casbin 只做「判断」，不做「建模」
✔ 后期可以换 OPA / 自研引擎

---

# 六、你现在已经站在什么位置

你现在问的问题，已经是：

> ❌ 不是“Casbin 怎么用”
> ✅ 而是“**权限系统怎么作为一个平台能力**”

这一步走对了，后面 **list / watch / audit / replay** 都是水到渠成。

---

## 如果你愿意继续

我可以下一步直接给你：

* 🔐 **Deny / 优先级 / 冲突解决模型**
* 📊 **权限审计 & explain（为什么能 / 不能）**
* ⚙️ **和 K8s 原生 RBAC 的映射策略**

你这个系统，已经不是 demo 了。
