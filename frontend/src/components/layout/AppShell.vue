<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAuthStore } from '@/store/auth'
import { useConfirmDialog, useUiStore } from '@/store/ui'
import { UiBadge, UiButton, UiIcon } from '@/components/ui'
import ThemeSwitcher from './ThemeSwitcher.vue'
import MobileTabBar from './MobileTabBar.vue'

const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()
const uiStore = useUiStore()
const { confirm } = useConfirmDialog()

const healthRefreshing = ref(false)
let healthTimer: ReturnType<typeof setInterval> | null = null

const navItems = [
  { to: '/dashboard', title: '仪表盘', subtitle: '运行概览', icon: 'dashboard' },
  { to: '/apps', title: '通知应用', subtitle: '路由编排', icon: 'apps' },
  { to: '/notifiers', title: '通知渠道', subtitle: '渠道实例', icon: 'notifiers' },
  { to: '/templates', title: '消息模板', subtitle: '模板渲染', icon: 'templates' },
  { to: '/plugins', title: '插件中心', subtitle: '转换与沙盒', icon: 'plugins' },
  { to: '/logs', title: '实时日志', subtitle: 'SSE 事件流', icon: 'logs' },
]

const pageTitle = computed(() => (route.meta?.title as string) || 'Notify')
const pageSubtitle = computed(() => (route.meta?.subtitle as string) || '')

function isNavActive(to: string): boolean {
  if (to === '/dashboard') {
    return route.path === '/' || route.path.startsWith('/dashboard')
  }
  return route.path.startsWith(to)
}

async function refreshHealth() {
  if (healthRefreshing.value) {
    return
  }
  healthRefreshing.value = true
  try {
    await authStore.checkSystemStatus()
  } catch {
    // status already reflected on authStore.systemHealthy
  } finally {
    healthRefreshing.value = false
  }
}

async function handleLogout() {
  const ok = await confirm({
    title: '退出登录',
    message: '确定要退出当前管理员账号吗？',
    confirmText: '退出登录',
    cancelText: '取消',
    variant: 'danger',
  })
  if (ok) {
    authStore.logout()
    router.push('/login')
  }
}

onMounted(() => {
  refreshHealth()
  healthTimer = setInterval(refreshHealth, 30000)
})

onBeforeUnmount(() => {
  if (healthTimer) {
    clearInterval(healthTimer)
    healthTimer = null
  }
})
</script>

