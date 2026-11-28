<template>
  <div class="apps-page">
    <!-- 页面标题与主操作栏 -->
    <header class="page-header-bar">
      <div class="header-text">
        <h1 class="page-title">通知应用管理</h1>
        <p class="page-subtitle">
          配置业务系统的专属 Webhook 入口、访问令牌鉴权、模板/插件编排与多渠道分发策略
        </p>
      </div>

      <div class="header-actions">
        <UiButton
          variant="secondary"
          size="md"
          icon="code"
          @click="openHelpForApp(null)"
        >
          接入文档
        </UiButton>
        <UiButton
          variant="primary"
          size="md"
          icon="plus"
          @click="openCreateDialog"
        >
          创建应用
        </UiButton>
      </div>
    </header>

    <!-- 搜索与状态筛选栏 -->
    <UiCard padding="md" class="toolbar-card">
      <div class="toolbar-inner">
        <div class="search-wrap">
          <UiInput
            v-model="searchQuery"
            label="搜索通知应用"
            icon="search"
            clearable
            placeholder="输入应用名称、App ID 或描述关键词..."
          />
        </div>

        <div class="filter-tabs" role="tablist" aria-label="应用状态筛选">
          <button
            v-for="tab in filterTabs"
            :key="tab.value"
            type="button"
            role="tab"
            class="filter-tab-btn"
            :class="{ 'is-active': activeFilter === tab.value }"
            :aria-selected="activeFilter === tab.value"
            @click="activeFilter = tab.value"
          >
            <span>{{ tab.label }}</span>
            <span class="tab-count">{{ tab.count }}</span>
          </button>
        </div>
      </div>
    </UiCard>

    <!-- 加载骨架态 -->
    <div v-if="pageLoading" class="apps-grid" role="status" aria-live="polite">
      <UiCard v-for="n in 3" :key="n" padding="md">
        <UiSkeleton height="28px" width="60%" rounded="var(--radius-sm)" />
        <div style="margin-top: 12px">
          <UiSkeleton height="18px" width="85%" rounded="var(--radius-sm)" />
        </div>
        <div style="margin-top: 18px">
          <UiSkeleton height="68px" rounded="var(--radius-md)" />
        </div>
      </UiCard>
    </div>

    <!-- 空状态：尚未创建任何应用 -->
    <UiCard v-else-if="allApps.length === 0" padding="lg">
      <UiEmptyState
        icon="apps"
        title="暂无通知应用"
        description="创建第一个通知应用以获取专属 /api/v1/notify/:appId 接入地址，并关联通知渠道与渲染模板。"
      >
        <template #action>
          <UiButton variant="primary" icon="plus" @click="openCreateDialog">
            创建通知应用
          </UiButton>
        </template>
      </UiEmptyState>
    </UiCard>

    <!-- 空状态：筛选无结果 -->
    <UiCard v-else-if="filteredApps.length === 0" padding="lg">
      <UiEmptyState
        icon="search"
        title="未找到匹配的通知应用"
        description="请尝试调整搜索关键词或切换筛选状态标签。"
      >
        <template #action>
          <UiButton variant="secondary" icon="refresh" @click="resetFilters">
            清空筛选条件
          </UiButton>
        </template>
      </UiEmptyState>
    </UiCard>

    <!-- 应用卡片网格 -->
    <section v-else class="apps-grid" aria-label="通知应用列表">
      <UiCard
        v-for="app in filteredApps"
        :key="app.appId"
        padding="md"
        class="app-card"
        :class="{ 'is-disabled': !app.enabled }"
      >
        <!-- 顶部：名称 + 启用开关 -->
        <div class="app-card-top">
          <div class="app-identity">
            <div class="app-icon-tile">
              <UiIcon
                :name="app.pluginId === 'emby' ? 'brand-emby' : 'apps'"
                :size="22"
              />
            </div>
            <div class="app-title-col">
              <h2 class="app-name">{{ app.name }}</h2>
              <div class="app-id-row">
                <code class="app-id-code">{{ app.appId }}</code>
                <button
                  type="button"
                  class="mini-copy-btn"
                  :aria-label="`复制应用 ${app.name} 的通知接口地址`"
                  title="复制完整 Webhook 地址"
                  @click="copyNotifyUrl(app)"
                >
                  <UiIcon
                    :name="copiedId === app.appId ? 'check' : 'copy'"
                    :size="14"
                  />
                  <span>{{ copiedId === app.appId ? '已复制' : '复制 URL' }}</span>
                </button>
              </div>
            </div>
          </div>

          <div class="app-switch-wrap">
            <UiSwitch
              :model-value="app.enabled"
              size="sm"
              :disabled="Boolean(togglingMap[app.appId])"
              :aria-label="`切换应用 ${app.name} 启用状态`"
              @update:model-value="(val: boolean) => handleToggleEnabled(app, val)"
            />
          </div>
        </div>

        <!-- 状态徽章栏 -->
        <div class="app-badges-row">
          <UiBadge :variant="app.enabled ? 'success' : 'neutral'" dot size="sm">
            {{ app.enabled ? '已启用' : '已停用' }}
          </UiBadge>
          <UiBadge :variant="app.auth?.enabled ? 'warning' : 'neutral'" size="sm">
            <UiIcon :name="app.auth?.enabled ? 'lock' : 'unlock'" :size="12" />
            <span>{{ app.auth?.enabled ? 'Bearer Token 鉴权' : '免鉴权调用' }}</span>
          </UiBadge>
          <UiBadge v-if="hasFieldMapping(app)" variant="info" size="sm">
            <UiIcon name="sliders" :size="12" />
            <span>自定义字段映射</span>
          </UiBadge>
        </div>

        <!-- 应用描述 -->
        <p v-if="app.description" class="app-desc">
          {{ app.description }}
        </p>

        <!-- 可视化路由管道：Plugin / Template -> Notifiers -->
        <div class="routing-pipeline-box">
          <div class="pipeline-stage-row">
            <span class="stage-tag">解析引擎</span>
            <div class="stage-content">
              <template v-if="app.pluginId">
                <span class="processor-pill is-plugin">
                  <UiIcon
                    :name="app.pluginId === 'emby' ? 'brand-emby' : 'plugins'"
                    :size="15"
                  />
                  <span>插件 · {{ getPluginLabel(app.pluginId) }}</span>
                </span>
              </template>
              <template v-else>
                <span class="processor-pill is-template">
                  <UiIcon name="templates" :size="15" />
                  <span>模板 · {{ getTemplateLabel(app.templateId) }}</span>
                </span>
              </template>
            </div>
          </div>

          <div class="pipeline-divider" aria-hidden="true"></div>

          <div class="pipeline-stage-row">
            <span class="stage-tag">目标渠道</span>
            <div class="stage-content notifier-chips">
              <template v-if="app.notifiers && app.notifiers.length > 0">
                <span
                  v-for="notifierKey in app.notifiers"
                  :key="notifierKey"
                  class="notifier-chip"
                  :class="{ 'is-disabled-notifier': !isNotifierActive(notifierKey) }"
                  :title="getNotifierTooltip(notifierKey)"
                >
                  <UiIcon :name="getNotifierBrandIcon(notifierKey)" :size="15" />
                  <span>{{ notifierKey }}</span>
                </span>
              </template>
              <span v-else class="empty-notifiers-hint">未绑定任何通知渠道</span>
            </div>
          </div>
        </div>

        <!-- 底部操作栏 -->
        <template #footer>
          <div class="app-card-actions">
            <div class="primary-actions">
              <UiButton
                variant="tonal"
                size="sm"
                icon="send"
                :disabled="!app.enabled"
                :title="app.enabled ? '发送测试通知' : '应用已停用，请先启用后再测试'"
                @click="openTestDialog(app)"
              >
                测试发送
              </UiButton>
              <UiButton
                variant="ghost"
                size="sm"
                icon="code"
                @click="openHelpForApp(app)"
              >
                接入文档
              </UiButton>
              <UiButton
                variant="ghost"
                size="sm"
                icon="edit"
                @click="openEditDialog(app)"
              >
                编辑
              </UiButton>
            </div>

            <UiButton
              variant="danger"
              size="sm"
              icon="trash"
              :aria-label="`删除应用 ${app.name}`"
              :title="`删除应用 ${app.name}`"
              @click="handleDeleteApp(app)"
            />
          </div>
        </template>
      </UiCard>
    </section>

    <!-- 创建/编辑应用模态框 -->
    <AppEditDialog
      v-model="showEditDialog"
      :editing-app="editingApp"
      :loading="appsStore.loading"
      @save="handleSaveApp"
      @cancel="closeEditDialog"
    />

    <!-- 测试通知发送模态框 -->
    <TestNotificationDialog
      v-model="showTestDialog"
      :app="testingApp"
    />

    <!-- 开发者接入文档模态框 -->
    <NotifyHelpDialog
      v-model="showHelpDialog"
      :app="helpTargetApp"
    />
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, reactive, ref } from 'vue'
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
import AppEditDialog from '@/components/dialog/AppEditDialog.vue'
import NotifyHelpDialog from '@/components/dialog/NotifyHelpDialog.vue'
import TestNotificationDialog from '@/components/dialog/TestNotificationDialog.vue'
import { useAppsStore } from '@/store/apps'
import { useNotifiersStore } from '@/store/notifiers'
import { useTemplatesStore } from '@/store/templates'
import { usePluginsStore } from '@/store/plugins'
import { useConfirmDialog, useToastNotify } from '@/store/ui'
import { copyToClipboard, getCurrentBaseUrl, getNotifierTypeName } from '@/common/utils'
import { NotifierTypeMap, type NotificationApp } from '@/common/types'

