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
import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar'

const props = defineProps<{
  open: boolean
  group: Group | null
}>()

const emit = defineEmits<{
  (e: 'update:open', value: boolean): void
}>()

const store = useIamStore()
const { users } = storeToRefs(store)
const selectedUserIds = ref<string[]>([])

watch(() => props.open, (newOpen) => {
    if (newOpen && props.group) {
        selectedUserIds.value = [...props.group.userIds]
    }
})

const onSave = () => {
    if (props.group) {
        store.updateGroup(props.group.id, { userIds: selectedUserIds.value })
        emit('update:open', false)
    }
}

const toggleUser = (userId: string) => {
    if (selectedUserIds.value.includes(userId)) {
        selectedUserIds.value = selectedUserIds.value.filter(id => id !== userId)
    } else {
        selectedUserIds.value.push(userId)
    }
}

const getInitials = (name: string) => {
  return name
    .split(' ')
    .map(n => n[0])
    .join('')
    .toUpperCase()
    .slice(0, 2)
}
</script>

<template>
  <Dialog :open="open" @update:open="(val) => emit('update:open', val)">
    <DialogContent class="sm:max-w-[425px]">
      <DialogHeader>
        <DialogTitle>Manage Members</DialogTitle>
        <DialogDescription>
          Select members for {{ group?.name }}
        </DialogDescription>
      </DialogHeader>

      <div class="grid gap-4 py-4 max-h-[300px] overflow-y-auto">
        <div v-for="user in users" :key="user.id" class="flex items-center space-x-2 p-2 rounded hover:bg-accent/50">
            <Checkbox 
                :id="user.id" 
                :checked="selectedUserIds.includes(user.id)"
                @update:checked="toggleUser(user.id)"
            />
            <div class="flex items-center gap-2 flex-1">
                 <Avatar class="h-6 w-6">
                  <AvatarImage :src="user.avatar || ''" :alt="user.name" />
                  <AvatarFallback class="text-xs">{{ getInitials(user.name) }}</AvatarFallback>
                </Avatar>
                <Label :for="user.id" class="cursor-pointer">{{ user.name }}</Label>
            </div>
            
        </div>
      </div>

      <DialogFooter>
        <Button @click="onSave">Save changes</Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
