<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { usePluginsStore, type PluginInfo } from '@/store/plugins'
import { useAppsStore } from '@/store/apps'
import { formatTimestamp } from '@/common/utils'
import type { NotificationApp } from '@/common/types'
import {
  UiBadge,
  UiButton,
  UiCard,
  UiEmptyState,
  UiIcon,
  UiInput,
  UiSkeleton,
  UiSwitch,
} from '@/components/ui'
import PluginSettingsDialog from '@/components/dialog/PluginSettingsDialog.vue'

const store = usePluginsStore()
const appsStore = useAppsStore()

const pageLoading = ref(true)
const searchQuery = ref('')
const statusFilter = ref<'all' | 'enabled' | 'disabled'>('all')

const showDialog = ref(false)
const activePluginId = ref<string | null>(null)
const dialogTab = ref<'settings' | 'sandbox'>('settings')

const togglingId = ref<string | null>(null)
const switchRenderVersion = ref<Record<string, number>>({})

const activePlugin = computed<PluginInfo | null>(() => {
  if (!activePluginId.value) {
    return null
  }
  return store.list.find((item) => item.id === activePluginId.value) || null
})

const boundAppsByPluginId = computed<Record<string, NotificationApp[]>>(() => {
  const map: Record<string, NotificationApp[]> = {}
  for (const app of Object.values(appsStore.apps)) {
    const pid = app.pluginId
    if (!pid) {
      continue
    }
    if (!map[pid]) {
      map[pid] = []
    }
    map[pid].push(app)
  }
  return map
})

const enabledCount = computed(() => {
  return store.list.filter((p) => p.enabled).length
})

const disabledCount = computed(() => {
  return Math.max(0, store.list.length - enabledCount.value)
})

const boundPluginCount = computed(() => {
  return store.list.filter((p) => (boundAppsByPluginId.value[p.id]?.length || 0) > 0).length
})

const filteredPlugins = computed<PluginInfo[]>(() => {
  const q = searchQuery.value.trim().toLowerCase()
  return store.list.filter((p) => {
    if (statusFilter.value === 'enabled' && !p.enabled) {
      return false
    }
    if (statusFilter.value === 'disabled' && p.enabled) {
      return false
    }
    if (!q) {
      return true
    }
    return (
      p.name.toLowerCase().includes(q) ||
      p.id.toLowerCase().includes(q) ||
      (p.description || '').toLowerCase().includes(q) ||
      (p.author || '').toLowerCase().includes(q)
    )
  })
})

const getBoundApps = (pluginId: string): NotificationApp[] => {
  return boundAppsByPluginId.value[pluginId] || []
}

const isEmbyPlugin = (plugin: PluginInfo): boolean => {
  return plugin.id.toLowerCase() === 'emby' || plugin.name.toLowerCase().includes('emby')
}

const getSettingsCount = (plugin: PluginInfo): number => {
  if (!plugin.settings || typeof plugin.settings !== 'object') {
    return 0
  }
  return Object.keys(plugin.settings).length
}

const refreshAll = async () => {
  await Promise.allSettled([store.fetchList(), appsStore.fetchApps()])
}

const openPluginDialog = (plugin: PluginInfo, tab: 'settings' | 'sandbox') => {
  activePluginId.value = plugin.id
  dialogTab.value = tab
  showDialog.value = true
}

const bumpSwitchKey = (pluginId: string) => {
  switchRenderVersion.value = {
    ...switchRenderVersion.value,
    [pluginId]: (switchRenderVersion.value[pluginId] || 0) + 1,
  }
}

const handleToggleEnabled = async (plugin: PluginInfo, nextEnabled: boolean) => {
  if (togglingId.value === plugin.id) {
    return
  }
  const previousState = plugin.enabled
  togglingId.value = plugin.id
  try {
    const res = await store.setEnabled(plugin.id, nextEnabled)
    if (!res || res.code !== 0) {
      plugin.enabled = previousState
      bumpSwitchKey(plugin.id)
    }
  } catch {
    plugin.enabled = previousState
    bumpSwitchKey(plugin.id)
  } finally {
    togglingId.value = null
  }
}

