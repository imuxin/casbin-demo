<script setup lang="ts">
import { watch, computed } from 'vue'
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
import { type Resource, useIamStore } from '@/stores/iamStore'

const props = defineProps<{
  open: boolean
  resource: Resource | null
}>()

const emit = defineEmits<{
  (e: 'update:open', value: boolean): void
}>()

const store = useIamStore()

const formSchema = toTypedSchema(z.object({
  name: z.string().min(2).max(50),
  type: z.string().min(2).max(20),
  actions: z.string().min(1, 'At least one action is required'),
}))

const form = useForm({
  validationSchema: formSchema,
})

const isEditing = computed(() => !!props.resource)

watch(() => props.open, (newOpen) => {
    if (newOpen) {
        if (props.resource) {
            form.setValues({
                name: props.resource.name,
                type: props.resource.type,
                actions: props.resource.actions.join(', '),
            })
        } else {
            form.resetForm()
            form.setValues({
                actions: 'read, write, delete'
            })
        }
    }
})

const onSubmit = form.handleSubmit((values) => {
  const actionsList = values.actions.split(',').map(a => a.trim()).filter(a => a.length > 0)
  
  if (isEditing.value && props.resource) {
    store.updateResource(props.resource.id, {
        name: values.name,
        type: values.type,
        actions: actionsList,
    })
  } else {
    store.addResource({
        name: values.name,
        type: values.type,
        actions: actionsList,
    })
  }
  emit('update:open', false)
})
</script>

<template>
  <Dialog :open="open" @update:open="(val) => emit('update:open', val)">
    <DialogContent class="sm:max-w-[425px]">
      <DialogHeader>
        <DialogTitle>{{ isEditing ? 'Edit Resource' : 'Add Resource' }}</DialogTitle>
        <DialogDescription>
          Make changes to your resource.
        </DialogDescription>
      </DialogHeader>

      <form @submit="onSubmit">
          <div class="grid gap-4 py-4">
            <FormField v-slot="{ componentField }" name="name">
                <FormItem>
                    <FormLabel>Name</FormLabel>
                    <FormControl>
                    <Input type="text" placeholder="Articles" v-bind="componentField" />
                    </FormControl>
                    <FormMessage />
                </FormItem>
            </FormField>

             <FormField v-slot="{ componentField }" name="type">
                <FormItem>
                    <FormLabel>Type</FormLabel>
                    <FormControl>
                    <Input type="text" placeholder="k8s" v-bind="componentField" />
                    </FormControl>
                    <FormMessage />
                </FormItem>
            </FormField>

             <FormField v-slot="{ componentField }" name="actions">
                <FormItem>
                    <FormLabel>Actions (comma separated)</FormLabel>
                    <FormControl>
                    <Input type="text" placeholder="read, write, delete" v-bind="componentField" />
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
