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
import { type User, useIamStore } from '@/stores/iamStore'
import { storeToRefs } from 'pinia'

const props = defineProps<{
  open: boolean
  user: User | null
}>()

const emit = defineEmits<{
  (e: 'update:open', value: boolean): void
}>()

const store = useIamStore()
const { groups } = storeToRefs(store)
const selectedGroupIds = ref<string[]>([])

watch(() => props.open, (newOpen) => {
    if (newOpen && props.user) {
        selectedGroupIds.value = [...props.user.groupIds]
    }
})

const onSave = () => {
    if (props.user) {
        store.updateUser(props.user.id, { groupIds: selectedGroupIds.value })
        emit('update:open', false)
    }
}

const toggleGroup = (groupId: string) => {
    if (selectedGroupIds.value.includes(groupId)) {
        selectedGroupIds.value = selectedGroupIds.value.filter(id => id !== groupId)
    } else {
        selectedGroupIds.value.push(groupId)
    }
}
</script>

<template>
  <Dialog :open="open" @update:open="(val) => emit('update:open', val)">
    <DialogContent class="sm:max-w-[425px]">
      <DialogHeader>
        <DialogTitle>Manage Groups</DialogTitle>
        <DialogDescription>
          Select groups for {{ user?.name }}
        </DialogDescription>
      </DialogHeader>

      <div class="grid gap-4 py-4">
        <div v-for="group in groups" :key="group.id" class="flex items-center space-x-2">
            <Checkbox 
                :id="group.id" 
                :checked="selectedGroupIds.includes(group.id)"
                @update:checked="toggleGroup(group.id)"
            />
            <Label :for="group.id">{{ group.name }}</Label>
        </div>
      </div>

      <DialogFooter>
        <Button @click="onSave">Save changes</Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
