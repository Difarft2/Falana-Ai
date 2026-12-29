import { createRouter, createWebHistory } from 'vue-router'
import { authState, loadAuthStatus } from '@/stores/auth'

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  scrollBehavior(to, from, savedPosition) {
    if (to.hash) {
      return { el: to.hash, behavior: 'smooth' }
    }
    return savedPosition || { left: 0, top: 0 }
  },
  routes: [
    {
      path: '/sign-in',
      name: 'SignIn',
      component: () => import('../views/auth/SignIn.vue'),
      meta: { title: 'Masuk', public: true },
    },
    {
      path: '/setup',
      name: 'Setup',
      component: () => import('../views/auth/Setup.vue'),
      meta: { title: 'Siapkan PIN', public: true },
    },
    {
      path: '/',
      name: 'Overview',
      component: () => import('../views/Overview.vue'),
      meta: { title: 'Overview' },
    },
    {
      path: '/conversations',
      name: 'Conversations',
      component: () => import('../views/Conversations.vue'),
      meta: { title: 'Percakapan' },
    },
    {
      path: '/conversations/:id',
      name: 'ConversationChat',
      component: () => import('../views/ConversationChat.vue'),
      meta: { title: 'Chat' },
    },
    {
      path: '/memories',
      name: 'Memories',
      component: () => import('../views/Memories.vue'),
      meta: { title: 'Memori' },
    },
    {
      path: '/personality',
      name: 'Personality',
      component: () => import('../views/Personality.vue'),
      meta: { title: 'Kepribadian' },
    },
    {
      path: '/behavior',
      name: 'Behavior',
      component: () => import('../views/Behavior.vue'),
      meta: { title: 'Perilaku' },
    },
    {
      path: '/providers',
      name: 'Providers',
      component: () => import('../views/Providers.vue'),
      meta: { title: 'Provider AI' },
    },
    {
      path: '/tasks',
      name: 'Tasks',
      component: () => import('../views/Tasks.vue'),
      meta: { title: 'Tugas Background' },
    },
    {
      path: '/system',
      name: 'System',
      component: () => import('../views/System.vue'),
      meta: { title: 'Sistem' },
    },
    {
      path: '/error-404',
      name: 'NotFound',
      component: () => import('../views/Errors/FourZeroFour.vue'),
      meta: { title: 'Page not found', public: true },
    },
    {
      path: '/:pathMatch(.*)*',
      redirect: '/error-404',
    },
  ],
})

router.beforeEach(async (to) => {
  const pageTitle = typeof to.meta.title === 'string' ? to.meta.title : undefined
  document.title = pageTitle ? `${pageTitle} · FALA` : 'FALA'

  await loadAuthStatus()
  if (to.meta.public) {
    if (authState.authenticated) {
      return { name: 'Overview' }
    }
    if (to.name === 'Setup' && authState.pinConfigured) {
      return { name: 'SignIn' }
    }
    if (to.name === 'SignIn' && !authState.pinConfigured) {
      return { name: 'Setup' }
    }
    return true
  }
  if (!authState.authenticated) {
    return {
      name: authState.pinConfigured ? 'SignIn' : 'Setup',
      query: { redirect: to.fullPath },
    }
  }
  return true
})

export default router
