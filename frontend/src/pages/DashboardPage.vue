<template>
  <div class="dashboard-page">
    <!-- 1. 顶部运行态势横幅 + 实时消息路由架构图 -->
    <UiCard glass padding="lg" class="architecture-hero-card" data-enter>
      <div class="hero-top-row">
        <div class="hero-headline-group">
          <div class="hero-pills">
            <UiBadge :variant="healthState.online ? 'success' : 'danger'" dot size="md">
              {{ healthState.online ? '核心路由引擎在线' : '后端健康检查异常' }}
            </UiBadge>
            <UiBadge v-if="displayVersion" variant="neutral" size="sm">
              {{ displayVersion }}
            </UiBadge>
            <UiBadge :variant="healthState.authRequired ? 'warning' : 'info'" size="sm">
              {{ healthState.authRequired ? '管理鉴权已开启' : '开放管理模式' }}
            </UiBadge>
          </div>
          <h1 class="hero-title">通知编排与分发总览</h1>
          <p class="hero-desc">
            实时监控 HTTP Webhook、插件事件解析、Go 模板渲染与多渠道并发投递拓扑
          </p>
        </div>

        <div class="hero-quick-actions">
          <UiButton
            variant="secondary"
            size="md"
            icon="logs"
            @click="router.push('/logs')"
          >
            实时日志流
          </UiButton>
          <UiButton
            variant="primary"
            size="md"
            icon="plus"
            @click="router.push('/apps')"
          >
            配置通知应用
          </UiButton>
        </div>
      </div>

      <!-- 实时路由架构图（纯 HTML + SVG 脉冲信号线，遵循 prefers-reduced-motion） -->
      <div class="routing-diagram" role="region" aria-label="Notify 实时消息路由架构图">
        <!-- 阶段 1：接入源 -->
        <div class="arch-stage stage-inbound">
          <div class="stage-header">
            <span class="stage-step">01</span>
            <span class="stage-title">事件接入层 · Inbound</span>
          </div>
          <div class="stage-nodes">
            <div class="arch-node">
              <UiIcon name="globe" :size="18" class="node-accent-icon" />
              <div class="node-meta">
                <span class="node-name">Webhook / HTTP API</span>
                <span class="node-sub">POST · GET · PUT · FormData</span>
              </div>
              <UiBadge variant="info" size="sm">{{ enabledAppsCount }} 活跃</UiBadge>
            </div>
            <div class="arch-node">
              <UiIcon name="brand-emby" :size="18" />
              <div class="node-meta">
                <span class="node-name">插件载荷转换器</span>
                <span class="node-sub">Emby 媒体事件 &amp; 外部 .so 插件</span>
              </div>
              <UiBadge :variant="enabledPluginsCount > 0 ? 'success' : 'neutral'" size="sm">
                {{ enabledPluginsCount }}/{{ pluginsCount }} 启用
              </UiBadge>
            </div>
          </div>
        </div>

        <!-- 连接轨道左 -->
        <div class="arch-connector" aria-hidden="true">
          <svg class="connector-svg is-desktop" viewBox="0 0 80 100" preserveAspectRatio="none">
            <path d="M 0 30 C 36 30, 44 50, 80 50" class="rail-base" />
            <path d="M 0 70 C 36 70, 44 50, 80 50" class="rail-base" />
            <path d="M 0 30 C 36 30, 44 50, 80 50" class="rail-pulse" />
            <path d="M 0 70 C 36 70, 44 50, 80 50" class="rail-pulse delay-1" />
          </svg>
          <div class="connector-vertical is-mobile">
            <span class="vertical-pulse"></span>
          </div>
        </div>

        <!-- 阶段 2：核心引擎 -->
        <div class="arch-stage stage-engine">
          <div class="engine-core-box">
            <div class="engine-ring">
              <UiIcon name="notify-logo" :size="32" />
            </div>
            <div class="engine-title">Notify 路由核心</div>
            <div class="engine-subtitle">鉴权校验 · 字段映射 · Go 模板渲染</div>
            <div class="engine-metrics">
              <span class="engine-stat">
                <strong>{{ enabledAppsCount }}</strong> 活跃应用
              </span>
              <span class="engine-dot" aria-hidden="true">·</span>
              <span class="engine-stat">
                <strong>{{ templatesCount }}</strong> 消息模板
              </span>
            </div>
          </div>
        </div>

        <!-- 连接轨道右 -->
        <div class="arch-connector" aria-hidden="true">
          <svg class="connector-svg is-desktop" viewBox="0 0 80 100" preserveAspectRatio="none">
            <path d="M 0 50 C 36 50, 44 22, 80 22" class="rail-base" />
            <path d="M 0 50 L 80 50" class="rail-base" />
            <path d="M 0 50 C 36 50, 44 78, 80 78" class="rail-base" />
            <path d="M 0 50 C 36 50, 44 22, 80 22" class="rail-pulse" />
            <path d="M 0 50 L 80 50" class="rail-pulse delay-1" />
            <path d="M 0 50 C 36 50, 44 78, 80 78" class="rail-pulse delay-2" />
          </svg>
          <div class="connector-vertical is-mobile">
            <span class="vertical-pulse"></span>
          </div>
        </div>

        <!-- 阶段 3：多渠道并发分发 -->
        <div class="arch-stage stage-outbound">
          <div class="stage-header">
            <span class="stage-step">03</span>
            <span class="stage-title">多渠道并发触达 · Channels</span>
          </div>
          <div class="channel-matrix">
            <div
              v-for="ch in channelBreakdown"
              :key="ch.type"
              class="channel-pill"
              :class="{ 'is-active': ch.enabled > 0 }"
            >
              <UiIcon :name="ch.icon" :size="18" />
              <span class="channel-pill-name">{{ ch.label }}</span>
              <span class="channel-pill-count">{{ ch.enabled }}/{{ ch.total }}</span>
            </div>
          </div>
        </div>
      </div>
    </UiCard>

    <!-- 2. 四大核心指标卡片（支持键盘与点击跳转） -->
    <section class="kpi-grid" aria-label="核心资源指标">
      <UiCard
        v-for="kpi in kpiCards"
        :key="kpi.route"
        interactive
        padding="md"
        class="kpi-card"
        role="button"
        tabindex="0"
        :aria-label="`${kpi.label}：已启用 ${kpi.active}，共 ${kpi.total}，点击前往管理`"
        @click="router.push(kpi.route)"
        @keydown.enter.prevent="router.push(kpi.route)"
        @keydown.space.prevent="router.push(kpi.route)"
      >
        <div class="kpi-top">
          <span class="kpi-label">{{ kpi.label }}</span>
          <span class="kpi-icon-wrap" :class="`tone-${kpi.tone}`">
            <UiIcon :name="kpi.icon" :size="20" />
          </span>
        </div>

        <div class="kpi-value-row">
          <span class="kpi-primary-num">{{ kpi.active }}</span>
          <span class="kpi-total-denom">/ {{ kpi.total }} {{ kpi.unit }}</span>
        </div>

        <div class="kpi-progress-track" aria-hidden="true">
          <div
            class="kpi-progress-bar"
            :class="`tone-${kpi.tone}`"
            :style="{ width: `${kpi.percent}%` }"
          ></div>
        </div>

        <div class="kpi-foot">
          <span class="kpi-caption">{{ kpi.caption }}</span>
          <UiIcon name="chevron-right" :size="15" class="kpi-arrow" />
        </div>
      </UiCard>
    </section>

    <!-- 3. 主工作区：左侧「应用路由拓扑列表」 + 右侧「系统与健康检查器」 -->
    <div class="ops-main-grid">
      <!-- 应用路由拓扑列表 -->
      <UiCard padding="lg" class="topology-section-card">
        <template #header>
          <div class="section-card-header">
            <div class="section-title-group">
              <h2 class="section-heading">应用路由拓扑</h2>
              <UiBadge variant="primary" size="sm">{{ appsList.length }} 个应用</UiBadge>
            </div>
            <UiButton
              variant="ghost"
              size="sm"
              icon-right="chevron-right"
              @click="router.push('/apps')"
            >
              管理全部
            </UiButton>
          </div>
        </template>

        <div v-if="pageLoading" class="skeleton-list">
          <UiSkeleton height="96px" :count="3" rounded="var(--radius-md)" />
        </div>

        <UiEmptyState
          v-else-if="appsList.length === 0"
          icon="apps"
          title="尚未创建通知应用"
          description="创建通知应用后，即可生成专属 Webhook 地址并绑定模板、插件与分发渠道。"
        >
          <template #action>
            <UiButton variant="primary" icon="plus" @click="router.push('/apps')">
              创建第一个通知应用
            </UiButton>
          </template>
        </UiEmptyState>

        <div v-else class="topology-list">
          <article
            v-for="app in appsList"
            :key="app.appId"
            class="topology-item"
            :class="{ 'is-disabled': !app.enabled }"
          >
            <div class="topo-row-top">
              <div class="topo-identity">
                <div class="topo-title-line">
                  <h3 class="topo-app-name">{{ app.name }}</h3>
                  <UiBadge :variant="app.enabled ? 'success' : 'neutral'" dot size="sm">
                    {{ app.enabled ? '运行中' : '已停用' }}
                  </UiBadge>
                  <UiBadge
                    :variant="app.auth?.enabled ? 'warning' : 'neutral'"
                    size="sm"
                  >
                    <UiIcon :name="app.auth?.enabled ? 'lock' : 'unlock'" :size="12" />
                    <span>{{ app.auth?.enabled ? 'Token 鉴权' : '公开端点' }}</span>
                  </UiBadge>
                </div>

                <!-- Webhook 端点一键复制 -->
                <div class="endpoint-copy-bar">
                  <code class="endpoint-code">/api/v1/notify/{{ app.appId }}</code>
                  <button
                    type="button"
                    class="inline-copy-btn"
                    :aria-label="`复制应用 ${app.name} 的通知接口地址`"
                    title="复制完整 Webhook URL"
                    @click="copyAppEndpoint(app)"
                  >
                    <UiIcon
                      :name="copiedAppId === app.appId ? 'check' : 'copy'"
                      :size="14"
                    />
                    <span>{{ copiedAppId === app.appId ? '已复制' : '复制地址' }}</span>
                  </button>
                </div>
              </div>

              <!-- 快捷动作：快速测试 & 接入指南 -->
              <div class="topo-actions">
                <UiButton
                  variant="tonal"
                  size="sm"
                  icon="send"
                  :disabled="!app.enabled"
                  :title="app.enabled ? '发送测试通知' : '应用已停用，无法发送测试通知'"
                  @click="openQuickTest(app)"
                >
                  快速测试
                </UiButton>
                <UiButton
                  variant="secondary"
                  size="sm"
                  icon="code"
                  @click="openQuickDocs(app)"
                >
                  接入指南
                </UiButton>
              </div>
            </div>

            <!-- 路由链路可视化：插件/模板 -> 目标渠道品牌图标 -->
            <div class="topo-pipeline">
              <div class="pipeline-step">
                <template v-if="app.pluginId">
                  <UiIcon
                    :name="app.pluginId === 'emby' ? 'brand-emby' : 'plugins'"
                    :size="16"
                  />
                  <span class="step-kind">插件转换:</span>
                  <strong class="step-val">{{ getPluginDisplayName(app.pluginId) }}</strong>
                </template>
                <template v-else>
                  <UiIcon name="templates" :size="16" class="muted-icon" />
                  <span class="step-kind">消息模板:</span>
                  <strong class="step-val">{{ getTemplateDisplayName(app.templateId) }}</strong>
                </template>
              </div>

              <span class="pipeline-arrow" aria-hidden="true">→</span>

              <div class="pipeline-targets">
                <template v-if="app.notifiers && app.notifiers.length > 0">
                  <span
                    v-for="notifierKey in app.notifiers"
                    :key="notifierKey"
                    class="target-notifier-chip"
                    :class="{ 'is-inactive': !isNotifierEnabled(notifierKey) }"
                  >
                    <UiIcon :name="getNotifierBrandIcon(notifierKey)" :size="15" />
                    <span>{{ notifierKey }}</span>
                  </span>
                </template>
                <span v-else class="no-target-text">未绑定通知渠道</span>
              </div>
            </div>
          </article>
        </div>
      </UiCard>

      <!-- 右侧：系统与健康检查器 -->
      <div class="inspector-column">
        <UiCard padding="lg" class="inspector-card">
          <template #header>
            <div class="section-card-header">
              <div class="section-title-group">
                <h2 class="section-heading">系统健康检查器</h2>
              </div>
              <UiButton
                variant="secondary"
                size="sm"
                icon="refresh"
                :loading="statusLoading"
                aria-label="刷新健康状态"
                @click="checkSystemStatus"
              >
                刷新
              </UiButton>
            </div>
          </template>

          <dl class="health-kv-list">
            <div class="health-kv-row">
              <dt class="kv-term">
                <UiIcon name="shield" :size="16" />
                <span>/api/v1/health</span>
              </dt>
              <dd class="kv-detail">
                <UiBadge :variant="healthState.online ? 'success' : 'danger'" dot size="sm">
                  {{ healthState.statusText }}
                </UiBadge>
              </dd>
            </div>

            <div class="health-kv-row">
              <dt class="kv-term">
                <UiIcon name="layers" :size="16" />
                <span>引擎版本</span>
              </dt>
              <dd class="kv-detail mono-text">{{ displayVersion || 'dev' }}</dd>
            </div>

            <div class="health-kv-row">
              <dt class="kv-term">
                <UiIcon :name="healthState.authRequired ? 'lock' : 'unlock'" :size="16" />
                <span>管理端鉴权</span>
              </dt>
              <dd class="kv-detail">
                {{ healthState.authRequired ? 'HTTP Basic 已启用' : '未启用（免密访问）' }}
              </dd>
            </div>

            <div class="health-kv-row">
              <dt class="kv-term">
                <UiIcon name="bolt" :size="16" />
                <span>就绪 Webhook 端点</span>
              </dt>
              <dd class="kv-detail mono-text">{{ healthState.supportedCount }} 个活跃入口</dd>
            </div>

            <div class="health-kv-row">
              <dt class="kv-term">
                <UiIcon name="terminal" :size="16" />
                <span>最近检查时间</span>
              </dt>
              <dd class="kv-detail mono-text">{{ healthState.lastChecked || currentTime }}</dd>
            </div>
          </dl>

          <div class="quick-nav-section">
            <div class="quick-nav-label">快速操作入口</div>
            <div class="quick-nav-grid">
              <UiButton
                variant="secondary"
                size="md"
                icon="apps"
                @click="router.push('/apps')"
              >
                新建应用
              </UiButton>
              <UiButton
                variant="secondary"
                size="md"
                icon="notifiers"
                @click="router.push('/notifiers')"
              >
                添加渠道
              </UiButton>
              <UiButton
                variant="secondary"
                size="md"
                icon="templates"
                @click="router.push('/templates')"
              >
                编辑模板
              </UiButton>
              <UiButton
                variant="secondary"
                size="md"
                icon="plugins"
                @click="router.push('/plugins')"
              >
                配置插件
              </UiButton>
            </div>
          </div>
        </UiCard>
      </div>
    </div>

    <!-- 仪表盘内直接唤起：快速测试 & 接入文档对话框 -->
    <TestNotificationDialog v-model="showTestDialog" :app="testingApp" />
    <NotifyHelpDialog v-model="showHelpDialog" :app="helpApp" />
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import {
  UiBadge,
  UiButton,
  UiCard,
  UiEmptyState,
  UiIcon,
  UiSkeleton,
} from '@/components/ui'
import TestNotificationDialog from '@/components/dialog/TestNotificationDialog.vue'
import NotifyHelpDialog from '@/components/dialog/NotifyHelpDialog.vue'
import { useAuthStore } from '@/store/auth'
import { useAppsStore } from '@/store/apps'
import { useNotifiersStore } from '@/store/notifiers'
import { useTemplatesStore } from '@/store/templates'
import { usePluginsStore } from '@/store/plugins'
import { useToastNotify } from '@/store/ui'
import { copyToClipboard, getCurrentBaseUrl } from '@/common/utils'
import { NotifierTypeMap, type NotificationApp } from '@/common/types'