type AppFilterType = 'all' | 'enabled' | 'disabled' | 'auth'

const appsStore = useAppsStore()
const notifiersStore = useNotifiersStore()
const templatesStore = useTemplatesStore()
const pluginsStore = usePluginsStore()
const toast = useToastNotify()
const confirmDialog = useConfirmDialog()

const pageLoading = ref(true)
const searchQuery = ref('')
const activeFilter = ref<AppFilterType>('all')
const copiedId = ref('')
const togglingMap = reactive<Record<string, boolean>>({})

const showEditDialog = ref(false)
const editingApp = ref<NotificationApp | null>(null)

const showTestDialog = ref(false)
const testingApp = ref<NotificationApp | null>(null)

const showHelpDialog = ref(false)
const helpTargetApp = ref<NotificationApp | null>(null)

const allApps = computed(() => Object.values(appsStore.apps))

const filterTabs = computed(() => [
  {
    value: 'all' as AppFilterType,
    label: '全部',
    count: allApps.value.length,
  },
  {
    value: 'enabled' as AppFilterType,
    label: '已启用',
    count: allApps.value.filter((a) => a.enabled).length,
  },
  {
    value: 'disabled' as AppFilterType,
    label: '已停用',
    count: allApps.value.filter((a) => !a.enabled).length,
  },
  {
    value: 'auth' as AppFilterType,
    label: '开启鉴权',
    count: allApps.value.filter((a) => Boolean(a.auth?.enabled)).length,
  },
])

