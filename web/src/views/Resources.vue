<script setup lang="ts">
import { useIamStore, type Resource } from '@/stores/iamStore'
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
import { MoreHorizontal, Plus, Trash2, Pencil, Box } from 'lucide-vue-next'
import { storeToRefs } from 'pinia'
import { ref } from 'vue'
import ResourceDialog from './ResourceDialog.vue'

const store = useIamStore()
const { resources } = storeToRefs(store)

const handleDelete = (id: string) => {
    if (confirm('Are you sure you want to delete this resource? This will remove related permissions from all roles.')) {
        store.deleteResource(id)
    }
}

// Dialog State
const resourceDialogOpen = ref(false)
const selectedResource = ref<Resource | null>(null)

const openAddResource = () => {
    selectedResource.value = null
    resourceDialogOpen.value = true
}

const openEditResource = (resource: Resource) => {
    selectedResource.value = resource
    resourceDialogOpen.value = true
}
</script>

<template>
  <div class="space-y-6">
    <div class="flex items-center justify-between">
      <h1 class="text-3xl font-bold tracking-tight">Resources</h1>
      <Button @click="openAddResource">
        <Plus class="mr-2 h-4 w-4" />
        Add Resource
      </Button>
    </div>

    <div class="rounded-md border">
      <Table>
        <TableHeader>
          <TableRow>
            <TableHead class="w-[200px]">Name</TableHead>
            <TableHead>Type</TableHead>
            <TableHead>Actions</TableHead>
            <TableHead class="w-[80px]">Actions</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          <TableRow v-for="resource in resources" :key="resource.id">
            <TableCell class="font-medium">
              <div class="flex items-center gap-2">
                <Box class="h-4 w-4 text-muted-foreground" />
                {{ resource.name }}
              </div>
            </TableCell>
            <TableCell>
                <Badge variant="outline">{{ resource.type }}</Badge>
            </TableCell>
            <TableCell>
                <div class="flex gap-1 flex-wrap">
                    <Badge variant="secondary" v-for="action in resource.actions" :key="action" class="text-xs">
                        {{ action }}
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
                  <DropdownMenuItem @click="openEditResource(resource)">
                    <Pencil class="mr-2 h-4 w-4" />
                    Edit Resource
                  </DropdownMenuItem>
                  <DropdownMenuSeparator />
                  <DropdownMenuItem class="text-destructive" @click="handleDelete(resource.id)">
                    <Trash2 class="mr-2 h-4 w-4" />
                    Delete Resource
                  </DropdownMenuItem>
                </DropdownMenuContent>
              </DropdownMenu>
            </TableCell>
          </TableRow>
        </TableBody>
      </Table>
    </div>

    <ResourceDialog 
        v-model:open="resourceDialogOpen" 
        :resource="selectedResource" 
    />
  </div>
</template>