<template>
  <div
    class="app-shell"
    :class="{ 'app-shell--collapsed': uiStore.sidebarCollapsed }"
  >
    <!-- Desktop Collapsible Liquid Glass Sidebar -->
    <aside class="app-sidebar glass-chrome" aria-label="主侧边栏导航">
      <div class="app-sidebar__brand">
        <RouterLink
          to="/dashboard"
          class="app-sidebar__logo-link"
          aria-label="Notify 仪表盘"
          :title="uiStore.sidebarCollapsed ? 'Notify · 多渠道消息中枢' : undefined"
        >
          <UiIcon name="notify-logo" :size="32" />
          <div v-if="!uiStore.sidebarCollapsed" class="app-sidebar__brand-text">
            <span class="app-sidebar__brand-name">Notify</span>
            <span class="app-sidebar__brand-tag">多渠道消息中枢</span>
          </div>
        </RouterLink>

        <button
          v-if="!uiStore.sidebarCollapsed"
          type="button"
          class="app-sidebar__collapse-btn"
          aria-label="折叠侧边栏"
          title="折叠侧边栏"
          @click="uiStore.toggleSidebar(true)"
        >
          <UiIcon name="chevron-left" :size="16" />
        </button>
      </div>

      <nav class="app-sidebar__nav">
        <RouterLink
          v-for="item in navItems"
          :key="item.to"
          :to="item.to"
          class="app-sidebar__link"
          :class="{ 'app-sidebar__link--active': isNavActive(item.to) }"
          :title="uiStore.sidebarCollapsed ? `${item.title} · ${item.subtitle}` : undefined"
        >
          <span class="app-sidebar__link-icon">
            <UiIcon :name="item.icon" :size="19" />
          </span>
          <div v-if="!uiStore.sidebarCollapsed" class="app-sidebar__link-text">
            <span class="app-sidebar__link-title">{{ item.title }}</span>
            <span class="app-sidebar__link-sub">{{ item.subtitle }}</span>
          </div>
        </RouterLink>
      </nav>

      <div class="app-sidebar__footer">
        <button
          v-if="uiStore.sidebarCollapsed"
          type="button"
          class="app-sidebar__ext app-sidebar__expand-btn"
          aria-label="展开侧边栏"
          title="展开侧边栏"
          @click="uiStore.toggleSidebar(false)"
        >
          <UiIcon name="chevron-right" :size="17" />
        </button>

        <a
          href="https://github.com/jianxcao/notify"
          target="_blank"
          rel="noopener noreferrer"
          class="app-sidebar__ext"
          :title="uiStore.sidebarCollapsed ? 'GitHub 仓库' : undefined"
          aria-label="访问 Notify GitHub 仓库"
        >
          <UiIcon name="github" :size="17" />
          <span v-if="!uiStore.sidebarCollapsed">GitHub 源码</span>
          <UiIcon v-if="!uiStore.sidebarCollapsed" name="external-link" :size="13" class="ml-auto opacity-60" />
        </a>
      </div>
    </aside>

    <!-- Main Workspace Column -->
    <div class="app-workspace">
      <!-- Sticky Translucent Top Header -->
      <header class="app-header glass-chrome">
        <div class="app-header__left">
          <RouterLink to="/dashboard" class="app-header__mobile-brand" aria-label="Notify 首页">
            <UiIcon name="notify-logo" :size="28" />
          </RouterLink>
          <div class="app-header__titles">
            <h1 class="app-header__title">{{ pageTitle }}</h1>
            <p v-if="pageSubtitle" class="app-header__subtitle">{{ pageSubtitle }}</p>
          </div>
        </div>

        <div class="app-header__right">
          <UiBadge v-if="!uiStore.isOnline" variant="warning" dot size="sm">
            离线
          </UiBadge>

          <!-- Health & Version Pill -->
          <button
            type="button"
            class="health-pill"
            :class="{ 'health-pill--down': !authStore.systemHealthy }"
            :aria-label="authStore.systemHealthy ? '系统健康，点击刷新状态' : '系统连接异常，点击重试'"
            title="点击刷新系统健康状态"
            @click="refreshHealth"
          >
            <span
              class="health-pill__dot"
              :class="{ 'health-pill__dot--pulse': authStore.systemHealthy }"
              aria-hidden="true"
            />
            <span class="health-pill__text">
              {{ authStore.systemHealthy ? '在线' : '异常' }}
            </span>
            <span v-if="authStore.version" class="health-pill__ver">
              {{ authStore.version }}
            </span>
          </button>

          <!-- PWA Install Action -->
          <UiButton
            v-if="uiStore.canInstallPwa"
            variant="tonal"
            size="sm"
            icon="download"
            class="app-header__pwa-btn"
            aria-label="安装 Notify 应用"
            @click="uiStore.promptInstallPwa()"
          >
            安装应用
          </UiButton>

          <!-- Desktop Theme Switcher & Mobile Compact Theme Switcher -->
          <div class="app-header__theme-desktop">
            <ThemeSwitcher />
          </div>
          <div class="app-header__theme-mobile">
            <ThemeSwitcher compact />
          </div>

          <!-- User Badge & Logout -->
          <div v-if="authStore.isAuthRequired" class="app-header__user">
            <span v-if="authStore.username" class="app-header__username">
              <UiIcon name="user" :size="14" />
              <span>{{ authStore.username }}</span>
            </span>

            <button
              type="button"
              class="app-header__logout"
              aria-label="退出登录"
              title="退出登录"
              @click="handleLogout"
            >
              <UiIcon name="logout" :size="17" />
              <span class="app-header__logout-label">退出</span>
            </button>
          </div>
          <UiBadge v-else variant="neutral" size="sm" class="app-header__noauth">
            免鉴权模式
          </UiBadge>
        </div>
      </header>

      <!-- Main Route Viewport -->
      <main id="main-content" tabindex="-1" class="app-main">
        <div class="app-main__container">
          <RouterView />
        </div>
      </main>
    </div>

    <!-- Mobile Liquid Glass Bottom Tab Bar -->
    <MobileTabBar />
  </div>
</template>

