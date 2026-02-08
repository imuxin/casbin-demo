import { defineStore } from 'pinia'
import { api } from '@/services/api'
import { ref } from 'vue'

export interface User {
    id: string
    name: string
    email: string
    avatar?: string
    groupIds: string[]
    roleIds: string[]
}

export interface Group {
    id: string
    name: string
    description: string
    userIds: string[]
    roleIds: string[]
}

export interface Role {
    id: string
    name: string
    description: string
    permissions: Permission[]
}

export interface Permission {
    resourceId: string // Type/Name
    actions: string[]
    resourceType?: string
    resourceName?: string
    permissionId?: string
}

export interface Resource {
    id: string
    name: string
    type: string
    actions: string[]
}

export const useIamStore = defineStore('iam', () => {
    const users = ref<User[]>([])
    const groups = ref<Group[]>([])
    const roles = ref<Role[]>([])
    const resources = ref<Resource[]>([])
    const loading = ref(false)
    const error = ref<string | null>(null)

    // Initial Load
    const fetchAll = async () => {
        loading.value = true
        try {
            const [u, g, r, res] = await Promise.all([
                api.getUsers(),
                api.getGroups(),
                api.getRoles(),
                api.getResources()
            ])
            users.value = u
            groups.value = g
            roles.value = r
            resources.value = res
        } catch (e: any) {
            error.value = e.message
        } finally {
            loading.value = false
        }
    }

    // --- Users ---
    const addUser = async (user: Omit<User, 'id'>) => {
        const newUser = await api.createUser(user)
        users.value.push({ ...user, id: String(newUser.ID), name: newUser.Username, email: newUser.Username + '@example.com', groupIds: [], roleIds: [] })
    }
    const deleteUser = async (id: string) => {
        await api.deleteUser(id)
        users.value = users.value.filter(u => u.id !== id)
    }
    const updateUser = async (id: string, data: Partial<User>) => {
        await api.updateUser(id, data)
        const index = users.value.findIndex(u => u.id === id)
        if (index !== -1) {
            users.value[index] = { ...users.value[index], ...data }
        }
    }
    // Update relationships
    const addUserGroup = async (userId: string, groupId: string) => {
        await api.addUserGroup(userId, groupId)
        // Optimistic update? Or refresh? Refresh is safer but slower.
        // Let's optimistic update locally for now.
        const user = users.value.find(u => u.id === userId)
        if (user && !user.groupIds.includes(groupId)) user.groupIds.push(groupId)
    }
    const removeUserGroup = async (userId: string, groupId: string) => {
        await api.removeUserGroup(userId, groupId)
        const user = users.value.find(u => u.id === userId)
        if (user) user.groupIds = user.groupIds.filter(id => id !== groupId)
    }
    // Roles
    const addUserRole = async (userId: string, roleId: string) => {
        await api.addUserRole(userId, roleId)
        const user = users.value.find(u => u.id === userId)
        if (user && !user.roleIds.includes(roleId)) user.roleIds.push(roleId)
    }
    const removeUserRole = async (userId: string, roleId: string) => {
        await api.removeUserRole(userId, roleId)
        const user = users.value.find(u => u.id === userId)
        if (user) user.roleIds = user.roleIds.filter(id => id !== roleId)
    }


    // --- Groups ---
    const addGroup = async (group: Omit<Group, 'id'>) => {
        await api.createGroup(group)
        await fetchAll() // Easier to just reload for IDs
    }
    const deleteGroup = async (id: string) => {
        await api.deleteGroup(id)
        groups.value = groups.value.filter(g => g.id !== id)
    }
    const updateGroup = async (id: string, data: Partial<Group>) => {
        await api.updateGroup(id, data)
        const index = groups.value.findIndex(g => g.id === id)
        if (index !== -1) {
            groups.value[index] = { ...groups.value[index], ...data }
        }
    }
    const addGroupUser = async (groupId: string, userId: string) => {
        await api.addGroupUser(groupId, userId)
        // Refresh or optimistic
        const group = groups.value.find(g => g.id === groupId)
        if (group && !group.userIds.includes(userId)) group.userIds.push(userId)
    }
    const removeGroupUser = async (groupId: string, userId: string) => {
        await api.removeGroupUser(groupId, userId)
        const group = groups.value.find(g => g.id === groupId)
        if (group) group.userIds = group.userIds.filter(id => id !== userId)
    }
    // Roles
    const addGroupRole = async (groupId: string, roleId: string) => {
        await api.addGroupRole(groupId, roleId)
        const group = groups.value.find(g => g.id === groupId)
        if (group && !group.roleIds.includes(roleId)) group.roleIds.push(roleId)
    }
    const removeGroupRole = async (groupId: string, roleId: string) => {
        await api.removeGroupRole(groupId, roleId)
        const group = groups.value.find(g => g.id === groupId)
        if (group) group.roleIds = group.roleIds.filter(id => id !== roleId)
    }

    // --- Roles ---
    const addRole = async (role: Omit<Role, 'id'>) => {
        await api.createRole(role)
        await fetchAll()
    }
    const deleteRole = async (id: string) => {
        await api.deleteRole(id)
        roles.value = roles.value.filter(r => r.id !== id)
    }
    const updateRole = async (id: string, data: Partial<Role>) => {
        await api.updateRole(id, data)
        const index = roles.value.findIndex(r => r.id === id)
        if (index !== -1) {
            roles.value[index] = { ...roles.value[index], ...data }
        }
    }
    // Permissions
    const updateRolePermissions = async (roleId: string, perms: Permission[]) => {
        // This is complex. The dialog passes a full list of desired permissions.
        // We need to compare with existing?
        // Or backend supports bulk update? No.
        // Backend has add/update/delete permission.
        // We probably need to see what changed.

        // Simpler approach for demo:
        // 1. Fetch current perms from store (or backend reliable source)
        // 2. Diff and execute adds/removes.

        const role = roles.value.find(r => r.id === roleId)
        if (!role) return

        const currentPerms = role.permissions

        // Items to Add
        for (const p of perms) {
            // Check if exists
            const existing = currentPerms.find(cp => cp.resourceId === p.resourceId)
            if (!existing) {
                // Add new permission entry
                // We need resourceType and Name.
                // Lookup resource.
                const res = resources.value.find(r => r.id === p.resourceId) // Here we assume p.resourceId is the Resource Object ID?
                // Wait, in `RolePermissionsDialog`, we key by `resource.id`.
                // So yes, we have the Resource object ID.
                if (res) {
                    await api.addRolePermission(roleId, res.type, res.name, p.actions)
                }
            } else {
                // Exists, check if actions changed
                // Backend `updateRolePermission` needs `permId` (RolePermission ID).
                // Our `existing` has `permissionId`.
                const actionSet = new Set(p.actions)
                const existingSet = new Set(existing.actions)
                const isSame = actionSet.size === existingSet.size && [...actionSet].every(x => existingSet.has(x))

                if (!isSame && existing.permissionId) {
                    await api.updateRolePermission(roleId, existing.permissionId, p.actions)
                }
            }
        }

        // Items to Remove
        for (const cp of currentPerms) {
            const stillExists = perms.find(p => p.resourceId === cp.resourceId) // Matching by Resource ID
            // Wait, we need to match carefully.
            // frontend `resourceId` in `Permission` should be reliable.
            if (!stillExists && cp.permissionId) {
                await api.deleteRolePermission(roleId, cp.permissionId)
            }
        }

        // Refresh roles to get clean state
        const updatedRoles = await api.getRoles()
        roles.value = updatedRoles
    }


    // --- Resources ---
    const addResource = async (res: Omit<Resource, 'id'>) => {
        await api.createResource(res)
        await fetchAll()
    }
    const deleteResource = async (id: string) => {
        await api.deleteResource(id)
        resources.value = resources.value.filter(r => r.id !== id)
    }
    const updateResource = async (id: string, data: Partial<Resource>) => {
        await api.updateResource(id, data)
        await fetchAll()
    }

    return {
        users,
        groups,
        roles,
        resources,
        loading,
        error,
        fetchAll,
        addUser, deleteUser, updateUser, addUserGroup, removeUserGroup, addUserRole, removeUserRole,
        addGroup, deleteGroup, updateGroup, addGroupUser, removeGroupUser, addGroupRole, removeGroupRole,
        addRole, deleteRole, updateRole,
        updateRolePermissions,
        addResource, deleteResource, updateResource
    }
})
