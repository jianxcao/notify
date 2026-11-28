<template>
  <div class="notifiers-page">
    <!-- 页面标题与新建按钮 -->
    <header class="page-header-bar">
      <div class="header-text">
        <h1 class="page-title">通知渠道管理</h1>
        <p class="page-subtitle">
          统一配置企业微信、Telegram、钉钉与飞书消息触达实例，实时查看各渠道被通知应用引用的依赖关系
        </p>
      </div>

      <div class="header-actions">
        <UiButton
          variant="primary"
          size="md"
          icon="plus"
          @click="openCreateDialog"
        >
          新增通知渠道
        </UiButton>
      </div>
    </header>

    <!-- 搜索与渠道类型筛选栏 -->
    <UiCard padding="md" class="toolbar-card">
      <div class="toolbar-inner">
        <div class="search-wrap">
          <UiInput
            v-model="searchQuery"
            label="搜索通知渠道"
            icon="search"
            clearable
            placeholder="输入渠道实例名称或类型关键词..."
          />
        </div>

        <div class="provider-tabs" role="tablist" aria-label="按通知渠道服务商筛选">
          <button
            v-for="tab in providerFilterTabs"
            :key="tab.value"
            type="button"
            role="tab"
            class="provider-tab-btn"
            :class="{ 'is-active': activeProvider === tab.value }"
            :aria-selected="activeProvider === tab.value"
            @click="activeProvider = tab.value"
          >
            <UiIcon v-if="tab.icon" :name="tab.icon" :size="16" />
            <span>{{ tab.label }}</span>
            <span class="tab-count">{{ tab.count }}</span>
          </button>
        </div>
      </div>
    </UiCard>

    <!-- 加载骨架态 -->
    <div v-if="pageLoading" class="notifiers-grid" role="status" aria-live="polite">
      <UiCard v-for="n in 3" :key="n" padding="md">
        <UiSkeleton height="36px" width="70%" rounded="var(--radius-sm)" />
        <div style="margin-top: 14px">
          <UiSkeleton height="56px" rounded="var(--radius-md)" />
        </div>
        <div style="margin-top: 14px">
          <UiSkeleton height="32px" rounded="var(--radius-sm)" />
        </div>
      </UiCard>
    </div>

    <!-- 空状态：无任何通知渠道 -->
    <UiCard v-else-if="notifierList.length === 0" padding="lg">
      <UiEmptyState
        icon="notifiers"
        title="暂无通知渠道实例"
        description="添加至少一个通知渠道（企业微信、Telegram、钉钉或飞书），即可在通知应用中绑定并投递消息。"
      >
        <template #action>
          <UiButton variant="primary" icon="plus" @click="openCreateDialog">
            新增第一个通知渠道
          </UiButton>
        </template>
      </UiEmptyState>
    </UiCard>

    <!-- 空状态：筛选无结果 -->
    <UiCard v-else-if="filteredNotifiers.length === 0" padding="lg">
      <UiEmptyState
        icon="search"
        title="未找到匹配的渠道实例"
        description="请尝试清除搜索词或切换至其他渠道服务商分类。"
      >
        <template #action>
          <UiButton variant="secondary" icon="refresh" @click="resetFilters">
            重置筛选条件
          </UiButton>
        </template>
      </UiEmptyState>
    </UiCard>

    <!-- 渠道卡片网格 -->
    <section v-else class="notifiers-grid" aria-label="通知渠道实例列表">
      <UiCard
        v-for="item in filteredNotifiers"
        :key="item.key"
        padding="md"
        class="notifier-card"
        :class="{ 'is-disabled': !item.instance.enabled }"
      >
        <!-- 卡片头部：真实全彩品牌图标 + 名称 + 启用开关 -->
        <div class="card-top-row">
          <div class="brand-identity">
            <div class="brand-icon-box">
              <UiIcon :name="getBrandIcon(item.instance.type)" :size="30" />
            </div>
            <div class="identity-meta">
              <h2 class="instance-name">{{ item.key }}</h2>
              <span class="provider-type-label">
                {{ getNotifierTypeName(item.instance.type) }}
              </span>
            </div>
          </div>

          <UiSwitch
            :model-value="item.instance.enabled"
            size="sm"
            :disabled="Boolean(togglingMap[item.key])"
            :aria-label="`切换通知渠道 ${item.key} 启用状态`"
            @update:model-value="(val: boolean) => handleToggleNotifier(item.key, item.instance, val)"
          />
        </div>

        <!-- 状态徽章栏 -->
        <div class="status-badges-row">
          <UiBadge :variant="item.instance.enabled ? 'success' : 'neutral'" dot size="sm">
            {{ item.instance.enabled ? '已启用' : '已停用' }}
          </UiBadge>
          <UiBadge
            :variant="item.boundApps.length > 0 ? 'info' : 'neutral'"
            size="sm"
          >
            <UiIcon name="apps" :size="12" />
            <span>
              {{
                item.boundApps.length > 0
                  ? `已被 ${item.boundApps.length} 个应用绑定`
                  : '暂未绑定应用'
              }}
            </span>
          </UiBadge>
          <UiBadge v-if="item.instance.config?.proxy" variant="neutral" size="sm">
            <UiIcon name="globe" :size="12" />
            <span>已配代理</span>
          </UiBadge>
        </div>

        <!-- 非敏感关键参数摘要 -->
        <div class="config-preview-box">
          <div
            v-for="row in getSafeSummaryRows(item.instance)"
            :key="row.label"
            class="summary-kv"
          >
            <span class="summary-k">{{ row.label }}</span>
            <code class="summary-v">{{ row.value }}</code>
          </div>
        </div>

        <!-- 关联应用依赖指示器 -->
        <div class="bound-apps-section">
          <span class="bound-label">绑定应用：</span>
          <div v-if="item.boundApps.length > 0" class="bound-chips">
            <span
              v-for="app in item.boundApps"
              :key="app.appId"
              class="bound-app-chip"
              :title="`应用 ID: ${app.appId}`"
            >
              <span>{{ app.name }}</span>
              <code class="bound-app-id">{{ app.appId }}</code>
            </span>
          </div>
          <span v-else class="unbound-text">当前无应用依赖，可安全编辑或移除</span>
        </div>

        <!-- 底部操作栏 -->
        <template #footer>
          <div class="card-footer-actions">
            <UiButton
              variant="secondary"
              size="sm"
              icon="edit"
              @click="openEditDialog(item.key)"
            >
              编辑配置
            </UiButton>

            <UiButton
              variant="danger"
              size="sm"
              icon="trash"
              :aria-label="`删除通知渠道 ${item.key}`"
              :title="
                item.boundApps.length > 0
                  ? `正被 ${item.boundApps.length} 个应用引用`
                  : '删除该通知渠道'
              "
              @click="handleDeleteNotifier(item.key, item.boundApps)"
            >
              删除
            </UiButton>
          </div>
        </template>
      </UiCard>
    </section>

    <!-- 新增 / 编辑通知渠道模态框 -->
    <NotifierEditDialog
      v-model="showEditDialog"
      :notifier-key="editingKey"
      :loading="notifiersStore.loading"
      @save="handleSaveNotifier"
      @cancel="closeEditDialog"
    />
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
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
import NotifierEditDialog from '@/components/dialog/NotifierEditDialog.vue'
import { useNotifiersStore, type INotifierInstance } from '@/store/notifiers'
import { useAppsStore } from '@/store/apps'
import { useConfirmDialog } from '@/store/ui'
import { getNotifierTypeName } from '@/common/utils'
import { NotifierTypeMap, type NotificationApp } from '@/common/types'