const router = useRouter()
const authStore = useAuthStore()
const appsStore = useAppsStore()
const notifiersStore = useNotifiersStore()
const templatesStore = useTemplatesStore()
const pluginsStore = usePluginsStore()
const toast = useToastNotify()

const pageLoading = ref(true)
const statusLoading = ref(false)
const currentTime = ref('')
const copiedAppId = ref('')

const showTestDialog = ref(false)
const testingApp = ref<NotificationApp | null>(null)
const showHelpDialog = ref(false)
const helpApp = ref<NotificationApp | null>(null)

const healthState = reactive({
  online: true,
  statusText: 'healthy',
  authRequired: false,
  version: '',
  supportedCount: 0,
  lastChecked: '',
})

const displayVersion = computed(() => healthState.version || authStore.version || '')

// 应用统计
const appsList = computed(() => Object.values(appsStore.apps))
const appsCount = computed(() => appsList.value.length)
const enabledAppsCount = computed(() => appsList.value.filter((a) => a.enabled).length)

// 渠道统计
const notifiersEntries = computed(() => Object.entries(notifiersStore.notifiers))
const notifiersCount = computed(() => notifiersEntries.value.length)
const enabledNotifiersCount = computed(
  () => notifiersEntries.value.filter(([, n]) => n.enabled).length
)

