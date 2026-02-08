<script setup lang="ts">
import { useIamStore, type Role } from '@/stores/iamStore'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { Button } from '@/components/ui/button'
import { Badge } from '@/components/ui/badge'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { MoreHorizontal, Plus, Trash2, Pencil, ShieldCheck } from 'lucide-vue-next'
import { storeToRefs } from 'pinia'
import { ref } from 'vue'
import RoleDialog from './RoleDialog.vue'
import RolePermissionsDialog from './RolePermissionsDialog.vue'

const store = useIamStore()
const { roles, resources } = storeToRefs(store)

const getResourceName = (id: string) => {
    return resources.value.find(r => r.id === id)?.name || id
}

const handleDelete = (id: string) => {
    if (confirm('Are you sure you want to delete this role? This will remove it from all users and groups.')) {
        store.deleteRole(id)
    }
}

// Dialog State
const roleDialogOpen = ref(false)
const permissionsDialogOpen = ref(false)
const selectedRole = ref<Role | null>(null)

const openAddRole = () => {
    selectedRole.value = null
    roleDialogOpen.value = true
}

const openEditRole = (role: Role) => {
    selectedRole.value = role
    roleDialogOpen.value = true
}

const openManagePermissions = (role: Role) => {
    selectedRole.value = role
    permissionsDialogOpen.value = true
}
</script>

<template>
  <div class="space-y-6">
    <div class="flex items-center justify-between">
      <h1 class="text-3xl font-bold tracking-tight">Roles</h1>
      <Button @click="openAddRole">
        <Plus class="mr-2 h-4 w-4" />
        Add Role
      </Button>
    </div>

    <div class="rounded-md border">
      <Table>
        <TableHeader>
          <TableRow>
            <TableHead class="w-[200px]">Name</TableHead>
            <TableHead>Description</TableHead>
            <TableHead>Permissions Overview</TableHead>
            <TableHead class="w-[80px]">Actions</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          <TableRow v-for="role in roles" :key="role.id">
            <TableCell class="font-medium">
              {{ role.name }}
            </TableCell>
            <TableCell>{{ role.description }}</TableCell>
            <TableCell>
              <div class="flex flex-wrap gap-1">
                 <Badge variant="outline" v-for="perm in role.permissions.slice(0, 3)" :key="perm.resourceId">
                    {{ getResourceName(perm.resourceId) }}: {{ perm.actions.join(', ') }}
                 </Badge>
                 <span v-if="role.permissions.length > 3" class="text-xs text-muted-foreground self-center">
                    +{{ role.permissions.length - 3 }} more
                 </span>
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
                  <DropdownMenuItem @click="openEditRole(role)">
                    <Pencil class="mr-2 h-4 w-4" />
                    Edit Role
                  </DropdownMenuItem>
                   <DropdownMenuItem @click="openManagePermissions(role)">
                    <ShieldCheck class="mr-2 h-4 w-4" />
                    Manage Permissions
                  </DropdownMenuItem>
                  <DropdownMenuSeparator />
                  <DropdownMenuItem class="text-destructive" @click="handleDelete(role.id)">
                    <Trash2 class="mr-2 h-4 w-4" />
                    Delete Role
                  </DropdownMenuItem>
                </DropdownMenuContent>
              </DropdownMenu>
            </TableCell>
          </TableRow>
        </TableBody>
      </Table>
    </div>

    <RoleDialog 
        v-model:open="roleDialogOpen" 
        :role="selectedRole" 
    />
     <RolePermissionsDialog 
        v-model:open="permissionsDialogOpen" 
        :role="selectedRole" 
    />
  </div>
</template>
