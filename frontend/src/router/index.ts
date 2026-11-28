import { createRouter, createWebHistory } from 'vue-router'
import { useAuthStore } from '@/store/auth'

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    {
      path: '/login',
      name: 'Login',
      component: () => import('@/pages/LoginPage.vue'),
      meta: {
        requiresAuth: false,
        title: '管理员登录',
      },
    },
    {
      path: '/',
      component: () => import('@/components/layout/AppShell.vue'),
      meta: { requiresAuth: true },
      children: [
        {
          path: 'dashboard',
          alias: '',
          name: 'Dashboard',
          component: () => import('@/pages/DashboardPage.vue'),
          meta: {
            requiresAuth: true,
            title: '仪表盘',
            subtitle: '系统健康与通知路由拓扑总览',
          },
        },
        {
          path: 'apps',
          name: 'Apps',
          component: () => import('@/pages/AppsPage.vue'),
          meta: {
            requiresAuth: true,
            title: '通知应用',
            subtitle: 'Webhook 接入点与多渠道路由编排',
          },
        },
        {
          path: 'notifiers',
          name: 'Notifiers',
          component: () => import('@/pages/NotifiersPage.vue'),
          meta: {
            requiresAuth: true,
            title: '通知渠道',
            subtitle: '企业微信、Telegram、钉钉与飞书实例管理',
          },
        },
        {
          path: 'templates',
          name: 'Templates',
          component: () => import('@/pages/TemplatesPage.vue'),
          meta: {
            requiresAuth: true,
            title: '消息模板',
            subtitle: '消息渲染语法与实时预览工作室',
          },
        },
        {
          path: 'plugins',
          name: 'Plugins',
          component: () => import('@/pages/PluginsPage.vue'),
          meta: {
            requiresAuth: true,
            title: '插件中心',
            subtitle: '数据转换插件参数配置与沙盒调试',
          },
        },
        {
          path: 'logs',
          name: 'Logs',
          component: () => import('@/pages/LogsPage.vue'),
          meta: {
            requiresAuth: true,
            title: '实时日志',
            subtitle: 'SSE 服务端实时事件流控制台',
          },
        },
      ],
    },
    {
      path: '/:pathMatch(.*)*',
      redirect: '/dashboard',
    },
  ],
})

router.beforeEach(async (to, _, next) => {
  const authStore = useAuthStore()

  if (!authStore.isAuthenticated) {
    authStore.restoreAuth()
  }

  if (!authStore.systemStatusChecked) {
    try {
      await authStore.checkSystemStatus()
    } catch {
      // Keep default isAuthRequired = true on network error so protected pages remain guarded
    }
  }

  if (typeof document !== 'undefined') {
    const pageTitle = to.meta?.title as string | undefined
    document.title = pageTitle ? `${pageTitle} · Notify` : 'Notify · 多渠道通知路由中枢'
  }

  if (to.path === '/login') {
    if (!authStore.isAuthRequired || authStore.isAuthenticated) {
      next('/dashboard')
    } else {
      next()
    }
    return
  }

  if (to.meta.requiresAuth && authStore.isAuthRequired && !authStore.isAuthenticated) {
    next('/login')
    return
  }

  next()
})

export default router

export function navigateTo(path: string) {
  router.push(path)
}