// 模板统计
const templatesCount = computed(() => Object.keys(templatesStore.templates).length)
const boundTemplatesCount = computed(() => {
  const usedIds = new Set(
    appsList.value.filter((a) => !a.pluginId && a.templateId).map((a) => a.templateId)
  )
  let count = 0
  for (const id of Object.keys(templatesStore.templates)) {
    if (usedIds.has(id)) {
      count++
    }
  }
  return count
})

// 插件统计
const pluginsCount = computed(() => pluginsStore.list.length)
const enabledPluginsCount = computed(() => pluginsStore.list.filter((p) => p.enabled).length)

const calcPercent = (part: number, total: number): number => {
  if (total <= 0) {
    return 0
  }
  return Math.min(100, Math.round((part / total) * 100))
}

const kpiCards = computed(() => [
  {
    route: '/apps',
    label: '通知应用',
    icon: 'apps',
    tone: 'primary',
    active: enabledAppsCount.value,
    total: appsCount.value,
    unit: '个已启用',
    percent: calcPercent(enabledAppsCount.value, appsCount.value),
    caption: appsCount.value > 0 ? `${appsCount.value - enabledAppsCount.value} 个已停用` : '点击创建首个应用',
  },
  {
    route: '/notifiers',
    label: '通知渠道',
    icon: 'notifiers',
    tone: 'success',
    active: enabledNotifiersCount.value,
    total: notifiersCount.value,
    unit: '个已启用',
    percent: calcPercent(enabledNotifiersCount.value, notifiersCount.value),
    caption: notifiersCount.value > 0 ? '支持并发多路投递' : '配置企微 / TG / 钉钉 / 飞书',
  },
  {
    route: '/templates',
    label: '消息模板',
    icon: 'templates',
    tone: 'info',
    active: boundTemplatesCount.value,
    total: templatesCount.value,
    unit: '个被引用',
    percent: calcPercent(boundTemplatesCount.value, templatesCount.value),
    caption: templatesCount.value > 0 ? `共储备 ${templatesCount.value} 套模板` : '前往编写 Go 渲染模板',
  },
  {
    route: '/plugins',
    label: '处理插件',
    icon: 'plugins',
    tone: 'warning',
    active: enabledPluginsCount.value,
    total: pluginsCount.value,
    unit: '个运行中',
    percent: calcPercent(enabledPluginsCount.value, pluginsCount.value),
    caption: pluginsCount.value > 0 ? '含内置 Emby 与外部插件' : '查看已加载插件列表',
  },
])