const resetFilters = () => {
  searchQuery.value = ''
  statusFilter.value = 'all'
}

onMounted(async () => {
  try {
    await refreshAll()
  } finally {
    pageLoading.value = false
  }
})
</script>

<template>
  <div class="plugins-page">
    <!-- 顶部标题与状态概览 -->
    <header class="page-hero">
      <div class="hero-main">
        <div class="hero-title-row">
          <div class="hero-icon-badge" aria-hidden="true">
            <UiIcon name="plugins" :size="22" />
          </div>
          <div>
            <h1 class="page-title">数据处理插件中心</h1>
            <p class="page-subtitle">
              管理内置解析引擎（如 Emby Webhook）与外部扩展插件，支持可视化配置与实时沙盒调试
            </p>
          </div>
        </div>

        <div class="kpi-strip" aria-label="插件状态概览">
          <span class="kpi-pill">
            <span class="kpi-label">已加载</span>
            <strong class="kpi-val">{{ store.list.length }}</strong>
          </span>
          <span class="kpi-pill">
            <span class="kpi-label">运行中</span>
            <strong class="kpi-val kpi-val--success">{{ enabledCount }}</strong>
          </span>
          <span class="kpi-pill">
            <span class="kpi-label">关联应用插件</span>
            <strong class="kpi-val kpi-val--accent">{{ boundPluginCount }}</strong>
          </span>
        </div>
      </div>

      <div class="hero-actions">
        <UiButton
          variant="secondary"
          size="md"
          icon="refresh"
          :loading="store.loading"
          @click="refreshAll"
        >
          刷新插件
        </UiButton>
      </div>
    </header>

    <!-- 搜索与状态筛选栏 -->
    <section v-if="!pageLoading && store.list.length > 0" class="toolbar-card">
      <div class="search-box">
        <UiInput
          v-model="searchQuery"
          icon="search"
          clearable
          placeholder="搜索插件名称、ID、作者或功能描述..."
          aria-label="搜索插件"
        />
      </div>
      <div class="filter-tabs" role="tablist" aria-label="插件启用状态筛选">
        <button
          type="button"
          role="tab"
          class="filter-pill"
          :class="{ 'is-active': statusFilter === 'all' }"
          :aria-selected="statusFilter === 'all'"
          @click="statusFilter = 'all'"
        >
          <span>全部</span>
          <span class="pill-count">{{ store.list.length }}</span>
        </button>
        <button
          type="button"
          role="tab"
          class="filter-pill"
          :class="{ 'is-active': statusFilter === 'enabled' }"
          :aria-selected="statusFilter === 'enabled'"
          @click="statusFilter = 'enabled'"
        >
          <span>已启用</span>
          <span class="pill-count">{{ enabledCount }}</span>
        </button>
        <button
          type="button"
          role="tab"
          class="filter-pill"
          :class="{ 'is-active': statusFilter === 'disabled' }"
          :aria-selected="statusFilter === 'disabled'"
          @click="statusFilter = 'disabled'"
        >
          <span>已停用</span>
          <span class="pill-count">{{ disabledCount }}</span>
        </button>
      </div>
    </section>

    <!-- 骨架屏 -->
    <div v-if="pageLoading" class="plugins-grid" aria-busy="true">
      <UiCard v-for="idx in 4" :key="idx" padding="md">
        <UiSkeleton height="28px" width="50%" />
        <div style="margin-top: 12px">
          <UiSkeleton height="18px" width="85%" />
        </div>
        <div style="margin-top: 18px">
          <UiSkeleton height="52px" width="100%" />
        </div>
        <div style="margin-top: 14px">
          <UiSkeleton height="38px" width="100%" />
        </div>
      </UiCard>
    </div>

    <!-- 插件卡片列表 -->
    <div v-else-if="filteredPlugins.length > 0" class="plugins-grid">
      <UiCard
        v-for="plugin in filteredPlugins"
        :key="plugin.id"
        padding="md"
        class="plugin-card"
        :class="{ 'is-disabled': !plugin.enabled }"
      >
        <div class="plugin-card-inner">
          <!-- 顶部图标、名称、版本与开关 -->
          <div class="plugin-head">
            <div class="plugin-identity">
              <div
                class="plugin-avatar"
                :class="{ 'is-emby': isEmbyPlugin(plugin) }"
                aria-hidden="true"
              >
                <UiIcon
                  :name="isEmbyPlugin(plugin) ? 'brand-emby' : 'plugins'"
                  :size="isEmbyPlugin(plugin) ? 28 : 22"
                />
              </div>
              <div class="plugin-title-wrap">
                <div class="plugin-name-row">
                  <h2 class="plugin-name">{{ plugin.name }}</h2>
                  <UiBadge variant="neutral" size="sm">v{{ plugin.version }}</UiBadge>
                </div>
                <div class="plugin-meta-tags">
                  <code class="plugin-id">{{ plugin.id }}</code>
                  <UiBadge
                    :variant="isEmbyPlugin(plugin) ? 'info' : 'neutral'"
                    size="sm"
                  >
                    {{ isEmbyPlugin(plugin) ? '内置引擎' : '扩展插件' }}
                  </UiBadge>
                  <UiBadge
                    :variant="plugin.enabled ? 'success' : 'neutral'"
                    :dot="plugin.enabled"
                    size="sm"
                  >
                    {{ plugin.enabled ? '已启用' : '已停用' }}
                  </UiBadge>
                </div>
              </div>
            </div>

            <div class="plugin-switch-wrap">
              <UiSwitch
                :key="`${plugin.id}-${switchRenderVersion[plugin.id] || 0}`"
                :model-value="plugin.enabled"
                :disabled="togglingId === plugin.id"
                :aria-label="`切换插件 ${plugin.name} 启用状态`"
                size="md"
                @update:model-value="(val: boolean) => handleToggleEnabled(plugin, val)"
              />
            </div>
          </div>

          <!-- 描述说明 -->
          <p class="plugin-desc">
            {{ plugin.description || '转换原始 Webhook 请求负载并输出标准化通知结构。' }}
          </p>

          <!-- 元信息网格 -->
          <div class="meta-grid">
            <div class="meta-cell">
              <span class="meta-label">维护作者</span>
              <span class="meta-val">{{ plugin.author || 'Notify' }}</span>
            </div>
            <div class="meta-cell">
              <span class="meta-label">表单模式</span>
              <span class="meta-val">
                {{ plugin.ui ? 'Schema 动态表单' : `智能配置 (${getSettingsCount(plugin)} 项)` }}
              </span>
            </div>
            <div class="meta-cell span-two">
              <span class="meta-label">加载时间</span>
              <span class="meta-val meta-mono">
                {{ plugin.loadedAt ? formatTimestamp(plugin.loadedAt) : '系统启动加载' }}
              </span>
            </div>
          </div>

          <!-- 绑定应用展示 -->
          <div class="bound-apps-row">
            <span class="bound-label">关联应用：</span>
            <div v-if="getBoundApps(plugin.id).length > 0" class="bound-badges">
              <UiBadge
                v-for="app in getBoundApps(plugin.id)"
                :key="app.appId"
                variant="primary"
                size="sm"
              >
                {{ app.name || app.appId }}
              </UiBadge>
            </div>
            <span v-else class="unbound-text">暂未绑定应用</span>
          </div>

          <!-- 底部操作栏：参数配置 + 沙盒测试 -->
          <div class="plugin-actions">
            <UiButton
              variant="tonal"
              size="sm"
              icon="sliders"
              @click="openPluginDialog(plugin, 'settings')"
            >
              参数配置
            </UiButton>
            <UiButton
              variant="secondary"
              size="sm"
              icon="play"
              @click="openPluginDialog(plugin, 'sandbox')"
            >
              沙盒测试
            </UiButton>
          </div>
        </div>
      </UiCard>
    </div>

    <!-- 搜索无结果 -->
    <UiCard v-else-if="store.list.length > 0" padding="lg">
      <UiEmptyState
        icon="search"
        title="未找到匹配的插件"
        description="请尝试调整搜索词或切换启用状态筛选条件"
      >
        <template #action>
          <UiButton variant="secondary" icon="refresh" @click="resetFilters">
            重置筛选
          </UiButton>
        </template>
      </UiEmptyState>
    </UiCard>

    <!-- 空状态 -->
    <UiCard v-else padding="lg">
      <UiEmptyState
        icon="plugins"
        title="暂无已加载插件"
        description="系统尚未检测到可用插件，您可在服务端插件目录部署 .so 插件后点击刷新。"
      >
        <template #action>
          <UiButton
            variant="primary"
            icon="refresh"
            :loading="store.loading"
            @click="refreshAll"
          >
            重新扫描插件
          </UiButton>
        </template>
      </UiEmptyState>
    </UiCard>

    <!-- 插件参数配置与沙盒测试双模态工作台 -->
    <PluginSettingsDialog
      v-model="showDialog"
      :plugin="activePlugin"
      :initial-tab="dialogTab"
    />
  </div>