const notifiersStore = useNotifiersStore()
const appsStore = useAppsStore()
const confirmDialog = useConfirmDialog()

const pageLoading = ref(true)
const searchQuery = ref('')
const activeProvider = ref<string>('all')
const togglingMap = reactive<Record<string, boolean>>({})

const showEditDialog = ref(false)
const editingKey = ref('')

const brandIconMap: Record<string, string> = {
  [NotifierTypeMap.wechatWorkAPPBot]: 'brand-wechat',
  [NotifierTypeMap.wechatWorkWebhookBot]: 'brand-wechat-webhook',
  [NotifierTypeMap.telegramAppBot]: 'brand-telegram',
  [NotifierTypeMap.dingTalkAppBot]: 'brand-dingtalk',
  [NotifierTypeMap.feishuAppBot]: 'brand-feishu',
}

const getBrandIcon = (type: string): string => {
  return brandIconMap[type] || 'notifiers'
}

// 计算每个渠道实例被哪些应用引用
const boundAppsByNotifier = computed<Record<string, NotificationApp[]>>(() => {
  const map: Record<string, NotificationApp[]> = {}
  for (const app of Object.values(appsStore.apps)) {
    if (Array.isArray(app.notifiers)) {
      for (const notifierName of app.notifiers) {
        if (!map[notifierName]) {
          map[notifierName] = []
        }
        map[notifierName].push(app)
      }
    }
  }
  return map
})

const notifierList = computed(() => {
  return Object.entries(notifiersStore.notifiers).map(([key, instance]) => ({
    key,
    instance,
    boundApps: boundAppsByNotifier.value[key] || [],
  }))
})