const channelProviders = [
  { type: NotifierTypeMap.wechatWorkAPPBot, label: '企微应用', icon: 'brand-wechat' },
  { type: NotifierTypeMap.wechatWorkWebhookBot, label: '企微机器人', icon: 'brand-wechat-webhook' },
  { type: NotifierTypeMap.telegramAppBot, label: 'Telegram', icon: 'brand-telegram' },
  { type: NotifierTypeMap.dingTalkAppBot, label: '钉钉', icon: 'brand-dingtalk' },
  { type: NotifierTypeMap.feishuAppBot, label: '飞书', icon: 'brand-feishu' },
] as const

const channelBreakdown = computed(() => {
  return channelProviders.map((provider) => {
    const matching = notifiersEntries.value.filter(([, n]) => n.type === provider.type)
    const enabled = matching.filter(([, n]) => n.enabled).length
    return {
      ...provider,
      total: matching.length,
      enabled,
    }
  })
})

const brandIconByType: Record<string, string> = {
  [NotifierTypeMap.wechatWorkAPPBot]: 'brand-wechat',
  [NotifierTypeMap.wechatWorkWebhookBot]: 'brand-wechat-webhook',
  [NotifierTypeMap.telegramAppBot]: 'brand-telegram',
  [NotifierTypeMap.dingTalkAppBot]: 'brand-dingtalk',
  [NotifierTypeMap.feishuAppBot]: 'brand-feishu',
}

