<script setup lang="ts">
import { cn } from '@/lib/utils'
import {
  Tooltip,
  TooltipContent,
  TooltipProvider,
  TooltipTrigger,
} from '@/components/ui/tooltip'
import { 
  Users, 
  Shield, 
  Box, 
  LayoutDashboard, 
} from 'lucide-vue-next'
import { computed } from 'vue'
import { useRoute } from 'vue-router'

const route = useRoute()

const props = defineProps<{
  isCollapsed?: boolean
}>()

interface NavItem {
  title: string
  label?: string
  icon: any
  variant: "default" | "ghost"
  href: string
}

const links = computed<NavItem[]>(() => [
  {
    title: "Overview",
    icon: LayoutDashboard,
    variant: route.path === "/" ? "default" : "ghost",
    href: "/",
  },
  {
    title: "Users",
    icon: Users,
    variant: route.path.startsWith("/users") ? "default" : "ghost",
    href: "/users",
  },
  {
    title: "Groups",
    icon: Users, // Using Users for now, ideally Group icon
    variant: route.path.startsWith("/groups") ? "default" : "ghost",
    href: "/groups",
  },
  {
    title: "Roles",
    icon: Shield,
    variant: route.path.startsWith("/roles") ? "default" : "ghost",
    href: "/roles",
  },
  {
    title: "Resources",
    icon: Box,
    variant: route.path.startsWith("/resources") ? "default" : "ghost",
    href: "/resources",
  },
])
</script>

<template>
  <div
    :data-collapsed="isCollapsed"
    class="group flex flex-col gap-4 py-2 data-[collapsed=true]:py-2"
  >
    <nav class="grid gap-1 px-2 group-[[data-collapsed=true]]:justify-center group-[[data-collapsed=true]]:px-2">
      <template v-for="(link, index) in links" :key="index">
        <TooltipProvider v-if="isCollapsed">
          <Tooltip :delay-duration="0">
            <TooltipTrigger as-child>
              <router-link
                :to="link.href"
                :class="cn(
                  'h-9 w-9',
                  link.variant === 'default' &&
                    'dark:bg-muted dark:text-muted-foreground dark:hover:bg-muted dark:hover:text-white',
                    'inline-flex items-center justify-center whitespace-nowrap rounded-md text-sm font-medium ring-offset-background transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 disabled:pointer-events-none disabled:opacity-50 hover:bg-accent hover:text-accent-foreground',
                    link.variant === 'default' && 'bg-primary text-primary-foreground hover:bg-primary/90'
                )"
              >
                <component :is="link.icon" class="h-4 w-4" />
                <span class="sr-only">{{ link.title }}</span>
              </router-link>
            </TooltipTrigger>
            <TooltipContent side="right" class="flex items-center gap-4">
              {{ link.title }}
              <span v-if="link.label" class="ml-auto text-muted-foreground">
                {{ link.label }}
              </span>
            </TooltipContent>
          </Tooltip>
        </TooltipProvider>

        <router-link
          v-else
          :to="link.href"
          :class="cn(
            'inline-flex items-center whitespace-nowrap rounded-md text-sm font-medium ring-offset-background transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 disabled:pointer-events-none disabled:opacity-50',
            'justify-start h-9 px-3',
            link.variant === 'default' &&
              'bg-primary text-primary-foreground hover:bg-primary/90',
            link.variant === 'ghost' &&
              'hover:bg-accent hover:text-accent-foreground'
          )"
        >
          <component :is="link.icon" class="mr-2 h-4 w-4" />
          {{ link.title }}
          <span
            v-if="link.label"
            :class="cn(
              'ml-auto',
              link.variant === 'default' &&
                'text-background dark:text-white'
            )"
          >
            {{ link.label }}
          </span>
        </router-link>
      </template>
    </nav>
  </div>
</template>
