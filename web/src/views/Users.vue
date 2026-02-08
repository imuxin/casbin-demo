<script setup lang="ts">
import { useIamStore, type User } from '@/stores/iamStore'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { Button } from '@/components/ui/button'
import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar'
import { Badge } from '@/components/ui/badge'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { MoreHorizontal, Plus, Trash2, UserCog, Users as UsersIcon, Shield } from 'lucide-vue-next'
import { storeToRefs } from 'pinia'
import { ref } from 'vue'
import UserDialog from './UserDialog.vue'
import UserGroupsDialog from './UserGroupsDialog.vue'
import UserRolesDialog from './UserRolesDialog.vue'

const store = useIamStore()
const { users, groups, roles } = storeToRefs(store)

const getUserGroups = (groupIds: string[]) => {
  return groupIds.map(id => groups.value.find(g => g.id === id)).filter((g): g is NonNullable<typeof g> => !!g)
}

const getUserRoles = (roleIds: string[]) => {
  return roleIds.map(id => roles.value.find(r => r.id === id)).filter((r): r is NonNullable<typeof r> => !!r)
}

const getInitials = (name: string) => {
  return name
    .split(' ')
    .map(n => n[0])
    .join('')
    .toUpperCase()
    .slice(0, 2)
}

const handleDelete = (id: string) => {
    if (confirm('Are you sure you want to delete this user? This will also remove all their associations.')) {
        store.deleteUser(id)
    }
}

// Dialog State
const userDialogOpen = ref(false)
const groupsDialogOpen = ref(false)
const rolesDialogOpen = ref(false)
const selectedUser = ref<User | null>(null)

const openAddUser = () => {
    selectedUser.value = null
    userDialogOpen.value = true
}

const openEditUser = (user: User) => {
    selectedUser.value = user
    userDialogOpen.value = true
}

const openManageGroups = (user: User) => {
    selectedUser.value = user
    groupsDialogOpen.value = true
}

const openManageRoles = (user: User) => {
    selectedUser.value = user
    rolesDialogOpen.value = true
}
</script>

<template>
  <div class="space-y-6">
    <div class="flex items-center justify-between">
      <h1 class="text-3xl font-bold tracking-tight">Users</h1>
      <Button @click="openAddUser">
        <Plus class="mr-2 h-4 w-4" />
        Add User
      </Button>
    </div>

    <div class="rounded-md border">
      <Table>
        <TableHeader>
          <TableRow>
            <TableHead class="w-[250px]">User</TableHead>
            <TableHead>Email</TableHead>
            <TableHead>Groups</TableHead>
            <TableHead>Roles</TableHead>
            <TableHead class="w-[80px]">Actions</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          <TableRow v-for="user in users" :key="user.id">
            <TableCell class="font-medium">
              <div class="flex items-center gap-3">
                <Avatar>
                  <AvatarImage :src="user.avatar || ''" :alt="user.name" />
                  <AvatarFallback>{{ getInitials(user.name) }}</AvatarFallback>
                </Avatar>
                <span>{{ user.name }}</span>
              </div>
            </TableCell>
            <TableCell>{{ user.email }}</TableCell>
            <TableCell>
              <div class="flex flex-wrap gap-1">
                <Badge variant="secondary" v-for="group in getUserGroups(user.groupIds)" :key="group?.id">
                  {{ group?.name }}
                </Badge>
              </div>
            </TableCell>
             <TableCell>
              <div class="flex flex-wrap gap-1">
                <Badge variant="outline" v-for="role in getUserRoles(user.roleIds)" :key="role?.id">
                   {{ role?.name }}
                </Badge>
              </div>
            </TableCell>
            <TableCell>
              <DropdownMenu>
                <DropdownMenuTrigger as-child>
                  <Button variant="ghost" class="h-8 w-8 p-0">
                    <span class="sr-only">Open menu</span>
                    <MoreHorizontal class="h-4 w-4" />
                  </Button>
                </DropdownMenuTrigger>
                <DropdownMenuContent align="end">
                  <DropdownMenuLabel>Actions</DropdownMenuLabel>
                  <DropdownMenuItem @click="openEditUser(user)">
                    <UserCog class="mr-2 h-4 w-4" />
                    Edit Details
                  </DropdownMenuItem>
                   <DropdownMenuItem @click="openManageGroups(user)">
                    <UsersIcon class="mr-2 h-4 w-4" />
                    Manage Groups
                  </DropdownMenuItem>
                   <DropdownMenuItem @click="openManageRoles(user)">
                    <Shield class="mr-2 h-4 w-4" />
                    Manage Roles
                  </DropdownMenuItem>
                  <DropdownMenuSeparator />
                  <DropdownMenuItem class="text-destructive" @click="handleDelete(user.id)">
                    <Trash2 class="mr-2 h-4 w-4" />
                    Delete User
                  </DropdownMenuItem>
                </DropdownMenuContent>
              </DropdownMenu>
            </TableCell>
          </TableRow>
        </TableBody>
      </Table>
    </div>

    <UserDialog 
        v-model:open="userDialogOpen" 
        :user="selectedUser" 
    />
    <UserGroupsDialog 
        v-model:open="groupsDialogOpen" 
        :user="selectedUser" 
    />
     <UserRolesDialog 
        v-model:open="rolesDialogOpen" 
        :user="selectedUser" 
    />
  </div>
</template>