const filteredApps = computed(() => {
  const keyword = searchQuery.value.trim().toLowerCase()
  return allApps.value.filter((app) => {
    if (activeFilter.value === 'enabled' && !app.enabled) {
      return false
    }
    if (activeFilter.value === 'disabled' && app.enabled) {
      return false
    }
    if (activeFilter.value === 'auth' && !app.auth?.enabled) {
      return false
    }
    if (!keyword) {
      return true
    }
    const haystack = `${app.name || ''} ${app.appId || ''} ${app.description || ''}`.toLowerCase()
    return haystack.includes(keyword)
  })
})

const resetFilters = () => {
  searchQuery.value = ''
  activeFilter.value = 'all'
}

const brandIconMap: Record<string, string> = {
  [NotifierTypeMap.wechatWorkAPPBot]: 'brand-wechat',
  [NotifierTypeMap.wechatWorkWebhookBot]: 'brand-wechat-webhook',
  [NotifierTypeMap.telegramAppBot]: 'brand-telegram',
  [NotifierTypeMap.dingTalkAppBot]: 'brand-dingtalk',
  [NotifierTypeMap.feishuAppBot]: 'brand-feishu',
}

const getNotifierBrandIcon = (key: string): string => {
  const inst = notifiersStore.notifiers[key]
  return inst ? brandIconMap[inst.type] || 'notifiers' : 'notifiers'
}

