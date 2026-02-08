<script setup lang="ts">
import { ref, watch } from 'vue'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { Button } from '@/components/ui/button'
import { Label } from '@/components/ui/label'
import { Checkbox } from '@/components/ui/checkbox'
import { type Role, useIamStore } from '@/stores/iamStore'
import { storeToRefs } from 'pinia'
import { Separator } from '@/components/ui/separator'

const props = defineProps<{
  open: boolean
  role: Role | null
}>()

const emit = defineEmits<{
  (e: 'update:open', value: boolean): void
}>()

const store = useIamStore()
const { resources } = storeToRefs(store)

// Map resourceId -> actions[]
const selectedPermissions = ref<Record<string, string[]>>({})

watch(() => props.open, (newOpen) => {
    if (newOpen && props.role) {
        // Initialize state from prop
        const perms: Record<string, string[]> = {}
        props.role.permissions.forEach(p => {
            perms[p.resourceId] = [...p.actions]
        })
        selectedPermissions.value = perms
    }
})

// Helper to get available actions for a resource
const getAvailableActions = (resourceId: string): string[] => {
    const resource = resources.value.find(r => r.id === resourceId)
    return resource?.actions || ['read', 'write', 'delete']
}

const onSave = () => {
    if (props.role) {
        // Convert map back to array
        const permissions = Object.entries(selectedPermissions.value).map(([resourceId, actions]) => ({
            resourceId,
            actions
        })).filter(p => p.actions.length > 0)
        
        store.updateRole(props.role.id, { permissions })
        emit('update:open', false)
    }
}

const toggleAction = (resourceId: string, action: string) => {
    if (!selectedPermissions.value[resourceId]) {
        selectedPermissions.value[resourceId] = []
    }
    
    if (selectedPermissions.value[resourceId].includes(action)) {
        selectedPermissions.value[resourceId] = selectedPermissions.value[resourceId].filter(a => a !== action)
    } else {
        selectedPermissions.value[resourceId].push(action)
    }
}

const isActionSelected = (resourceId: string, action: string) => {
    return selectedPermissions.value[resourceId]?.includes(action) || false
}
</script>

<template>
  <Dialog :open="open" @update:open="(val) => emit('update:open', val)">
    <DialogContent class="sm:max-w-[600px] max-h-[80vh] flex flex-col">
      <DialogHeader>
        <DialogTitle>Manage Permissions</DialogTitle>
        <DialogDescription>
          Configure permissions for {{ role?.name }}
        </DialogDescription>
      </DialogHeader>

      <div class="flex-1 overflow-y-auto py-4">
        <div v-for="resource in resources" :key="resource.id" class="mb-6 last:mb-0">
             <div class="font-medium mb-2">{{ resource.name }} <span class="text-muted-foreground text-sm">({{ resource.type }})</span></div>
             <div class="flex flex-wrap gap-4">
                 <div v-for="action in getAvailableActions(resource.id)" :key="action" class="flex items-center space-x-2">
                    <Checkbox 
                        :id="`${resource.id}-${action}`" 
                        :checked="isActionSelected(resource.id, action)"
                        @update:checked="toggleAction(resource.id, action)"
                    />
                    <Label :for="`${resource.id}-${action}`" class="capitalize">{{ action }}</Label>
                </div>
             </div>
             <Separator class="mt-4" />
        </div>
      </div>

      <DialogFooter class="mt-auto">
        <Button @click="onSave">Save changes</Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
