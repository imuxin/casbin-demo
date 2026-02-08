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
import { type Group, useIamStore } from '@/stores/iamStore'
import { storeToRefs } from 'pinia'

const props = defineProps<{
  open: boolean
  group: Group | null
}>()

const emit = defineEmits<{
  (e: 'update:open', value: boolean): void
}>()

const store = useIamStore()
const { roles } = storeToRefs(store)
const selectedRoleIds = ref<string[]>([])

watch(() => props.open, (newOpen) => {
    if (newOpen && props.group) {
        selectedRoleIds.value = [...props.group.roleIds]
    }
})

const onSave = () => {
    if (props.group) {
        store.updateGroup(props.group.id, { roleIds: selectedRoleIds.value })
        emit('update:open', false)
    }
}

const toggleRole = (roleId: string) => {
    if (selectedRoleIds.value.includes(roleId)) {
        selectedRoleIds.value = selectedRoleIds.value.filter(id => id !== roleId)
    } else {
        selectedRoleIds.value.push(roleId)
    }
}
</script>

<template>
  <Dialog :open="open" @update:open="(val) => emit('update:open', val)">
    <DialogContent class="sm:max-w-[425px]">
      <DialogHeader>
        <DialogTitle>Manage Roles</DialogTitle>
        <DialogDescription>
          Select roles for {{ group?.name }}
        </DialogDescription>
      </DialogHeader>

      <div class="grid gap-4 py-4">
        <div v-for="role in roles" :key="role.id" class="flex items-center space-x-2">
            <Checkbox 
                :id="role.id" 
                :checked="selectedRoleIds.includes(role.id)"
                @update:checked="toggleRole(role.id)"
            />
            <Label :for="role.id">{{ role.name }}</Label>
        </div>
      </div>

      <DialogFooter>
        <Button @click="onSave">Save changes</Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