</template>

<style scoped>
.plugins-page {
  display: flex;
  flex-direction: column;
  gap: 20px;
  width: 100%;
  min-width: 0;
}

.page-hero {
  display: flex;
  flex-wrap: wrap;
  align-items: flex-start;
  justify-content: space-between;
  gap: 16px;
}

.hero-main {
  display: flex;
  flex-direction: column;
  gap: 12px;
  min-width: 0;
  flex: 1 1 300px;
}

.hero-title-row {
  display: flex;
  align-items: flex-start;
  gap: 12px;
}

.hero-icon-badge {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 44px;
  height: 44px;
  border-radius: var(--radius-md, 12px);
  background: var(--accent-primary-soft);
  color: var(--accent-primary);
  flex-shrink: 0;
}

.page-title {
  margin: 0;
  font-size: 1.375rem;
  font-weight: 700;
  line-height: 1.25;
  color: var(--text-primary);
}

.page-subtitle {
  margin: 4px 0 0;
  font-size: 0.875rem;
  line-height: 1.5;
  color: var(--text-secondary);
}

.kpi-strip {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.kpi-pill {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 4px 10px;
  border-radius: 999px;
  background: var(--bg-subtle);
  border: 1px solid var(--border-subtle);
  font-size: 0.8125rem;
}

.kpi-label {
  color: var(--text-secondary);
}

.kpi-val {
  font-family: var(--font-mono);
  font-weight: 600;
  color: var(--text-primary);
}

.kpi-val--success {
  color: var(--color-success);
}

.kpi-val--accent {
  color: var(--accent-primary);
}

.hero-actions {
  display: flex;
  align-items: center;
  gap: 10px;
}

.toolbar-card {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 12px 14px;
  border-radius: var(--radius-lg, 16px);
  background: var(--bg-surface);
  border: 1px solid var(--border-subtle);
}

.search-box {
  flex: 1 1 260px;
  min-width: 0;
}

.filter-tabs {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}

.filter-pill {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  min-height: 44px;
  padding: 0 14px;
  border-radius: 999px;
  border: 1px solid var(--border-subtle);
  background: var(--bg-subtle);
  color: var(--text-secondary);
  font-size: 0.8125rem;
  font-weight: 500;
  cursor: pointer;
  transition: background-color 0.16s ease, color 0.16s ease, border-color 0.16s ease;
}

.filter-pill:hover {
  background: var(--bg-hover);
  color: var(--text-primary);
}

.filter-pill.is-active {
  background: var(--accent-primary-soft);
  border-color: var(--accent-primary);
  color: var(--accent-primary);
  font-weight: 600;
}

.pill-count {
  font-family: var(--font-mono);
  font-size: 0.75rem;
  opacity: 0.85;
}

.plugins-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(min(100%, 360px), 1fr));
  gap: 16px;
  width: 100%;
  min-width: 0;
}

