<script setup lang="ts">
import AppSidebar from './AppSidebar.vue'
import { Button } from '@/components/ui/button'
import { Sheet, SheetContent, SheetTrigger } from '@/components/ui/sheet'
import { Menu, Package2 } from 'lucide-vue-next'

</script>

<template>
  <div class="flex min-h-screen flex-col">
    <!-- Header for Mobile -->
    <header class="sticky top-0 z-50 flex h-14 items-center gap-4 border-b bg-background px-4 md:hidden">
      <Sheet>
        <SheetTrigger as-child>
          <Button variant="outline" size="icon" class="shrink-0">
            <Menu class="h-5 w-5" />
            <span class="sr-only">Toggle navigation menu</span>
          </Button>
        </SheetTrigger>
        <SheetContent side="left" class="w-[200px] sm:w-[240px] px-0 py-6">
           <div class="px-4 mb-4 flex items-center gap-2 font-semibold">
            <Package2 class="h-6 w-6" />
            <span>IAM Admin</span>
          </div>
          <AppSidebar :is-collapsed="false" />
        </SheetContent>
      </Sheet>
      <div class="flex items-center gap-2 font-semibold">
        <Package2 class="h-6 w-6" />
        <span>IAM Admin</span>
      </div>
    </header>

    <div class="flex flex-1 overflow-hidden">
        <!-- Sidebar for Desktop -->
        <aside class="hidden md:flex w-[240px] flex-col border-r bg-background">
            <div class="flex h-14 items-center border-b px-4 lg:h-[60px] lg:px-6">
                <a href="/" class="flex items-center gap-2 font-semibold">
                    <Package2 class="h-6 w-6" />
                    <span class="">IAM Admin</span>
                </a>
            </div>
            <div class="flex-1 py-4">
                 <AppSidebar :is-collapsed="false" />
            </div>
        </aside>

        <!-- Main Content -->
        <main class="flex flex-1 flex-col gap-4 p-4 lg:gap-6 lg:p-6 overflow-y-auto">
            <router-view />
        </main>
    </div>
  </div>
</template>