<style scoped>
.app-shell {
  display: flex;
  min-height: 100dvh;
  width: 100%;
  max-width: 100vw;
}

/* Desktop Sidebar */
.app-sidebar {
  position: sticky;
  top: 0;
  height: 100dvh;
  width: var(--sidebar-width);
  flex-shrink: 0;
  display: flex;
  flex-direction: column;
  border-right: 1px solid var(--border-subtle);
  z-index: var(--z-sidebar);
  transition: width var(--duration-normal) var(--ease-spring);
}

.app-shell--collapsed .app-sidebar {
  width: var(--sidebar-collapsed-width);
}

.app-sidebar__brand {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  height: var(--header-height);
  padding: 0 14px;
  border-bottom: 1px solid var(--border-subtle);
}

.app-shell--collapsed .app-sidebar__brand {
  justify-content: center;
  padding: 0 8px;
}

.app-sidebar__logo-link {
  display: flex;
  align-items: center;
  gap: 10px;
  text-decoration: none;
  color: var(--text-primary);
  min-width: 0;
}

.app-shell--collapsed .app-sidebar__logo-link {
  justify-content: center;
}

.app-sidebar__brand-text {
  display: flex;
  flex-direction: column;
  min-width: 0;
}

.app-sidebar__brand-name {
  font-size: 16px;
  font-weight: 700;
  letter-spacing: -0.02em;
  line-height: 1.15;
}

.app-sidebar__brand-tag {
  font-size: 11px;
  color: var(--text-muted);
  white-space: nowrap;
}

.app-sidebar__collapse-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 32px;
  height: 32px;
  border: 1px solid transparent;
  border-radius: 9px;
  background: transparent;
  color: var(--text-muted);
  flex-shrink: 0;
}

.app-sidebar__collapse-btn:hover {
  background: var(--bg-hover);
  color: var(--text-primary);
  border-color: var(--border-subtle);
}

.app-sidebar__nav {
  flex: 1 1 auto;
  display: flex;
  flex-direction: column;
  gap: 4px;
  padding: 12px 10px;
  overflow-y: auto;
}

.app-sidebar__link {
  position: relative;
  display: flex;
  align-items: center;
  gap: 11px;
  min-height: 44px;
  padding: 8px 11px;
  border-radius: var(--radius-md);
  text-decoration: none;
  color: var(--text-secondary);
  transition:
    background-color var(--duration-fast) var(--ease-standard),
    color var(--duration-fast) var(--ease-standard);
}

.app-shell--collapsed .app-sidebar__link {
  justify-content: center;
  padding: 10px;
}

.app-sidebar__link:hover {
  background: var(--bg-hover);
  color: var(--text-primary);
}

.app-sidebar__link--active {
  background: var(--bg-active);
  color: var(--accent-primary);
}

.app-sidebar__link--active::before {
  content: '';
  position: absolute;
  left: 0;
  top: 10px;
  bottom: 10px;
  width: 3px;
  border-radius: 0 4px 4px 0;
  background: var(--accent-primary);
}

.app-sidebar__link-icon {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
}

.app-sidebar__link-text {
  display: flex;
  flex-direction: column;
  min-width: 0;
}

.app-sidebar__link-title {
  font-size: 13.5px;
  font-weight: 600;
  line-height: 1.25;
  white-space: nowrap;
}

.app-sidebar__link-sub {
  font-size: 11px;
  color: var(--text-muted);
  white-space: nowrap;
}

.app-sidebar__link--active .app-sidebar__link-sub {
  color: color-mix(in srgb, var(--accent-primary) 78%, var(--text-muted));
}

.app-sidebar__footer {
  display: flex;
  flex-direction: column;
  gap: 4px;
  padding: 10px;
  border-top: 1px solid var(--border-subtle);
}

.app-sidebar__expand-btn {
  width: 100%;
  border: 1px solid transparent;
  background: transparent;
}

.app-sidebar__ext {
  display: flex;
  align-items: center;
  gap: 9px;
  min-height: 38px;
  padding: 8px 11px;
  border-radius: var(--radius-sm);
  text-decoration: none;
  font-size: 12.5px;
  font-weight: 550;
  color: var(--text-muted);
}

.app-shell--collapsed .app-sidebar__ext {
  justify-content: center;
  padding: 8px;
}