const providerFilterTabs = computed(() => {
  const countOf = (type: string) =>
    notifierList.value.filter((item) => item.instance.type === type).length

  return [
    { value: 'all', label: '全部渠道', icon: '', count: notifierList.value.length },
    {
      value: NotifierTypeMap.wechatWorkAPPBot,
      label: '企微应用',
      icon: 'brand-wechat',
      count: countOf(NotifierTypeMap.wechatWorkAPPBot),
    },
    {
      value: NotifierTypeMap.wechatWorkWebhookBot,
      label: '企微机器人',
      icon: 'brand-wechat-webhook',
      count: countOf(NotifierTypeMap.wechatWorkWebhookBot),
    },
    {
      value: NotifierTypeMap.telegramAppBot,
      label: 'Telegram',
      icon: 'brand-telegram',
      count: countOf(NotifierTypeMap.telegramAppBot),
    },
    {
      value: NotifierTypeMap.dingTalkAppBot,
      label: '钉钉',
      icon: 'brand-dingtalk',
      count: countOf(NotifierTypeMap.dingTalkAppBot),
    },
    {
      value: NotifierTypeMap.feishuAppBot,
      label: '飞书',
      icon: 'brand-feishu',
      count: countOf(NotifierTypeMap.feishuAppBot),
    },
  ]
})

const filteredNotifiers = computed(() => {
  const keyword = searchQuery.value.trim().toLowerCase()
  return notifierList.value.filter((item) => {
    if (activeProvider.value !== 'all' && item.instance.type !== activeProvider.value) {
      return false
    }
    if (!keyword) {
      return true
    }
    const typeName = getNotifierTypeName(item.instance.type).toLowerCase()
    return item.key.toLowerCase().includes(keyword) || typeName.includes(keyword)
  })
})

const resetFilters = () => {
  searchQuery.value = ''
  activeProvider.value = 'all'
}

const getSafeSummaryRows = (
  inst: INotifierInstance
): Array<{ label: string; value: string }> => {
  const cfg = inst.config || {}
  const rows: Array<{ label: string; value: string }> = []

  switch (inst.type) {
    case NotifierTypeMap.wechatWorkAPPBot:
      rows.push({ label: 'Corp ID', value: cfg.corp_id || '-' })
      rows.push({ label: 'Agent ID', value: cfg.agent_id || '-' })
      rows.push({ label: '默认目标', value: cfg.targets || '@all' })
      break
    case NotifierTypeMap.wechatWorkWebhookBot:
      rows.push({ label: 'Webhook Key', value: cfg.key ? '已配置 (已脱敏)' : '未配置' })
      rows.push({ label: '代理地址', value: cfg.proxy || '直连' })
      break
    case NotifierTypeMap.telegramAppBot:
      rows.push({ label: 'Chat ID', value: cfg.chat_id || '-' })
      rows.push({ label: 'Bot Token', value: cfg.bot_token ? '已配置 (已脱敏)' : '未配置' })
      break
    case NotifierTypeMap.dingTalkAppBot:
      rows.push({ label: 'Access Token', value: cfg.access_token ? '已配置 (已脱敏)' : '未配置' })
      rows.push({ label: '加签密钥', value: cfg.secret ? '已启用加签' : '未配置加签' })
      break
    case NotifierTypeMap.feishuAppBot:
      rows.push({ label: 'App ID', value: cfg.app_id || '-' })
      rows.push({ label: '默认目标', value: cfg.targets || '由请求指定' })
      break
    default:
      rows.push({ label: '类型标识', value: inst.type })
  }

  return rows
}

const handleToggleNotifier = async (
  key: string,
  inst: INotifierInstance,
  nextEnabled: boolean
) => {
  if (togglingMap[key]) {
    return
  }
  const prevEnabled = inst.enabled
  togglingMap[key] = true

  if (notifiersStore.notifiers[key]) {
    notifiersStore.notifiers[key].enabled = nextEnabled
  }

  try {
    await notifiersStore.updateNotifier(key, {
      type: inst.type,
      enabled: nextEnabled,
      config: { ...(inst.config || {}) },
    })
  } catch {
    if (notifiersStore.notifiers[key]) {
      notifiersStore.notifiers[key].enabled = prevEnabled
    }
  } finally {
    togglingMap[key] = false
  }
}

const openCreateDialog = () => {
  editingKey.value = ''
  showEditDialog.value = true
}

const openEditDialog = (key: string) => {
  editingKey.value = key
  showEditDialog.value = true
}

const closeEditDialog = () => {
  showEditDialog.value = false
  editingKey.value = ''
}