const isNotifierActive = (key: string): boolean => {
  return Boolean(notifiersStore.notifiers[key]?.enabled)
}

const getNotifierTooltip = (key: string): string => {
  const inst = notifiersStore.notifiers[key]
  if (!inst) {
    return `${key}（渠道不存在）`
  }
  return `${key} · ${getNotifierTypeName(inst.type)}${inst.enabled ? '' : '（已停用）'}`
}

const getPluginLabel = (pluginId: string): string => {
  const plugin = pluginsStore.getById(pluginId)
  return plugin ? `${plugin.name} (${pluginId})` : pluginId
}

const getTemplateLabel = (templateId: string): string => {
  if (!templateId) {
    return '未指定模板'
  }
  const tpl = templatesStore.templates[templateId]
  return tpl ? `${tpl.name} (${templateId})` : templateId
}

const hasFieldMapping = (app: NotificationApp): boolean => {
  if (!app.fieldMapping) {
    return false
  }
  return Object.values(app.fieldMapping).some((val) => Boolean(val && String(val).trim()))
}

let copyTimer: ReturnType<typeof setTimeout> | null = null

const copyNotifyUrl = async (app: NotificationApp) => {
  const url = `${getCurrentBaseUrl()}/api/v1/notify/${app.appId}`
  const ok = await copyToClipboard(url)
  if (ok) {
    copiedId.value = app.appId
    toast.success(`已复制通知地址：${url}`)
    if (copyTimer) {
      clearTimeout(copyTimer)
    }
    copyTimer = setTimeout(() => {
      copiedId.value = ''
    }, 2000)
  } else {
    toast.error('复制失败，请手动复制')
  }
}

const handleToggleEnabled = async (app: NotificationApp, nextEnabled: boolean) => {
  if (togglingMap[app.appId]) {
    return
  }
  const previousEnabled = app.enabled
  togglingMap[app.appId] = true

  // 乐观更新，如果后端保存失败则回滚
  if (appsStore.apps[app.appId]) {
    appsStore.apps[app.appId].enabled = nextEnabled
  }

  try {
    await appsStore.updateApp(app.appId, {
      ...app,
      enabled: nextEnabled,
      notifiers: [...(app.notifiers || [])],
      auth: app.auth ? { ...app.auth } : { enabled: false, token: '' },
    })
  } catch {
    if (appsStore.apps[app.appId]) {
      appsStore.apps[app.appId].enabled = previousEnabled
    }
  } finally {
    togglingMap[app.appId] = false
  }
}

const openCreateDialog = () => {
  editingApp.value = null
  showEditDialog.value = true
}

const openEditDialog = (app: NotificationApp) => {
  editingApp.value = app
  showEditDialog.value = true
}

const closeEditDialog = () => {
  showEditDialog.value = false
  editingApp.value = null
}

const openTestDialog = (app: NotificationApp) => {
  testingApp.value = app
  showTestDialog.value = true
}

const openHelpForApp = (app: NotificationApp | null) => {
  helpTargetApp.value = app
  showHelpDialog.value = true
}

