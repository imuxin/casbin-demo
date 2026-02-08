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
import { type Role, useIamStore } from '@/stores/iamStore'

const props = defineProps<{
  open: boolean
  role: Role | null
}>()

const emit = defineEmits<{
  (e: 'update:open', value: boolean): void
}>()

const store = useIamStore()

const formSchema = toTypedSchema(z.object({
  name: z.string().min(2).max(50),
  description: z.string().optional(),
}))

const form = useForm({
  validationSchema: formSchema,
})

const isEditing = computed(() => !!props.role)

watch(() => props.open, (newOpen) => {
    if (newOpen) {
        if (props.role) {
            form.setValues({
                name: props.role.name,
                description: props.role.description,
            })
        } else {
            form.resetForm()
        }
    }
})

const onSubmit = form.handleSubmit((values) => {
  if (isEditing.value && props.role) {
    store.updateRole(props.role.id, {
        name: values.name,
        description: values.description || ''
    })
  } else {
    store.addRole({
        name: values.name,
        description: values.description || '',
        permissions: []
    })
  }
  emit('update:open', false)
})
</script>

<template>
  <Dialog :open="open" @update:open="(val) => emit('update:open', val)">
    <DialogContent class="sm:max-w-[425px]">
      <DialogHeader>
        <DialogTitle>{{ isEditing ? 'Edit Role' : 'Add Role' }}</DialogTitle>
        <DialogDescription>
          Make changes to your role here. Click save when you're done.
        </DialogDescription>
      </DialogHeader>

      <form @submit="onSubmit">
          <div class="grid gap-4 py-4">
            <FormField v-slot="{ componentField }" name="name">
                <FormItem>
                    <FormLabel>Name</FormLabel>
                    <FormControl>
                    <Input type="text" placeholder="Admin" v-bind="componentField" />
                    </FormControl>
                    <FormMessage />
                </FormItem>
            </FormField>

             <FormField v-slot="{ componentField }" name="description">
                <FormItem>
                    <FormLabel>Description</FormLabel>
                    <FormControl>
                    <Input type="text" placeholder="Administrator role" v-bind="componentField" />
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