const handleSaveNotifier = async (key: string, payload: INotifierInstance) => {
  try {
    await notifiersStore.updateNotifier(key, payload)
    closeEditDialog()
  } catch (error) {
    console.error('保存通知渠道失败:', error)
  }
}

const handleDeleteNotifier = async (key: string, boundApps: NotificationApp[]) => {
  const inUseWarning =
    boundApps.length > 0
      ? `\n\n注意：该渠道当前正被应用「${boundApps.map((a) => a.name).join('、')}」绑定使用，请先解除绑定，否则后端保护策略将拒绝删除。`
      : ''

  const confirmed = await confirmDialog.confirm({
    title: '删除通知渠道',
    message: `确定要删除通知渠道实例「${key}」吗？此操作不可撤销。${inUseWarning}`,
    confirmText: '确认删除',
    cancelText: '取消',
    variant: 'danger',
  })

  if (!confirmed) {
    return
  }

  try {
    await notifiersStore.deleteNotifier(key)
  } catch (error) {
    console.error('删除通知渠道失败:', error)
  }
}

onMounted(async () => {
  try {
    await Promise.all([
      notifiersStore.fetchNotifiers(),
      appsStore.fetchApps(),
    ])
  } catch (error) {
    console.error('加载通知渠道页数据失败:', error)
  } finally {
    pageLoading.value = false
  }
})
</script>

<style scoped>
.notifiers-page {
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
}

.toolbar-inner {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.search-wrap {
  width: 100%;
}

.provider-tabs {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}

.provider-tab-btn {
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
  gap: 7px;
  cursor: pointer;
  transition: all 0.16s ease;
}

.provider-tab-btn:hover {
  background: var(--bg-hover);
  color: var(--text-primary);
}

.provider-tab-btn.is-active {
  background: var(--accent-primary-soft);
  border-color: var(--accent-primary);
  color: var(--accent-primary);
  font-weight: 600;
}

.provider-tab-btn:focus-visible {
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

.provider-tab-btn.is-active .tab-count {
  color: var(--accent-primary);
}

.notifiers-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(min(100%, 340px), 1fr));
  gap: 16px;
  align-items: stretch;
}

.notifier-card {
  display: flex;
  flex-direction: column;
  height: 100%;
  transition: opacity 0.2s ease;
}

.notifier-card.is-disabled {
  opacity: 0.72;
}

.card-top-row {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
}

.brand-identity {
  display: flex;
  align-items: center;
  gap: 12px;
  min-width: 0;
  flex: 1;
}

.brand-icon-box {
  width: 48px;
  height: 48px;
  border-radius: var(--radius-md);
  background: var(--bg-subtle);
  border: 1px solid var(--border-subtle);
  box-shadow: var(--glass-specular, none);
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
}

.identity-meta {
  min-width: 0;
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.instance-name {
  margin: 0;
  font-size: 1.0625rem;
  font-weight: 700;
  color: var(--text-primary);
  word-break: break-word;
}

.provider-type-label {
  font-size: 0.8125rem;
  color: var(--text-secondary);
}

.status-badges-row {
  margin-top: 12px;
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}

.config-preview-box {
  margin-top: 14px;
  padding: 10px 12px;
  border-radius: var(--radius-md);
  background: var(--bg-subtle);
  border: 1px solid var(--border-subtle);
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.summary-kv {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  font-size: 0.78125rem;
}

.summary-k {
  color: var(--text-muted);
  flex-shrink: 0;
}

.summary-v {
  font-family: var(--font-mono);
  font-size: 0.75rem;
  color: var(--text-primary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  max-width: 68%;
}

.bound-apps-section {
  margin-top: 12px;
  display: flex;
  align-items: flex-start;
  gap: 8px;
  flex-wrap: wrap;
  font-size: 0.78125rem;
}

.bound-label {
  color: var(--text-muted);
  font-weight: 600;
  padding-top: 3px;
}

.bound-chips {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
  flex: 1;
  min-width: 0;
}

.bound-app-chip {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 3px 8px;
  border-radius: var(--radius-sm);
  background: var(--color-info-soft);
  border: 1px solid var(--border-subtle);
  font-size: 0.75rem;
  font-weight: 500;
  color: var(--text-primary);
}

.bound-app-id {
  font-family: var(--font-mono);
  font-size: 0.6875rem;
  color: var(--text-secondary);
}

.unbound-text {
  color: var(--text-muted);
  font-size: 0.75rem;
  padding-top: 3px;
}

.card-footer-actions {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  width: 100%;
  flex-wrap: wrap;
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
    width: 100%;
  }

  .provider-tab-btn {
    min-height: 44px;
    flex: 1 1 auto;
    justify-content: center;
  }
}
</style>
