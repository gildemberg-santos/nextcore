import { watch } from 'vue'
import { createRouter, createWebHistory, type RouteRecordRaw } from 'vue-router'
import DefaultLayout from '@/components/layout/DefaultLayout.vue'
import HomePage from '@/pages/HomePage.vue'
import { useAdminSession } from '@/composables/useAdminSession'
import { useConsent } from '@/composables/useConsent'
import { applyWebApp } from '@/utils/webApp'
import { hasTagManager, isAdminPath, loadTagManager } from '@/utils/tagManager'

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
        path: 'projetos',
        name: 'projects',
        component: () => import('@/pages/ProjectsPage.vue'),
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
        path: 'privacidade',
        name: 'privacy',
        component: () => import('@/pages/PrivacyPage.vue'),
      },
      {
        path: ':pathMatch(.*)*',
        name: 'not-found',
        component: () => import('@/pages/NotFoundPage.vue'),
      },
    ],
  },
  {
    path: '/admin/entrar',
    name: 'admin-login',
    component: () => import('@/pages/admin/AdminLoginPage.vue'),
  },
  {
    path: '/admin',
    component: () => import('@/components/admin/AdminLayout.vue'),
    meta: { requiresAdmin: true },
    children: [
      {
        path: '',
        name: 'admin-dashboard',
        component: () => import('@/pages/admin/AdminDashboardPage.vue'),
      },
      {
        path: 'clientes',
        name: 'admin-customers',
        component: () => import('@/pages/admin/AdminCustomersPage.vue'),
      },
      {
        path: 'compras',
        name: 'admin-orders',
        component: () => import('@/pages/admin/AdminOrdersPage.vue'),
      },
      {
        path: 'assinaturas',
        name: 'admin-subscriptions',
        component: () => import('@/pages/admin/AdminSubscriptionsPage.vue'),
      },
      {
        path: 'cobrancas',
        name: 'admin-charges',
        component: () => import('@/pages/admin/AdminChargesPage.vue'),
      },
      {
        path: 'caixa',
        name: 'admin-cash',
        component: () => import('@/pages/admin/AdminCashPage.vue'),
      },
      {
        path: 'parcerias',
        name: 'admin-referrals',
        component: () => import('@/pages/admin/AdminReferralsPage.vue'),
      },
      {
        path: 'conta',
        name: 'admin-account',
        component: () => import('@/pages/admin/AdminAccountPage.vue'),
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

const { consent } = useConsent()

router.afterEach((to) => {
  applyWebApp(to.path)
  if (consent.value === 'granted') loadTagManager(to.path)
})

watch(consent, (value) => {
  if (value === 'granted') loadTagManager(router.currentRoute.value.path)
})

router.beforeEach(async (to) => {
  // A script already running cannot be unloaded, so the Admin starts on a fresh page.
  if (isAdminPath(to.path) && hasTagManager()) {
    window.location.assign(to.fullPath)
    return false
  }
  if (!to.meta.requiresAdmin) return true
  return (await useAdminSession().restore()) || { name: 'admin-login' }
})
