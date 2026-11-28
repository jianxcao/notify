<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAuthStore } from '@/store/auth'
import { useThemeStore } from '@/store/theme'
import { useConfirmDialog, useUiStore } from '@/store/ui'
import { UiBadge, UiButton, UiIcon, UiModal } from '@/components/ui'

const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()
const themeStore = useThemeStore()
const uiStore = useUiStore()
const { confirm } = useConfirmDialog()

const moreSheetOpen = ref(false)

const primaryTabs = [
  { to: '/dashboard', label: '仪表盘', icon: 'dashboard' },
  { to: '/apps', label: '应用', icon: 'apps' },
  { to: '/notifiers', label: '渠道', icon: 'notifiers' },
  { to: '/templates', label: '模板', icon: 'templates' },
]

const overflowRoutes = [
  {
    to: '/plugins',
    label: '插件中心',
    desc: '配置内置 Emby 与外部插件及沙盒测试',
    icon: 'plugins',
  },
  {
    to: '/logs',
    label: '实时日志',
    desc: '查看 SSE 服务端实时通知事件流',
    icon: 'logs',
  },
]

const isOverflowRouteActive = computed(() => {
  return route.path.startsWith('/plugins') || route.path.startsWith('/logs')
})

const moreTabLabel = computed(() => {
  if (route.path.startsWith('/plugins')) {
    return '插件'
  }
  if (route.path.startsWith('/logs')) {
    return '日志'
  }
  return '更多'
})

function isTabActive(to: string): boolean {
  if (to === '/dashboard') {
    return route.path === '/' || route.path.startsWith('/dashboard')
  }
  return route.path.startsWith(to)
}

function goTo(to: string) {
  moreSheetOpen.value = false
  router.push(to)
}

async function handleLogout() {
  moreSheetOpen.value = false
  const ok = await confirm({
    title: '退出登录',
    message: '确定要退出当前管理员会话吗？',
    confirmText: '退出登录',
    cancelText: '取消',
    variant: 'danger',
  })
  if (ok) {
    authStore.logout()
    router.push('/login')
  }
}
</script>

<template>
  <nav class="mobile-tabbar glass-chrome" aria-label="底部主导航">
    <RouterLink
      v-for="tab in primaryTabs"
      :key="tab.to"
      :to="tab.to"
      class="mobile-tabbar__item"
      :class="{ 'mobile-tabbar__item--active': isTabActive(tab.to) }"
    >
      <UiIcon :name="tab.icon" :size="20" />
      <span class="mobile-tabbar__label">{{ tab.label }}</span>
    </RouterLink>

    <button
      type="button"
      class="mobile-tabbar__item"
      :class="{ 'mobile-tabbar__item--active': isOverflowRouteActive || moreSheetOpen }"
      :aria-expanded="moreSheetOpen"
      aria-label="更多功能：插件中心、实时日志与设置"
      @click="moreSheetOpen = true"
    >
      <UiIcon
        :name="
          route.path.startsWith('/plugins')
            ? 'plugins'
            : route.path.startsWith('/logs')
              ? 'logs'
              : 'more'
        "
        :size="20"
      />
      <span class="mobile-tabbar__label">{{ moreTabLabel }}</span>
    </button>
  </nav>

  <UiModal
    v-model="moreSheetOpen"
    title="更多模块与系统选项"
    subtitle="快速访问插件中心、实时日志与外观切换"
    size="sm"
    hide-footer
  >
    <div class="mobile-more">
      <div class="mobile-more__nav">
        <button
          v-for="item in overflowRoutes"
          :key="item.to"
          type="button"
          class="mobile-more__card"
          :class="{ 'mobile-more__card--active': route.path.startsWith(item.to) }"
          @click="goTo(item.to)"
        >
          <span class="mobile-more__icon">
            <UiIcon :name="item.icon" :size="20" />
          </span>
          <div class="mobile-more__text">
            <span class="mobile-more__title">{{ item.label }}</span>
            <span class="mobile-more__desc">{{ item.desc }}</span>
          </div>
          <UiIcon name="chevron-right" :size="16" class="mobile-more__arrow" />
        </button>
      </div>

      <!-- Quick Theme Pills -->
      <div class="mobile-more__section">
        <div class="mobile-more__section-head">
          <span class="mobile-more__section-title">快速切换主题</span>
          <button
            type="button"
            class="mobile-more__system-chip"
            :class="{ 'mobile-more__system-chip--active': themeStore.mode === 'system' }"
            @click="themeStore.setSystemMode()"
          >
            跟随系统
          </button>
        </div>

        <div class="mobile-more__themes">
          <button
            v-for="t in themeStore.themes"
            :key="t.id"
            type="button"
            class="mobile-more__theme-btn"
            :class="{ 'mobile-more__theme-btn--active': themeStore.resolvedTheme === t.id }"
            @click="themeStore.setTheme(t.id)"
          >
            <span class="mobile-more__dot" :style="{ background: t.swatches.accent }" />
            <span>{{ t.shortName }}</span>
          </button>
        </div>
      </div>

      <!-- System Info & Actions -->
      <div class="mobile-more__footer">
        <div class="mobile-more__status">
          <UiBadge :variant="authStore.systemHealthy ? 'success' : 'danger'" dot size="sm">
            {{ authStore.systemHealthy ? '服务健康' : '连接异常' }}
          </UiBadge>
          <UiBadge v-if="authStore.version" variant="neutral" size="sm">
            {{ authStore.version }}
          </UiBadge>
          <UiBadge v-if="authStore.username" variant="info" size="sm">
            {{ authStore.username }}
          </UiBadge>
        </div>

        <div class="mobile-more__actions">
          <UiButton
            v-if="uiStore.canInstallPwa"
            variant="tonal"
            size="md"
            icon="download"
            block
            @click="uiStore.promptInstallPwa()"
          >
            安装到主屏幕 (PWA)
          </UiButton>

          <UiButton
            v-if="authStore.isAuthRequired"
            variant="danger"
            size="md"
            icon="logout"
            block
            @click="handleLogout"
          >
            退出登录
          </UiButton>
        </div>
      </div>
    </div>
  </UiModal>
