<script setup lang="ts">
import { onMounted } from 'vue'
import { useIamStore } from '@/stores/iamStore'
import DefaultLayout from '@/components/layout/DefaultLayout.vue'

const store = useIamStore()

onMounted(() => {
  store.fetchAll()
})
</script>

<template>
  <DefaultLayout />
</template>
