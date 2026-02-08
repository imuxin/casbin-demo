import { createRouter, createWebHistory } from 'vue-router'
import Home from '../views/Home.vue'

const router = createRouter({
    history: createWebHistory(import.meta.env.BASE_URL),
    routes: [
        {
            path: '/',
            name: 'home',
            component: Home
        },
        {
            path: '/users',
            name: 'users',
            component: () => import('../views/Users.vue')
        },
        {
            path: '/groups',
            name: 'groups',
            component: () => import('../views/Groups.vue')
        },
        {
            path: '/roles',
            name: 'roles',
            component: () => import('../views/Roles.vue')
        },
        {
            path: '/resources',
            name: 'resources',
            component: () => import('../views/Resources.vue')
        },
        // We will add more routes here
    ]
})

export default router