.plugin-card {
  height: 100%;
  min-width: 0;
  transition: opacity 0.2s ease;
}

.plugin-card.is-disabled {
  opacity: 0.82;
}

.plugin-card-inner {
  display: flex;
  flex-direction: column;
  gap: 14px;
  height: 100%;
  min-width: 0;
}

.plugin-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  min-width: 0;
}

.plugin-identity {
  display: flex;
  align-items: flex-start;
  gap: 12px;
  min-width: 0;
  flex: 1;
}

.plugin-avatar {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 44px;
  height: 44px;
  border-radius: var(--radius-md, 12px);
  background: var(--bg-subtle);
  border: 1px solid var(--border-subtle);
  color: var(--accent-primary);
  flex-shrink: 0;
}

.plugin-avatar.is-emby {
  background: rgba(82, 181, 75, 0.12);
  border-color: rgba(82, 181, 75, 0.28);
}

.plugin-title-wrap {
  min-width: 0;
  flex: 1;
}

.plugin-name-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
}

.plugin-name {
  margin: 0;
  font-size: 1.0625rem;
  font-weight: 600;
  line-height: 1.3;
  color: var(--text-primary);
  overflow-wrap: anywhere;
}

.plugin-meta-tags {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
  margin-top: 6px;
}

.plugin-id {
  font-family: var(--font-mono);
  font-size: 0.75rem;
  padding: 2px 7px;
  border-radius: var(--radius-sm, 8px);
  background: var(--bg-subtle);
  color: var(--text-secondary);
  overflow-wrap: anywhere;
}

