<script setup lang="ts">
import { computed, watch } from 'vue'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import {
  FormControl,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import { Button } from '@/components/ui/button'
import { useForm } from 'vee-validate'
import { toTypedSchema } from '@vee-validate/zod'
import * as z from 'zod'
import { type User, useIamStore } from '@/stores/iamStore'

const props = defineProps<{
  open: boolean
  user: User | null
}>()

const emit = defineEmits<{
  (e: 'update:open', value: boolean): void
}>()

const store = useIamStore()

const formSchema = toTypedSchema(z.object({
  name: z.string().min(2).max(50),
  email: z.string().email(),
}))

const form = useForm({
  validationSchema: formSchema,
})

const isEditing = computed(() => !!props.user)

watch(() => props.open, (newOpen) => {
    if (newOpen) {
        if (props.user) {
            form.setValues({
                name: props.user.name,
                email: props.user.email,
            })
        } else {
            form.resetForm()
        }
    }
})

const onSubmit = form.handleSubmit((values) => {
  if (isEditing.value && props.user) {
    store.updateUser(props.user.id, values)
  } else {
    store.addUser({
        ...values,
        groupIds: [],
        roleIds: []
    })
  }
  emit('update:open', false)
})
</script>

<template>
  <Dialog :open="open" @update:open="(val) => emit('update:open', val)">
    <DialogContent class="sm:max-w-[425px]">
      <DialogHeader>
        <DialogTitle>{{ isEditing ? 'Edit User' : 'Add User' }}</DialogTitle>
        <DialogDescription>
          Make changes to your user here. Click save when you're done.
        </DialogDescription>
      </DialogHeader>

      <form @submit="onSubmit">
          <div class="grid gap-4 py-4">
            <FormField v-slot="{ componentField }" name="name">
                <FormItem>
                    <FormLabel>Name</FormLabel>
                    <FormControl>
                    <Input type="text" placeholder="John Doe" v-bind="componentField" />
                    </FormControl>
                    <FormMessage />
                </FormItem>
            </FormField>

             <FormField v-slot="{ componentField }" name="email">
                <FormItem>
                    <FormLabel>Email</FormLabel>
                    <FormControl>
                    <Input type="email" placeholder="john@example.com" v-bind="componentField" />
                    </FormControl>
                    <FormMessage />
                </FormItem>
            </FormField>
          </div>

          <DialogFooter>
            <Button type="submit">Save changes</Button>
          </DialogFooter>
      </form>
    </DialogContent>
  </Dialog>
</template>