const getNotifierBrandIcon = (notifierKey: string): string => {
  const inst = notifiersStore.notifiers[notifierKey]
  if (!inst) {
    return 'notifiers'
  }
  return brandIconByType[inst.type] || 'notifiers'
}

const isNotifierEnabled = (notifierKey: string): boolean => {
  return Boolean(notifiersStore.notifiers[notifierKey]?.enabled)
}

const getPluginDisplayName = (pluginId: string): string => {
  const found = pluginsStore.getById(pluginId)
  return found ? `${found.name} (${pluginId})` : pluginId
}

const getTemplateDisplayName = (templateId: string): string => {
  if (!templateId) {
    return '未指定'
  }
  const tpl = templatesStore.templates[templateId]
  return tpl ? `${tpl.name} (${templateId})` : templateId
}

const formatNowTime = (): string => {
  return new Date().toLocaleTimeString('zh-CN', { hour12: false })
}

const updateClock = () => {
  currentTime.value = new Date().toLocaleString('zh-CN', { hour12: false })
}

const checkSystemStatus = async () => {
  statusLoading.value = true
  try {
    const data = await authStore.checkSystemStatus()
    healthState.online = true
    healthState.statusText = data?.status || 'healthy'
    healthState.authRequired = Boolean(data?.adminAuthRequired)
    healthState.version = data?.version || ''
    healthState.supportedCount = Array.isArray(data?.supportedApps)
      ? data.supportedApps.length
      : enabledAppsCount.value
    healthState.lastChecked = formatNowTime()
  } catch {
    healthState.online = false
    healthState.statusText = '连接异常'
    healthState.lastChecked = formatNowTime()
  } finally {
    statusLoading.value = false
  }
}

let copyResetTimer: ReturnType<typeof setTimeout> | null = null

