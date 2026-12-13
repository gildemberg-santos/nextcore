import { createRouter, createWebHistory, type RouteRecordRaw } from 'vue-router'
import DefaultLayout from '@/components/layout/DefaultLayout.vue'
import HomePage from '@/pages/HomePage.vue'

const routes: RouteRecordRaw[] = [
  {
    path: '/',
    component: DefaultLayout,
    children: [
      {
        path: '',
        name: 'home',
        component: HomePage,
      },
      {
        path: 'solucoes',
        name: 'solutions',
        component: () => import('@/pages/SolutionsPage.vue'),
      },
      {
        path: 'solucoes/:slug',
        name: 'solution-detail',
        component: () => import('@/pages/SolutionDetailPage.vue'),
      },
      {
        path: 'sobre',
        name: 'about',
        component: () => import('@/pages/AboutPage.vue'),
      },
      {
        path: 'contato',
        name: 'contact',
        component: () => import('@/pages/ContactPage.vue'),
      },
      {
        path: ':pathMatch(.*)*',
        name: 'not-found',
        component: () => import('@/pages/NotFoundPage.vue'),
      },
    ],
  },
]

export const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes,
  scrollBehavior(to, _from, savedPosition) {
    if (savedPosition) return savedPosition
    const reduced =
      typeof window !== 'undefined' && window.matchMedia('(prefers-reduced-motion: reduce)').matches
    if (to.hash) {
      return { el: to.hash, top: 96, behavior: reduced ? 'auto' : 'smooth' }
    }
    return { top: 0 }
  },
})