const handleSaveApp = async (appData: NotificationApp) => {
  try {
    if (editingApp.value) {
      await appsStore.updateApp(editingApp.value.appId, appData)
    } else {
      await appsStore.createApp(appData)
    }
    closeEditDialog()
  } catch (error) {
    console.error('保存应用失败:', error)
  }
}

const handleDeleteApp = async (app: NotificationApp) => {
  const confirmed = await confirmDialog.confirm({
    title: '删除通知应用',
    message: `确定要永久删除通知应用「${app.name} (${app.appId})」吗？删除后调用 /api/v1/notify/${app.appId} 将立即失效。`,
    confirmText: '确认删除',
    cancelText: '取消',
    variant: 'danger',
  })

  if (!confirmed) {
    return
  }

  try {
    await appsStore.deleteApp(app.appId)
  } catch (error) {
    console.error('删除应用失败:', error)
  }
}

onMounted(async () => {
  try {
    await Promise.all([
      appsStore.fetchApps(),
      notifiersStore.fetchNotifiers(),
      templatesStore.fetchTemplates(),
      pluginsStore.fetchList(),
    ])
  } catch (error) {
    console.error('加载应用页数据失败:', error)
  } finally {
    pageLoading.value = false
  }
})

onUnmounted(() => {
  if (copyTimer) {
    clearTimeout(copyTimer)
    copyTimer = null
  }
})
</script>

<style scoped>
.apps-page {
  display: flex;
  flex-direction: column;
  gap: 18px;
  width: 100%;
  min-width: 0;
}

.page-header-bar {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 16px;
  flex-wrap: wrap;
}

.header-text {
  flex: 1 1 280px;
  min-width: 0;
}

.page-title {
  margin: 0;
  font-size: 1.5rem;
  font-weight: 700;
  letter-spacing: -0.02em;
  line-height: 1.25;
  color: var(--text-primary);
}

.page-subtitle {
  margin: 6px 0 0;
  font-size: 0.875rem;
  line-height: 1.55;
  color: var(--text-secondary);
}

.header-actions {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
}

.toolbar-inner {
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  gap: 14px;
  flex-wrap: wrap;
}

.search-wrap {
  flex: 1 1 260px;
  min-width: 0;
}

.filter-tabs {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
}

.filter-tab-btn {
  min-height: 40px;
  padding: 6px 12px;
  border-radius: var(--radius-md);
  border: 1px solid var(--border-subtle);
  background: var(--bg-subtle);
  color: var(--text-secondary);
  font-size: 0.8125rem;
  font-weight: 500;
  display: inline-flex;
  align-items: center;
  gap: 6px;
  cursor: pointer;
  transition: all 0.16s ease;
}

.filter-tab-btn:hover {
  background: var(--bg-hover);
  color: var(--text-primary);
}

.filter-tab-btn.is-active {
  background: var(--accent-primary-soft);
  border-color: var(--accent-primary);
  color: var(--accent-primary);
  font-weight: 600;
}

.filter-tab-btn:focus-visible {
  outline: 2px solid var(--border-focus);
  outline-offset: 2px;
}

.tab-count {
  font-family: var(--font-mono);
  font-size: 0.75rem;
  padding: 1px 6px;
  border-radius: 999px;
  background: var(--bg-surface);
  color: var(--text-muted);
}

.filter-tab-btn.is-active .tab-count {
  color: var(--accent-primary);
}

.apps-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(min(100%, 350px), 1fr));
  gap: 16px;
  align-items: stretch;
}

.app-card {
  display: flex;
  flex-direction: column;
  height: 100%;
  transition: opacity 0.2s ease;
}

.app-card.is-disabled {
  opacity: 0.72;
}

.app-card-top {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
}

.app-identity {
  display: flex;
  align-items: flex-start;
  gap: 12px;
  min-width: 0;
  flex: 1;
}

.app-icon-tile {
  width: 42px;
  height: 42px;
  border-radius: var(--radius-md);
  background: var(--accent-primary-soft);
  color: var(--accent-primary);
  border: 1px solid var(--border-subtle);
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
}

