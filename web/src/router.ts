import { createRouter, createWebHistory } from 'vue-router'
import { getToken } from './api'
import LoginView from './views/Login.vue'
import WatchesView from './views/Watches.vue'
import PageHistoryView from './views/PageHistory.vue'
import AlertsView from './views/Alerts.vue'

export const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/login', name: 'login', component: LoginView },
    { path: '/', redirect: '/watches' },
    { path: '/watches', name: 'watches', component: WatchesView, meta: { requiresAuth: true } },
    {
      path: '/pages/:id/history',
      name: 'page-history',
      component: PageHistoryView,
      meta: { requiresAuth: true },
    },
    { path: '/alerts', name: 'alerts', component: AlertsView, meta: { requiresAuth: true } },
  ],
})

router.beforeEach((to) => {
  if (to.meta.requiresAuth && !getToken()) {
    return { name: 'login' }
  }
  return true
})