const copyAppEndpoint = async (app: NotificationApp) => {
  const fullUrl = `${getCurrentBaseUrl()}/api/v1/notify/${app.appId}`
  const ok = await copyToClipboard(fullUrl)
  if (ok) {
    copiedAppId.value = app.appId
    toast.success(`已复制接口地址：${fullUrl}`)
    if (copyResetTimer) {
      clearTimeout(copyResetTimer)
    }
    copyResetTimer = setTimeout(() => {
      copiedAppId.value = ''
    }, 2000)
  } else {
    toast.error('复制失败，请手动选中复制')
  }
}

const openQuickTest = (app: NotificationApp) => {
  testingApp.value = app
  showTestDialog.value = true
}

const openQuickDocs = (app: NotificationApp) => {
  helpApp.value = app
  showHelpDialog.value = true
}

let pollTimer: ReturnType<typeof setInterval> | null = null

onMounted(async () => {
  updateClock()
  pollTimer = setInterval(() => {
    updateClock()
    checkSystemStatus()
  }, 60000)

  try {
    await Promise.all([
      checkSystemStatus(),
      appsStore.fetchApps(),
      notifiersStore.fetchNotifiers(),
      templatesStore.fetchTemplates(),
      pluginsStore.fetchList(),
    ])
  } catch (error) {
    console.error('加载仪表盘数据失败:', error)
  } finally {
    pageLoading.value = false
  }
})

onUnmounted(() => {
  if (pollTimer) {
    clearInterval(pollTimer)
    pollTimer = null
  }
  if (copyResetTimer) {
    clearTimeout(copyResetTimer)
    copyResetTimer = null
  }
})
</script>

<style scoped>
.dashboard-page {
  display: flex;
  flex-direction: column;
  gap: 20px;
  width: 100%;
  min-width: 0;
}

.architecture-hero-card {
  overflow: hidden;
}

.hero-top-row {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 16px;
  flex-wrap: wrap;
  margin-bottom: 22px;
}

.hero-headline-group {
  min-width: 0;
  flex: 1 1 320px;
}

.hero-pills {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
  margin-bottom: 10px;
}

.hero-title {
  margin: 0;
  font-size: 1.5rem;
  font-weight: 700;
  letter-spacing: -0.02em;
  line-height: 1.25;
  color: var(--text-primary);
}

.hero-desc {
  margin: 6px 0 0;
  font-size: 0.875rem;
  line-height: 1.55;
  color: var(--text-secondary);
}

.hero-quick-actions {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
}

/* 实时路由架构图 */
.routing-diagram {
  display: grid;
  grid-template-columns: minmax(0, 1.15fr) 56px minmax(200px, 0.9fr) 56px minmax(0, 1.2fr);
  align-items: center;
  padding: 18px;
  border-radius: var(--radius-lg);
  background: var(--bg-subtle);
  border: 1px solid var(--border-subtle);
}

