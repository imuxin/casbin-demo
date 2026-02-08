<script setup lang="ts">
import { useIamStore, type Group } from '@/stores/iamStore'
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
import { MoreHorizontal, Plus, Trash2, Pencil, Users, Shield } from 'lucide-vue-next'
import { storeToRefs } from 'pinia'
import { ref } from 'vue'
import GroupDialog from './GroupDialog.vue'
import GroupMembersDialog from './GroupMembersDialog.vue'
import GroupRolesDialog from './GroupRolesDialog.vue'

const store = useIamStore()
const { groups } = storeToRefs(store)

const handleDelete = (id: string) => {
    if (confirm('Are you sure you want to delete this group? This will also remove all user associations.')) {
        store.deleteGroup(id)
    }
}

// Dialog State
const groupDialogOpen = ref(false)
const membersDialogOpen = ref(false)
const rolesDialogOpen = ref(false)
const selectedGroup = ref<Group | null>(null)

const openAddGroup = () => {
    selectedGroup.value = null
    groupDialogOpen.value = true
}

const openEditGroup = (group: Group) => {
    selectedGroup.value = group
    groupDialogOpen.value = true
}

const openManageMembers = (group: Group) => {
    selectedGroup.value = group
    membersDialogOpen.value = true
}

const openManageRoles = (group: Group) => {
    selectedGroup.value = group
    rolesDialogOpen.value = true
}
</script>

<template>
  <div class="space-y-6">
    <div class="flex items-center justify-between">
      <h1 class="text-3xl font-bold tracking-tight">Groups</h1>
      <Button @click="openAddGroup">
        <Plus class="mr-2 h-4 w-4" />
        Add Group
      </Button>
    </div>

    <div class="rounded-md border">
      <Table>
        <TableHeader>
          <TableRow>
            <TableHead class="w-[200px]">Name</TableHead>
            <TableHead>Description</TableHead>
            <TableHead>Members</TableHead>
            <TableHead>Roles</TableHead>
            <TableHead class="w-[80px]">Actions</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          <TableRow v-for="group in groups" :key="group.id">
            <TableCell class="font-medium">
              {{ group.name }}
            </TableCell>
            <TableCell>{{ group.description }}</TableCell>
            <TableCell>
              <Badge variant="secondary">{{ group.userIds.length }} members</Badge>
            </TableCell>
             <TableCell>
              <Badge variant="outline">{{ group.roleIds.length }} roles</Badge>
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
                  <DropdownMenuItem @click="openEditGroup(group)">
                    <Pencil class="mr-2 h-4 w-4" />
                    Edit Group
                  </DropdownMenuItem>
                   <DropdownMenuItem @click="openManageMembers(group)">
                    <Users class="mr-2 h-4 w-4" />
                    Manage Members
                  </DropdownMenuItem>
                   <DropdownMenuItem @click="openManageRoles(group)">
                    <Shield class="mr-2 h-4 w-4" />
                    Manage Roles
                  </DropdownMenuItem>
                  <DropdownMenuSeparator />
                  <DropdownMenuItem class="text-destructive" @click="handleDelete(group.id)">
                    <Trash2 class="mr-2 h-4 w-4" />
                    Delete Group
                  </DropdownMenuItem>
                </DropdownMenuContent>
              </DropdownMenu>
            </TableCell>
          </TableRow>
        </TableBody>
      </Table>
    </div>

    <GroupDialog 
        v-model:open="groupDialogOpen" 
        :group="selectedGroup" 
    />
     <GroupMembersDialog 
        v-model:open="membersDialogOpen" 
        :group="selectedGroup" 
    />
    <GroupRolesDialog 
        v-model:open="rolesDialogOpen" 
        :group="selectedGroup" 
    />
  </div>
</template>