.app-sidebar__ext:hover {
  background: var(--bg-hover);
  color: var(--text-primary);
}

/* Workspace & Header */
.app-workspace {
  flex: 1 1 auto;
  min-width: 0;
  display: flex;
  flex-direction: column;
}

.app-header {
  position: sticky;
  top: 0;
  z-index: var(--z-sticky);
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  min-height: calc(var(--header-height) + var(--safe-top));
  padding: var(--safe-top) 24px 0;
  border-bottom: 1px solid var(--border-subtle);
}

.app-header__left {
  display: flex;
  align-items: center;
  gap: 10px;
  min-width: 0;
}

.app-header__mobile-brand {
  display: none;
}

.app-header__titles {
  display: flex;
  align-items: baseline;
  gap: 10px;
  min-width: 0;
}

.app-header__title {
  font-size: 17px;
  font-weight: 650;
  color: var(--text-primary);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.app-header__subtitle {
  font-size: 12.5px;
  color: var(--text-muted);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.app-header__right {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-shrink: 0;
}

.health-pill {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  min-height: 34px;
  padding: 4px 10px;
  border-radius: 999px;
  border: 1px solid var(--border-default);
  background: var(--bg-surface);
  font-size: 12px;
  font-weight: 600;
  color: var(--text-secondary);
}

.health-pill:hover {
  background: var(--bg-hover);
  color: var(--text-primary);
}

.health-pill__dot {
  width: 7px;
  height: 7px;
  border-radius: 999px;
  background: var(--color-success);
  flex-shrink: 0;
}

.health-pill--down .health-pill__dot {
  background: var(--color-danger);
}

.health-pill__dot--pulse {
  box-shadow: 0 0 0 3px var(--color-success-soft);
}

.health-pill__ver {
  font-family: var(--font-mono);
  font-size: 11px;
  color: var(--text-muted);
  padding-left: 5px;
  border-left: 1px solid var(--border-subtle);
}

.app-header__theme-mobile {
  display: none;
}

.app-header__user {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding-left: 4px;
}

.app-header__username {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 5px 10px;
  border-radius: 999px;
  background: var(--bg-subtle);
  border: 1px solid var(--border-subtle);
  font-size: 12.5px;
  font-weight: 600;
  color: var(--text-secondary);
}

.app-header__logout {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  min-height: 36px;
  padding: 6px 10px;
  border-radius: var(--radius-sm);
  border: 1px solid transparent;
  background: transparent;
  color: var(--text-secondary);
  font-size: 12.5px;
  font-weight: 600;
}

.app-header__logout:hover {
  background: var(--color-danger-soft);
  color: var(--color-danger);
}

/* Main Content Area */
.app-main {
  flex: 1 1 auto;
  min-width: 0;
  width: 100%;
  padding: 24px 28px 40px;
}

.app-main__container {
  width: 100%;
  max-width: 1440px;
  margin: 0 auto;
  min-width: 0;
}

/* Tablet & Mobile Responsive Rules */
@media (max-width: 1023px) {
  .app-header__subtitle {
    display: none;
  }
  .app-main {
    padding: 20px 20px 36px;
  }
}

@media (max-width: 767px) {
  .app-sidebar {
    display: none;
  }

  .app-header {
    padding: var(--safe-top) 12px 0;
    gap: 8px;
  }

  .app-header__mobile-brand {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 36px;
    height: 36px;
    flex-shrink: 0;
  }

  .app-header__title {
    font-size: 15.5px;
  }

  .app-header__theme-desktop,
  .app-header__username,
  .app-header__pwa-btn,
  .app-header__noauth,
  .health-pill__ver,
  .app-header__logout-label {
    display: none;
  }

  .app-header__theme-mobile {
    display: block;
  }

  .health-pill {
    min-height: 44px;
    min-width: 44px;
    padding: 0 10px;
    justify-content: center;
  }

  .app-header__logout {
    min-width: 44px;
    min-height: 44px;
    padding: 0;
    justify-content: center;
  }

  .app-main {
    padding: 14px 12px calc(var(--mobile-tabbar-height) + var(--safe-bottom) + 32px);
  }
}

@media (max-width: 359px) {
  .health-pill__text {
    display: none;
  }
  .health-pill {
    padding: 0;
  }
}
</style>
