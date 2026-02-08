import type { User, Group, Role, Resource } from '@/stores/iamStore'

const API_BASE = 'http://localhost:8080/api'

async function fetchJson<T>(url: string, options?: RequestInit): Promise<T> {
    const fullUrl = `${API_BASE}${url}`
    console.log(`>>> Request: ${options?.method || 'GET'} ${fullUrl}`, options?.body ? JSON.parse(options.body as string) : '')

    const response = await fetch(fullUrl, options)

    if (!response.ok) {
        let errorMessage = `Request failed: ${response.status} ${response.statusText}`
        try {
            const error = await response.json()
            if (error.error) errorMessage = error.error
        } catch (e) {
            // ignore json parse error
        }
        console.error(`<<< Error: ${options?.method || 'GET'} ${fullUrl}`, errorMessage)
        throw new Error(errorMessage)
    }

    // Handle empty responses (like 204 or 200 with no content)
    const text = await response.text()
    const data = (text ? JSON.parse(text) : {}) as T
    console.log(`<<< Response: ${options?.method || 'GET'} ${fullUrl}`, data)
    return data
}

// User API
export const api = {
    // Users
    getUsers: () => fetchJson<any[]>('/users').then(users => users.map(u => ({
        id: String(u.ID),
        name: u.Username,
        email: u.Username + '@example.com', // Mock
        groupIds: u.Groups ? u.Groups.map((g: any) => String(g.ID)) : [],
        roleIds: u.Roles ? u.Roles.map((r: any) => String(r.ID)) : []
    }))),
    createUser: (user: Partial<User>) => fetchJson<any>('/users', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ Username: user.name })
    }),
    updateUser: (id: string, user: Partial<User>) => fetchJson(`/users/${id}`, {
        method: 'PUT',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ Username: user.name })
    }),
    deleteUser: (id: string) => fetchJson(`/users/${id}`, { method: 'DELETE' }),

    // User Relations
    // Note: Backend expects ID in path, but body for adding relations
    addUserGroup: (userId: string, groupId: string) => fetchJson(`/users/${userId}/groups`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ groupId: Number(groupId) })
    }),
    removeUserGroup: (userId: string, groupId: string) => fetchJson(`/users/${userId}/groups/${groupId}`, { method: 'DELETE' }),

    addUserRole: (userId: string, roleId: string) => fetchJson(`/users/${userId}/roles`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ roleId: Number(roleId) })
    }),
    removeUserRole: (userId: string, roleId: string) => fetchJson(`/users/${userId}/roles/${roleId}`, { method: 'DELETE' }),

    // Groups
    getGroups: () => fetchJson<any[]>('/groups').then(groups => groups.map(g => ({
        id: String(g.ID),
        name: g.Name,
        description: '',
        userIds: g.Users ? g.Users.map((u: any) => String(u.ID)) : [],
        roleIds: g.Roles ? g.Roles.map((r: any) => String(r.ID)) : []
    }))),
    createGroup: (group: Partial<Group>) => fetchJson<any>('/groups', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ Name: group.name })
    }),
    updateGroup: (id: string, group: Partial<Group>) => fetchJson(`/groups/${id}`, {
        method: 'PUT',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ Name: group.name, Description: group.description })
    }),
    deleteGroup: (id: string) => fetchJson(`/groups/${id}`, { method: 'DELETE' }),

    // Group Relations
    addGroupUser: (groupId: string, userId: string) => fetchJson(`/groups/${groupId}/users`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ userId: Number(userId) })
    }),
    removeGroupUser: (groupId: string, userId: string) => fetchJson(`/groups/${groupId}/users/${userId}`, { method: 'DELETE' }),
    addGroupRole: (groupId: string, roleId: string) => fetchJson(`/groups/${groupId}/roles`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ roleId: Number(roleId) })
    }),
    removeGroupRole: (groupId: string, roleId: string) => fetchJson(`/groups/${groupId}/roles/${roleId}`, { method: 'DELETE' }),

    // Roles
    getRoles: async () => {
        const roles = await fetchJson<any[]>('/roles')
        // We fetch permissions for each role dynamically
        const rolesWithPerms = await Promise.all(roles.map(async (r: any) => {
            // We'll fetch permissions here.
            // Note: This is N+1, but fine for demo scale. 
            // Ideally valid backend response would include it.
            const perms = await fetchJson<any[]>(`/roles/${r.ID}/permissions`)
            return {
                id: String(r.ID),
                name: r.Name,
                description: '',
                permissions: perms.map((p: any) => ({
                    // Wait, Resource model has ID now. 
                    // Backend RolePermission stores ResourceName and ResourceType string. 
                    // We need to resolve this to Resource ID if possible, or just use Name as key.
                    // The frontend uses `resourceId` to link to Resource object.
                    // IMPORTANT: Backend `RolePermission` does not store ResourceID, only strings.
                    // So we must rely on `ResourceType` + `ResourceName` to match a `Resource`.
                    // Since `Resource` has `Type` and `Name` unique constraint, we can map it.
                    // Ideally we return Type and Name in Permission object.
                    resourceId: `${p.ResourceType}/${p.ResourceName}`, // Composite key? Or we lookup ID?
                    // Let's lookup ID in store.
                    // Here we just return raw data and let store map it?
                    // Let's return raw for now and map in store.
                    resourceType: p.ResourceType,
                    resourceName: p.ResourceName,
                    permissionId: String(p.ID),
                    actions: p.Actions ? p.Actions.split('|') : []
                }))
            }
        }))
        return rolesWithPerms
    },
    createRole: (role: Partial<Role>) => fetchJson<any>('/roles', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ Name: role.name })
    }),
    updateRole: (id: string, role: Partial<Role>) => fetchJson(`/roles/${id}`, {
        method: 'PUT',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ Name: role.name, Description: role.description })
    }),
    deleteRole: (id: string) => fetchJson(`/roles/${id}`, { method: 'DELETE' }),

    // Role Permissions
    addRolePermission: (roleId: string, resourceType: string, resourceName: string, actions: string[]) => {
        return fetchJson(`/roles/${roleId}/permissions`, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({
                ResourceType: resourceType,
                ResourceName: resourceName,
                Actions: actions.join('|'),
                Cluster: 'local', // default
            })
        })
    },
    updateRolePermission: (roleId: string, permissionId: string, actions: string[]) => {
        return fetchJson(`/roles/${roleId}/permissions/${permissionId}`, {
            method: 'PUT',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({
                Actions: actions.join('|')
            })
        })
    },
    deleteRolePermission: (roleId: string, permissionId: string) => fetchJson(`/roles/${roleId}/permissions/${permissionId}`, { method: 'DELETE' }),

    // Resources
    getResources: () => fetchJson<any[]>('/resources').then(resources => resources.map(res => ({
        id: String(res.ID),
        name: res.Name,
        type: res.Type,
        actions: res.Actions ? res.Actions.split('|') : []
    }))),
    createResource: (res: Partial<Resource>) => fetchJson<any>('/resources', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
            Type: res.type,
            Name: res.name,
            Actions: res.actions?.join('|')
        })
    }),
    updateResource: (id: string, res: Partial<Resource>) => fetchJson(`/resources/${id}`, {
        method: 'PUT',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
            Type: res.type,
            Name: res.name,
            Actions: res.actions?.join('|')
        })
    }),
    deleteResource: (id: string) => fetchJson(`/resources/${id}`, { method: 'DELETE' }),
}