.app-title-col {
  min-width: 0;
  flex: 1;
}

.app-name {
  margin: 0;
  font-size: 1.0625rem;
  font-weight: 700;
  line-height: 1.3;
  color: var(--text-primary);
  word-break: break-word;
}

.app-id-row {
  margin-top: 6px;
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}

.app-id-code {
  font-family: var(--font-mono);
  font-size: 0.75rem;
  padding: 2px 7px;
  border-radius: var(--radius-sm);
  background: var(--bg-subtle);
  border: 1px solid var(--border-subtle);
  color: var(--text-secondary);
  word-break: break-all;
}

.mini-copy-btn {
  min-height: 32px;
  padding: 2px 8px;
  border-radius: var(--radius-sm);
  border: 1px solid var(--border-default);
  background: var(--bg-surface);
  color: var(--text-secondary);
  font-size: 0.75rem;
  display: inline-flex;
  align-items: center;
  gap: 4px;
  cursor: pointer;
  transition: background-color 0.16s ease, color 0.16s ease;
}

.mini-copy-btn:hover {
  background: var(--bg-hover);
  color: var(--text-primary);
}

.mini-copy-btn:focus-visible {
  outline: 2px solid var(--border-focus);
  outline-offset: 2px;
}

.app-switch-wrap {
  flex-shrink: 0;
}

.app-badges-row {
  margin-top: 12px;
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}

.app-desc {
  margin: 12px 0 0;
  font-size: 0.8125rem;
  line-height: 1.55;
  color: var(--text-secondary);
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
  word-break: break-word;
}

.routing-pipeline-box {
  margin-top: 14px;
  padding: 12px;
  border-radius: var(--radius-md);
  background: var(--bg-subtle);
  border: 1px solid var(--border-subtle);
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.pipeline-stage-row {
  display: flex;
  align-items: flex-start;
  gap: 10px;
}

.stage-tag {
  font-size: 0.75rem;
  font-weight: 600;
  color: var(--text-muted);
  min-width: 52px;
  padding-top: 3px;
  flex-shrink: 0;
}

.stage-content {
  flex: 1;
  min-width: 0;
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 6px;
}

.processor-pill {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 4px 10px;
  border-radius: var(--radius-sm);
  background: var(--bg-surface);
  border: 1px solid var(--border-subtle);
  font-size: 0.78125rem;
  font-weight: 500;
  color: var(--text-primary);
  max-width: 100%;
  word-break: break-word;
}

.pipeline-divider {
  height: 1px;
  background: var(--border-subtle);
}

.notifier-chip {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 3px 9px;
  border-radius: 999px;
  background: var(--bg-surface);
  border: 1px solid var(--border-subtle);
  font-size: 0.75rem;
  font-weight: 500;
  color: var(--text-primary);
}

.notifier-chip.is-disabled-notifier {
  opacity: 0.55;
  text-decoration: line-through;
}

.empty-notifiers-hint {
  font-size: 0.75rem;
  color: var(--color-warning);
}

.app-card-actions {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 6px;
  flex-wrap: nowrap;
  width: 100%;
}

.primary-actions {
  display: flex;
  align-items: center;
  gap: 4px;
  flex-wrap: nowrap;
  min-width: 0;
}

.primary-actions :deep(.ui-btn--sm) {
  padding-left: 10px;
  padding-right: 10px;
}

@media (max-width: 360px) {
  .app-card-actions,
  .primary-actions {
    flex-wrap: wrap;
  }
}

@media (max-width: 767px) {
  :deep(.ui-btn) {
    min-height: 44px;
  }
}

@media (max-width: 540px) {
  .header-actions {
    width: 100%;
  }

  .header-actions > * {
    flex: 1 1 auto;
  }

  .filter-tab-btn {
    min-height: 44px;
    flex: 1 1 auto;
    justify-content: center;
  }

  .mini-copy-btn {
    min-height: 44px;
    padding: 4px 10px;
  }
}
</style>