.plugin-switch-wrap {
  flex-shrink: 0;
}

.plugin-desc {
  margin: 0;
  font-size: 0.875rem;
  line-height: 1.5;
  color: var(--text-secondary);
  overflow-wrap: anywhere;
}

.meta-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 8px;
  padding: 10px 12px;
  border-radius: var(--radius-md, 12px);
  background: var(--bg-subtle);
  border: 1px solid var(--border-subtle);
}

.meta-cell {
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
}

.meta-cell.span-two {
  grid-column: 1 / -1;
}

.meta-label {
  font-size: 0.6875rem;
  color: var(--text-muted);
}

.meta-val {
  font-size: 0.8125rem;
  font-weight: 500;
  color: var(--text-primary);
  overflow-wrap: anywhere;
}

.meta-mono {
  font-family: var(--font-mono);
  font-size: 0.75rem;
}

.bound-apps-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
  margin-top: auto;
  min-width: 0;
}

.bound-label {
  font-size: 0.75rem;
  color: var(--text-muted);
  flex-shrink: 0;
}

.bound-badges {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}

.unbound-text {
  font-size: 0.75rem;
  color: var(--text-muted);
}

.plugin-actions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px;
  padding-top: 12px;
  border-top: 1px solid var(--border-subtle);
}

.plugin-actions :deep(button) {
  flex: 1 1 120px;
}

@media (max-width: 640px) {
  .hero-actions {
    width: 100%;
  }

  .hero-actions :deep(button) {
    width: 100%;
  }

  .meta-grid {
    grid-template-columns: minmax(0, 1fr);
  }

  .plugin-actions :deep(button) {
    min-height: 44px;
  }
}

@media (prefers-reduced-motion: reduce) {
  .filter-pill,
  .plugin-card {
    transition: none;
  }
}
</style>