</template>

<style scoped>
.mobile-tabbar {
  display: none;
}

@media (max-width: 767px) {
  .mobile-tabbar {
    position: fixed;
    left: 10px;
    right: 10px;
    bottom: calc(8px + var(--safe-bottom));
    z-index: var(--z-tabbar);
    display: grid;
    grid-template-columns: repeat(5, minmax(0, 1fr));
    gap: 2px;
    padding: 5px 6px;
    border-radius: 22px;
    border: 1px solid var(--glass-border);
    box-shadow: var(--glass-specular), var(--shadow-lg);
  }
}

.mobile-tabbar__item {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 3px;
  min-height: 50px;
  min-width: 44px;
  padding: 4px 2px;
  border: none;
  border-radius: 16px;
  background: transparent;
  color: var(--text-muted);
  text-decoration: none;
  font-size: 11px;
  font-weight: 600;
  transition:
    background-color var(--duration-fast) var(--ease-standard),
    color var(--duration-fast) var(--ease-standard);
}

.mobile-tabbar__item--active {
  color: var(--accent-primary);
  background: var(--bg-active);
}

.mobile-tabbar__label {
  line-height: 1.1;
  white-space: nowrap;
}

.mobile-more {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.mobile-more__nav {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.mobile-more__card {
  display: flex;
  align-items: center;
  gap: 12px;
  width: 100%;
  min-height: 58px;
  padding: 12px 14px;
  border-radius: var(--radius-md);
  border: 1px solid var(--border-default);
  background: var(--bg-subtle);
  text-align: left;
  color: var(--text-primary);
}

.mobile-more__card--active {
  border-color: var(--accent-primary);
  background: var(--bg-active);
}

.mobile-more__icon {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 38px;
  height: 38px;
  border-radius: 11px;
  background: var(--accent-primary-soft);
  color: var(--accent-primary);
  flex-shrink: 0;
}

.mobile-more__text {
  flex: 1 1 auto;
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
}

.mobile-more__title {
  font-size: 14px;
  font-weight: 650;
}

.mobile-more__desc {
  font-size: 12px;
  color: var(--text-muted);
}

.mobile-more__arrow {
  color: var(--text-muted);
}

.mobile-more__section {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.mobile-more__section-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.mobile-more__section-title {
  font-size: 12.5px;
  font-weight: 650;
  color: var(--text-secondary);
}

.mobile-more__system-chip {
  min-height: 32px;
  padding: 4px 10px;
  font-size: 12px;
  font-weight: 600;
  border-radius: 999px;
  border: 1px solid var(--border-default);
  background: var(--bg-surface);
  color: var(--text-secondary);
}

.mobile-more__system-chip--active {
  border-color: var(--accent-primary);
  color: var(--accent-primary);
  background: var(--accent-primary-soft);
}

.mobile-more__themes {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 8px;
}

.mobile-more__theme-btn {
  display: flex;
  align-items: center;
  gap: 8px;
  min-height: 44px;
  padding: 8px 11px;
  border-radius: var(--radius-sm);
  border: 1px solid var(--border-default);
  background: var(--bg-surface);
  font-size: 12.5px;
  font-weight: 550;
  color: var(--text-primary);
}

.mobile-more__theme-btn--active {
  border-color: var(--accent-primary);
  background: var(--bg-active);
  color: var(--accent-primary);
}

.mobile-more__dot {
  width: 10px;
  height: 10px;
  border-radius: 999px;
  flex-shrink: 0;
}

.mobile-more__footer {
  display: flex;
  flex-direction: column;
  gap: 12px;
  padding-top: 12px;
  border-top: 1px solid var(--border-subtle);
}

.mobile-more__status {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}

.mobile-more__actions {
  display: flex;
  flex-direction: column;
  gap: 8px;
}
</style>