.arch-stage {
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.stage-header {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 0.75rem;
  font-weight: 600;
  color: var(--text-muted);
  text-transform: uppercase;
  letter-spacing: 0.04em;
}

.stage-step {
  font-family: var(--font-mono);
  color: var(--accent-primary);
}

.stage-nodes {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.arch-node {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 10px 12px;
  border-radius: var(--radius-md);
  background: var(--bg-surface);
  border: 1px solid var(--border-subtle);
  min-width: 0;
}

.node-accent-icon {
  color: var(--accent-primary);
  flex-shrink: 0;
}

.node-meta {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
}

.node-name {
  font-size: 0.8125rem;
  font-weight: 600;
  color: var(--text-primary);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.node-sub {
  font-size: 0.75rem;
  color: var(--text-muted);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.engine-core-box {
  padding: 16px 14px;
  border-radius: var(--radius-lg);
  background: var(--bg-surface);
  border: 1px solid var(--border-default);
  box-shadow: var(--glass-specular, none);
  text-align: center;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 6px;
}

.engine-ring {
  width: 52px;
  height: 52px;
  border-radius: var(--radius-md);
  background: var(--accent-primary-soft);
  border: 1px solid var(--border-subtle);
  display: flex;
  align-items: center;
  justify-content: center;
}

.engine-title {
  font-size: 0.9375rem;
  font-weight: 700;
  color: var(--text-primary);
}

.engine-subtitle {
  font-size: 0.75rem;
  color: var(--text-secondary);
  line-height: 1.4;
}

.engine-metrics {
  margin-top: 4px;
  display: flex;
  align-items: center;
  justify-content: center;
  flex-wrap: wrap;
  gap: 6px;
  font-size: 0.75rem;
  color: var(--text-secondary);
}

.engine-stat strong {
  color: var(--accent-primary);
  font-family: var(--font-mono);
}

.arch-connector {
  display: flex;
  align-items: center;
  justify-content: center;
}

.connector-svg {
  width: 100%;
  height: 92px;
  overflow: visible;
}

.rail-base {
  fill: none;
  stroke: var(--border-strong);
  stroke-width: 1.5;
  stroke-dasharray: 3 3;
}

.rail-pulse {
  fill: none;
  stroke: var(--accent-primary);
  stroke-width: 2;
  stroke-linecap: round;
  stroke-dasharray: 14 76;
  stroke-dashoffset: 90;
  opacity: 0;
}

@media (prefers-reduced-motion: no-preference) {
  .rail-pulse {
    opacity: 0.9;
    animation: signalFlow 2.8s linear infinite;
  }

  .rail-pulse.delay-1 {
    animation-delay: 0.9s;
  }

  .rail-pulse.delay-2 {
    animation-delay: 1.8s;
  }
}

@keyframes signalFlow {
  to {
    stroke-dashoffset: 0;
  }
}

.is-mobile {
  display: none;
}

.channel-matrix {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.channel-pill {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  padding: 8px 10px;
  border-radius: var(--radius-md);
  background: var(--bg-surface);
  border: 1px solid var(--border-subtle);
  font-size: 0.8125rem;
  opacity: 0.72;
  min-width: 0;
}

.channel-pill.is-active {
  opacity: 1;
  border-color: var(--border-default);
}

.channel-pill-name {
  font-weight: 500;
  color: var(--text-primary);
}

.channel-pill-count {
  font-family: var(--font-mono);
  font-size: 0.75rem;
  color: var(--text-muted);
  padding: 1px 6px;
  border-radius: 999px;
  background: var(--bg-subtle);
}

/* KPI 指标网格 */
.kpi-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 16px;
}

.kpi-card {
  cursor: pointer;
  user-select: none;
  min-height: 136px;
}

.kpi-card:focus-visible {
  outline: 2px solid var(--border-focus);
  outline-offset: 2px;
}

.kpi-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
}

.kpi-label {
  font-size: 0.875rem;
  font-weight: 600;
  color: var(--text-secondary);
}

.kpi-icon-wrap {
  width: 36px;
  height: 36px;
  border-radius: var(--radius-md);
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
}

.kpi-icon-wrap.tone-primary {
  background: var(--accent-primary-soft);
  color: var(--accent-primary);
}

.kpi-icon-wrap.tone-success {
  background: var(--color-success-soft);
  color: var(--color-success);
}

.kpi-icon-wrap.tone-info {
  background: var(--color-info-soft);
  color: var(--color-info);
}

.kpi-icon-wrap.tone-warning {
  background: var(--color-warning-soft);
  color: var(--color-warning);
}

.kpi-value-row {
  margin-top: 12px;
  display: flex;
  align-items: baseline;
  gap: 6px;
}

.kpi-primary-num {
  font-size: 1.875rem;
  font-weight: 700;
  line-height: 1.1;
  font-family: var(--font-mono);
  color: var(--text-primary);
}

.kpi-total-denom {
  font-size: 0.8125rem;
  color: var(--text-muted);
}

.kpi-progress-track {
  margin-top: 12px;
  height: 5px;
  border-radius: 999px;
  background: var(--bg-subtle);
  overflow: hidden;
}

.kpi-progress-bar {
  height: 100%;
  border-radius: 999px;
  transition: width 0.35s ease;
}

.kpi-progress-bar.tone-primary {
  background: var(--accent-primary);
}

.kpi-progress-bar.tone-success {
  background: var(--color-success);
}

.kpi-progress-bar.tone-info {
  background: var(--color-info);
}

.kpi-progress-bar.tone-warning {
  background: var(--color-warning);
}

.kpi-foot {
  margin-top: 10px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  font-size: 0.75rem;
  color: var(--text-muted);
}

.kpi-arrow {
  color: var(--text-muted);
  flex-shrink: 0;
}

/* 主双栏区域 */
.ops-main-grid {
  display: grid;
  grid-template-columns: minmax(0, 1.75fr) minmax(290px, 1fr);
  gap: 20px;
  align-items: start;
}

.section-card-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
}

.section-title-group {
  display: flex;
  align-items: center;
  gap: 10px;
  min-width: 0;
}

.section-heading {
  margin: 0;
  font-size: 1.0625rem;
  font-weight: 700;
  color: var(--text-primary);
}

.skeleton-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.topology-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.topology-item {
  padding: 14px 16px;
  border-radius: var(--radius-md);
  background: var(--bg-subtle);
  border: 1px solid var(--border-subtle);
  display: flex;
  flex-direction: column;
  gap: 12px;
  transition: border-color 0.18s ease, background-color 0.18s ease;
}

.topology-item:hover {
  border-color: var(--border-default);
}

.topology-item.is-disabled {
  opacity: 0.68;
}

.topo-row-top {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
}

.topo-identity {
  flex: 1 1 240px;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.topo-title-line {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}

.topo-app-name {
  margin: 0;
  font-size: 0.96875rem;
  font-weight: 600;
  color: var(--text-primary);
  word-break: break-word;
}

.endpoint-copy-bar {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
  max-width: 100%;
}

.endpoint-code {
  font-family: var(--font-mono);
  font-size: 0.78125rem;
  padding: 4px 8px;
  border-radius: var(--radius-sm);
  background: var(--bg-surface);
  border: 1px solid var(--border-subtle);
  color: var(--text-secondary);
  word-break: break-all;
}

.inline-copy-btn {
  min-height: 36px;
  padding: 4px 10px;
  border-radius: var(--radius-sm);
  border: 1px solid var(--border-default);
  background: var(--bg-surface);
  color: var(--text-secondary);
  font-size: 0.75rem;
  font-weight: 500;
  display: inline-flex;
  align-items: center;
  gap: 5px;
  cursor: pointer;
  transition: background-color 0.16s ease, color 0.16s ease;
}

.inline-copy-btn:hover {
  background: var(--bg-hover);
  color: var(--text-primary);
}

.inline-copy-btn:focus-visible {
  outline: 2px solid var(--border-focus);
  outline-offset: 2px;
}

.topo-actions {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}

.topo-pipeline {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
  padding-top: 10px;
  border-top: 1px dashed var(--border-subtle);
  font-size: 0.8125rem;
}

.pipeline-step {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 4px 10px;
  border-radius: var(--radius-sm);
  background: var(--bg-surface);
  border: 1px solid var(--border-subtle);
  min-width: 0;
  max-width: 100%;
}

.muted-icon {
  color: var(--accent-primary);
  flex-shrink: 0;
}

.step-kind {
  color: var(--text-muted);
  white-space: nowrap;
}

.step-val {
  color: var(--text-primary);
  font-weight: 600;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.pipeline-arrow {
  color: var(--text-muted);
  font-weight: 600;
}

.pipeline-targets {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
  min-width: 0;
}

.target-notifier-chip {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 4px 9px;
  border-radius: 999px;
  background: var(--bg-surface);
  border: 1px solid var(--border-subtle);
  font-size: 0.75rem;
  font-weight: 500;
  color: var(--text-primary);
}

.target-notifier-chip.is-inactive {
  opacity: 0.55;
  text-decoration: line-through;
}

.no-target-text {
  font-size: 0.75rem;
  color: var(--color-warning);
}

/* 右侧检查器卡片 */
.inspector-column {
  min-width: 0;
}

.health-kv-list {
  margin: 0;
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.health-kv-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding-bottom: 12px;
  border-bottom: 1px solid var(--border-subtle);
  flex-wrap: wrap;
}

.kv-term {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  font-size: 0.8125rem;
  color: var(--text-secondary);
}

.kv-detail {
  margin: 0;
  font-size: 0.8125rem;
  font-weight: 600;
  color: var(--text-primary);
}

.mono-text {
  font-family: var(--font-mono);
}

.quick-nav-section {
  margin-top: 18px;
}

.quick-nav-label {
  font-size: 0.75rem;
  font-weight: 600;
  color: var(--text-muted);
  margin-bottom: 10px;
  text-transform: uppercase;
  letter-spacing: 0.04em;
}

.quick-nav-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 10px;
}

/* 响应式断点：1024px / 768px / 390px / 320px */
@media (max-width: 1080px) {
  .routing-diagram {
    grid-template-columns: 1fr;
    gap: 10px;
  }

  .is-desktop {
    display: none;
  }

  .is-mobile {
    display: flex;
  }

  .connector-vertical {
    height: 22px;
    width: 2px;
    background: var(--border-strong);
    position: relative;
    overflow: hidden;
  }

  .vertical-pulse {
    position: absolute;
    inset: 0;
    background: var(--accent-primary);
  }

  .ops-main-grid {
    grid-template-columns: 1fr;
  }
}

@media (max-width: 900px) {
  .kpi-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

@media (max-width: 767px) {
  :deep(.ui-btn) {
    min-height: 44px;
  }
}

@media (max-width: 560px) {
  .kpi-grid {
    grid-template-columns: 1fr;
  }

  .hero-quick-actions {
    width: 100%;
  }

  .hero-quick-actions > * {
    flex: 1 1 auto;
  }

  .topo-actions {
    width: 100%;
  }

  .topo-actions > * {
    flex: 1 1 auto;
  }

  .inline-copy-btn {
    min-height: 44px;
  }
}

@media (max-width: 360px) {
  .routing-diagram {
    padding: 12px;
  }

  .topology-item {
    padding: 12px;
  }

  .quick-nav-grid {
    grid-template-columns: 1fr;
  }
}
</style>
