<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref, shallowRef } from 'vue'
import { useToastNotify } from '@/store/ui'
import { copyToClipboard } from '@/common/utils'
import {
  UiBadge,
  UiButton,
  UiCard,
  UiEmptyState,
  UiIcon,
  UiInput,
  UiSwitch,
} from '@/components/ui'

type LogLevel = 'INFO' | 'WARN' | 'ERROR' | 'DEBUG'
type FilterLevel = 'ALL' | LogLevel

interface LogEntry {
  readonly id: number
  readonly level: LogLevel
  readonly rawLevel: string
  readonly formattedTime: string
  readonly shortTime: string
  readonly msg: string
  readonly extraText: string
  readonly prettyExtra: string
  readonly searchHaystack: string
}

const MAX_LOGS = 1000
const RECONNECT_DELAY_MS = 3000

const toast = useToastNotify()

const logs = shallowRef<readonly LogEntry[]>([])
const pausedBuffer = shallowRef<readonly LogEntry[]>([])

const connectionState = ref<'connecting' | 'connected' | 'reconnecting'>('connecting')
const isPaused = ref(false)
const autoScroll = ref(true)
const userScrolledUp = ref(false)

const selectedLevel = ref<FilterLevel>('ALL')
const searchKeyword = ref('')
const expandedIds = ref<Set<number>>(new Set())

const viewportRef = ref<HTMLElement | null>(null)

let eventSource: EventSource | null = null
let reconnectTimer: ReturnType<typeof setTimeout> | null = null
let scrollRafId: number | null = null
let nextLogId = 1
let unmounted = false

const pad2 = (n: number): string => String(n).padStart(2, '0')

const formatLogTimestamps = (rawTime: unknown): { full: string; short: string } => {
  if (!rawTime) {
    return { full: '--', short: '--:--:--' }
  }
  const d = new Date(String(rawTime))
  if (Number.isNaN(d.getTime())) {
    const fallback = String(rawTime)
    return { full: fallback, short: fallback }
  }
  const yyyy = d.getFullYear()
  const mm = pad2(d.getMonth() + 1)
  const dd = pad2(d.getDate())
  const hh = pad2(d.getHours())
  const mi = pad2(d.getMinutes())
  const ss = pad2(d.getSeconds())
  const ms = String(d.getMilliseconds()).padStart(3, '0')
  return {
    full: `${yyyy}-${mm}-${dd} ${hh}:${mi}:${ss}.${ms}`,
    short: `${hh}:${mi}:${ss}.${ms}`,
  }
}

const normalizeLevel = (raw: unknown): LogLevel => {
  const upper = String(raw || 'INFO').trim().toUpperCase()
  if (upper === 'WARN' || upper === 'WARNING') {
    return 'WARN'
  }
  if (upper === 'ERROR' || upper === 'ERR' || upper === 'FATAL' || upper === 'PANIC') {
    return 'ERROR'
  }
  if (upper === 'DEBUG' || upper === 'TRACE') {
    return 'DEBUG'
  }
  return 'INFO'
}

const normalizeLogEntry = (raw: Record<string, any>): LogEntry => {
  const extra: Record<string, any> = {}
  let hasExtra = false

  for (const key of Object.keys(raw)) {
    if (key !== 'level' && key !== 'time' && key !== 'msg' && key !== '_k') {
      extra[key] = raw[key]
      hasExtra = true
    }
  }

  const level = normalizeLevel(raw.level)
  const rawLevel = String(raw.level || level).toUpperCase()
  const { full, short } = formatLogTimestamps(raw.time)
  const msg = raw.msg !== undefined && raw.msg !== null ? String(raw.msg) : ''
  const extraText = hasExtra ? JSON.stringify(extra) : ''
  const prettyExtra = hasExtra ? JSON.stringify(extra, null, 2) : ''
  const searchHaystack = `${rawLevel} ${full} ${msg} ${extraText}`.toLowerCase()

  return Object.freeze({
    id: nextLogId++,
    level,
    rawLevel,
    formattedTime: full,
    shortTime: short,
    msg,
    extraText,
    prettyExtra,
    searchHaystack,
  })
}

const levelCounts = computed(() => {
  const counts: Record<FilterLevel, number> = {
    ALL: logs.value.length,
    INFO: 0,
    WARN: 0,
    ERROR: 0,
    DEBUG: 0,
  }
  for (const entry of logs.value) {
    counts[entry.level]++
  }
  return counts
})

const filteredLogs = computed<readonly LogEntry[]>(() => {
  const lvl = selectedLevel.value
  const kw = searchKeyword.value.trim().toLowerCase()
  if (lvl === 'ALL' && !kw) {
    return logs.value
  }
  return logs.value.filter((entry) => {
    if (lvl !== 'ALL' && entry.level !== lvl) {
      return false
    }
    if (kw && !entry.searchHaystack.includes(kw)) {
      return false
    }
    return true
  })
})

const statusBadgeMeta = computed<{
  label: string
  variant: 'success' | 'warning' | 'info'
}>(() => {
  if (isPaused.value) {
    return { label: '已暂停', variant: 'warning' }
  }
  if (connectionState.value === 'connected') {
    return { label: '已连接', variant: 'success' }
  }
  return { label: '重连中', variant: 'info' }
})

const levelTabs: Array<{ key: FilterLevel; label: string }> = [
  { key: 'ALL', label: '全部' },
  { key: 'INFO', label: 'INFO' },
  { key: 'WARN', label: 'WARN' },
  { key: 'ERROR', label: 'ERROR' },
  { key: 'DEBUG', label: 'DEBUG' },
]

const scheduleScrollToBottom = () => {
  if (!autoScroll.value || isPaused.value) {
    return
  }
  if (scrollRafId !== null) {
    cancelAnimationFrame(scrollRafId)
  }
  scrollRafId = requestAnimationFrame(() => {
    scrollRafId = null
    void nextTick(() => {
      const el = viewportRef.value
      if (el && autoScroll.value) {
        el.scrollTop = el.scrollHeight
        userScrolledUp.value = false
      }
    })
  })
}

const handleViewportScroll = () => {
  const el = viewportRef.value
  if (!el) {
    return
  }
  const distanceFromBottom = el.scrollHeight - el.scrollTop - el.clientHeight
  if (distanceFromBottom > 56) {
    userScrolledUp.value = true
  } else {
    userScrolledUp.value = false
  }
}

const jumpToLatest = () => {
  autoScroll.value = true
  userScrolledUp.value = false
  const el = viewportRef.value
  if (el) {
    el.scrollTop = el.scrollHeight
  }
}

const appendEntries = (incoming: LogEntry[]) => {
  if (incoming.length === 0) {
    return
  }
  if (isPaused.value) {
    const nextBuf = pausedBuffer.value.concat(incoming)
    pausedBuffer.value =
      nextBuf.length > MAX_LOGS ? nextBuf.slice(nextBuf.length - MAX_LOGS) : nextBuf
    return
  }

  const combined = logs.value.concat(incoming)
  logs.value =
    combined.length > MAX_LOGS ? combined.slice(combined.length - MAX_LOGS) : combined
  scheduleScrollToBottom()
}

const togglePause = () => {
  if (isPaused.value) {
    isPaused.value = false
    if (pausedBuffer.value.length > 0) {
      const merged = logs.value.concat(pausedBuffer.value)
      logs.value = merged.length > MAX_LOGS ? merged.slice(merged.length - MAX_LOGS) : merged
      pausedBuffer.value = []
    }
    scheduleScrollToBottom()
  } else {
    isPaused.value = true
  }
}

const clearLogs = () => {
  logs.value = []
  pausedBuffer.value = []
  expandedIds.value = new Set()
  toast.info('已清空当前控制台日志')
}

const toggleExpandRow = (entry: LogEntry) => {
  if (!entry.extraText) {
    return
  }
  const next = new Set(expandedIds.value)
  if (next.has(entry.id)) {
    next.delete(entry.id)
  } else {
    next.add(entry.id)
  }
  expandedIds.value = next
}

const buildPlainLogText = (): string => {
  return filteredLogs.value
    .map((item) => {
      const suffix = item.extraText ? ` ${item.extraText}` : ''
      return `[${item.formattedTime}] [${item.level}] ${item.msg}${suffix}`
    })
    .join('\n')
}

const handleCopyLogs = async () => {
  if (filteredLogs.value.length === 0) {
    toast.warning('当前没有可复制的日志')
    return
  }
  const ok = await copyToClipboard(buildPlainLogText())
  if (ok) {
    toast.success(`已复制 ${filteredLogs.value.length} 条日志到剪贴板`)
  } else {
    toast.error('复制日志失败')
  }
}

const handleDownloadLogs = () => {
  if (filteredLogs.value.length === 0) {
    toast.warning('当前没有可导出的日志')
    return
  }
  const content = buildPlainLogText()
  const blob = new Blob([content], { type: 'text/plain;charset=utf-8' })
  const url = URL.createObjectURL(blob)
  const stamp = new Date().toISOString().replace(/[:.]/g, '-').slice(0, 19)
  const link = document.createElement('a')
  link.href = url
  link.download = `notify-logs-${stamp}.log`
  document.body.appendChild(link)
  link.click()
  document.body.removeChild(link)
  URL.revokeObjectURL(url)
  toast.success(`已下载日志文件 (${filteredLogs.value.length} 条)`)
}

const closeStreamCleanly = () => {
  if (reconnectTimer !== null) {
    clearTimeout(reconnectTimer)
    reconnectTimer = null
  }
  if (eventSource) {
    eventSource.onopen = null
    eventSource.onmessage = null
    eventSource.onerror = null
    eventSource.close()
    eventSource = null
  }
}

const connectLogStream = () => {
  if (unmounted) {
    return
  }
  closeStreamCleanly()

  const savedCredentials = localStorage.getItem('auth_credentials')
  const streamUrl = savedCredentials
    ? `/api/v1/logs/stream?auth=${encodeURIComponent(savedCredentials)}`
    : '/api/v1/logs/stream'

  try {
    const es = new EventSource(streamUrl)
    eventSource = es

    es.onopen = () => {
      if (!unmounted) {
        connectionState.value = 'connected'
      }
    }

    es.onmessage = (event: MessageEvent) => {
      if (unmounted || !event.data) {
        return
      }
      connectionState.value = 'connected'
      try {
        const parsed = JSON.parse(event.data)
        if (Array.isArray(parsed)) {
          if (parsed.length === 0) {
            return
          }
          const entries = parsed
            .filter((item) => item && typeof item === 'object')
            .map((item) => normalizeLogEntry(item))
          appendEntries(entries)
        } else if (parsed && typeof parsed === 'object') {
          appendEntries([normalizeLogEntry(parsed)])
        }
      } catch (err) {
        console.error('解析实时日志流数据失败:', err)
      }
    }

    es.onerror = () => {
      if (unmounted) {
        return
      }
      connectionState.value = 'reconnecting'
      // 当浏览器关闭了 EventSource (CLOSED) 时手动调度重连；若处于 CONNECTING 则交由浏览器内置重连
      if (es.readyState === EventSource.CLOSED) {
        closeStreamCleanly()
        reconnectTimer = setTimeout(() => {
          reconnectTimer = null
          connectLogStream()
        }, RECONNECT_DELAY_MS)
      }
    }
  } catch (err) {
    console.error('初始化日志 SSE 连接失败:', err)
    connectionState.value = 'reconnecting'
    reconnectTimer = setTimeout(() => {
      reconnectTimer = null
      connectLogStream()
    }, RECONNECT_DELAY_MS)
  }
}

const handleAutoScrollChange = (val: boolean) => {
  autoScroll.value = val
  if (val) {
    jumpToLatest()
  }
}

const resetLogFilters = () => {
  selectedLevel.value = 'ALL'
  searchKeyword.value = ''
}

onMounted(() => {
  unmounted = false
  connectLogStream()
})

onUnmounted(() => {
  unmounted = true
  closeStreamCleanly()
  if (scrollRafId !== null) {
    cancelAnimationFrame(scrollRafId)
    scrollRafId = null
  }
})
</script>

<template>
  <div class="logs-page">
    <!-- 顶部控制台状态头与快捷操作 -->
    <header class="console-header">
      <div class="console-title-area">
        <div class="console-icon-badge" aria-hidden="true">
          <UiIcon name="logs" :size="22" />
        </div>
        <div class="console-heading-wrap">
          <div class="title-with-status">
            <h1 class="page-title">实时运行日志</h1>
            <UiBadge :variant="statusBadgeMeta.variant" dot size="sm">
              {{ statusBadgeMeta.label }}
            </UiBadge>
            <UiBadge v-if="isPaused && pausedBuffer.length > 0" variant="warning" size="sm">
              缓存 +{{ pausedBuffer.length }}
            </UiBadge>
          </div>
          <p class="page-subtitle">
            基于 SSE 流式订阅服务端结构化日志（保留最近 {{ MAX_LOGS }} 条零延迟环形缓冲）
          </p>
        </div>
      </div>

      <div class="console-actions">
        <UiButton
          :variant="isPaused ? 'primary' : 'secondary'"
          size="sm"
          :icon="isPaused ? 'play' : 'pause'"
          @click="togglePause"
        >
          {{
            isPaused
              ? pausedBuffer.length > 0
                ? `继续接收 (+${pausedBuffer.length})`
                : '继续接收'
              : '暂停流'
          }}
        </UiButton>
        <UiButton
          variant="secondary"
          size="sm"
          icon="copy"
          @click="handleCopyLogs"
        >
          复制
        </UiButton>
        <UiButton
          variant="secondary"
          size="sm"
          icon="download"
          @click="handleDownloadLogs"
        >
          下载 .log
        </UiButton>
        <UiButton
          variant="ghost"
          size="sm"
          icon="trash"
          aria-label="清空日志列表"
          @click="clearLogs"
        >
          清空
        </UiButton>
      </div>
    </header>

    <!-- 级别过滤胶囊、关键词检索与自动滚动锁定 -->
    <section class="console-toolbar">
      <div class="level-pills" role="tablist" aria-label="日志级别过滤">
        <button
          v-for="tab in levelTabs"
          :key="tab.key"
          type="button"
          role="tab"
          class="level-pill"
          :class="[`level-pill--${tab.key.toLowerCase()}`, { 'is-active': selectedLevel === tab.key }]"
          :aria-selected="selectedLevel === tab.key"
          @click="selectedLevel = tab.key"
        >
          <span>{{ tab.label }}</span>
          <span class="level-count">{{ levelCounts[tab.key] }}</span>
        </button>
      </div>

      <div class="toolbar-right">
        <div class="search-input-wrap">
          <UiInput
            v-model="searchKeyword"
            icon="search"
            clearable
            placeholder="过滤日志消息、字段或错误详情..."
            aria-label="搜索日志关键字"
          />
        </div>
        <div class="autoscroll-wrap">
          <UiSwitch
            :model-value="autoScroll"
            label="自动滚动"
            size="sm"
            @update:model-value="handleAutoScrollChange"
          />
        </div>
      </div>
    </section>

    <!-- 日志主视口卡片 -->
    <UiCard padding="none" class="console-card">
      <div
        ref="viewportRef"
        class="log-viewport"
        role="log"
        aria-live="polite"
        @scroll.passive="handleViewportScroll"
      >
        <template v-if="filteredLogs.length > 0">
          <div
            v-for="entry in filteredLogs"
            :key="entry.id"
            class="log-row"
            :class="[
              `log-row--${entry.level.toLowerCase()}`,
              { 'is-expandable': Boolean(entry.extraText), 'is-expanded': expandedIds.has(entry.id) },
            ]"
            @click="toggleExpandRow(entry)"
          >
            <div class="log-meta-col">
              <span class="log-time-desktop">{{ entry.formattedTime }}</span>
              <span class="log-time-mobile">{{ entry.shortTime }}</span>
              <span class="log-level-tag" :data-level="entry.level">
                {{ entry.level }}
              </span>
            </div>

            <div class="log-body-col">
              <div class="log-msg-line">
                <span class="log-msg">{{ entry.msg || '—' }}</span>
                <span v-if="entry.extraText && !expandedIds.has(entry.id)" class="log-extra-inline">
                  {{ entry.extraText }}
                </span>
                <span v-if="entry.extraText" class="expand-indicator" aria-hidden="true">
                  <UiIcon
                    :name="expandedIds.has(entry.id) ? 'chevron-down' : 'chevron-right'"
                    :size="14"
                  />
                </span>
              </div>

              <pre
                v-if="entry.extraText && expandedIds.has(entry.id)"
                class="log-extra-expanded"
                @click.stop
              >{{ entry.prettyExtra }}</pre>
            </div>
          </div>
        </template>

        <!-- 筛选无结果 -->
        <div v-else-if="logs.length > 0" class="console-empty">
          <UiEmptyState
            icon="filter"
            title="没有符合筛选条件的日志"
            description="尝试切换日志级别或清空搜索关键词以查看全部日志记录"
          >
            <template #action>
              <UiButton variant="secondary" size="sm" icon="refresh" @click="resetLogFilters">
                显示全部日志
              </UiButton>
            </template>
          </UiEmptyState>
        </div>

        <!-- 等待首条日志 -->
        <div v-else class="console-empty">
          <UiEmptyState
            icon="terminal"
            :title="connectionState === 'connected' ? '实时日志流已就绪' : '正在连接日志流...'"
            description="触发任意通知推送、健康检查或插件测试后，结构化日志将在此处实时滚动呈现"
          />
        </div>
      </div>

      <!-- 底部回到底部悬浮提示 -->
      <button
        v-if="userScrolledUp && filteredLogs.length > 0"
        type="button"
        class="jump-bottom-pill"
        @click="jumpToLatest"
      >
        <UiIcon name="chevron-down" :size="14" />
        <span>回到底部最新日志</span>
      </button>
    </UiCard>
  </div>
</template>

<style scoped>
.logs-page {
  display: flex;
  flex-direction: column;
  gap: 16px;
  width: 100%;
  min-width: 0;
}

.console-header {
  display: flex;
  flex-wrap: wrap;
  align-items: flex-start;
  justify-content: space-between;
  gap: 14px;
}

.console-title-area {
  display: flex;
  align-items: flex-start;
  gap: 12px;
  min-width: 0;
  flex: 1 1 280px;
}

.console-icon-badge {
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

.console-heading-wrap {
  min-width: 0;
}

.title-with-status {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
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

.console-actions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}

.console-toolbar {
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

.level-pills {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}

.level-pill {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  min-height: 40px;
  padding: 0 12px;
  border-radius: 999px;
  border: 1px solid var(--border-subtle);
  background: var(--bg-subtle);
  color: var(--text-secondary);
  font-size: 0.75rem;
  font-weight: 600;
  cursor: pointer;
  transition: background-color 0.15s ease, color 0.15s ease, border-color 0.15s ease;
}

.level-pill:hover {
  background: var(--bg-hover);
  color: var(--text-primary);
}

.level-pill.is-active {
  border-color: var(--accent-primary);
  background: var(--accent-primary-soft);
  color: var(--accent-primary);
}

.level-pill--error.is-active {
  border-color: var(--color-danger);
  background: var(--color-danger-soft);
  color: var(--color-danger);
}

.level-pill--warn.is-active {
  border-color: var(--color-warning);
  background: var(--color-warning-soft);
  color: var(--color-warning);
}

.level-pill--info.is-active {
  border-color: var(--color-info);
  background: var(--color-info-soft);
  color: var(--color-info);
}

.level-count {
  font-family: var(--font-mono);
  font-size: 0.6875rem;
  opacity: 0.88;
}

.toolbar-right {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 12px;
  flex: 1 1 280px;
  justify-content: flex-end;
  min-width: 0;
}

.search-input-wrap {
  flex: 1 1 220px;
  max-width: 380px;
  min-width: 0;
}

.autoscroll-wrap {
  flex-shrink: 0;
}

.console-card {
  position: relative;
  overflow: hidden;
  min-width: 0;
}

.log-viewport {
  height: clamp(380px, calc(100vh - 300px), 760px);
  overflow-y: auto;
  overflow-x: hidden;
  font-family: var(--font-mono);
  font-size: 0.8125rem;
  line-height: 1.55;
  width: 100%;
  min-width: 0;
}

.log-row {
  display: grid;
  grid-template-columns: 248px minmax(0, 1fr);
  gap: 12px;
  align-items: start;
  padding: 8px 14px;
  border-bottom: 1px solid var(--border-subtle);
  min-width: 0;
}

.log-row.is-expandable {
  cursor: pointer;
}

.log-row:hover {
  background: var(--bg-hover);
}

.log-row--error {
  background: rgba(239, 68, 68, 0.05);
}

.log-row--warn {
  background: rgba(245, 158, 11, 0.04);
}

.log-meta-col {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  min-width: 0;
}

.log-time-desktop {
  color: var(--text-muted);
  font-variant-numeric: tabular-nums;
  white-space: nowrap;
  font-size: 0.75rem;
}

.log-time-mobile {
  display: none;
  color: var(--text-muted);
  font-variant-numeric: tabular-nums;
  font-size: 0.75rem;
}

.log-level-tag {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-width: 54px;
  padding: 1px 6px;
  border-radius: 6px;
  font-size: 0.6875rem;
  font-weight: 700;
  letter-spacing: 0.03em;
  background: var(--bg-subtle);
  color: var(--text-secondary);
  border: 1px solid var(--border-subtle);
}

.log-level-tag[data-level='INFO'] {
  background: var(--color-info-soft);
  color: var(--color-info);
  border-color: transparent;
}

.log-level-tag[data-level='WARN'] {
  background: var(--color-warning-soft);
  color: var(--color-warning);
  border-color: transparent;
}

.log-level-tag[data-level='ERROR'] {
  background: var(--color-danger-soft);
  color: var(--color-danger);
  border-color: transparent;
}

.log-level-tag[data-level='DEBUG'] {
  background: var(--bg-subtle);
  color: var(--text-secondary);
}

.log-body-col {
  min-width: 0;
}

.log-msg-line {
  display: flex;
  flex-wrap: wrap;
  align-items: baseline;
  gap: 8px;
  min-width: 0;
}

.log-msg {
  color: var(--text-primary);
  overflow-wrap: anywhere;
  word-break: break-word;
}

.log-extra-inline {
  color: var(--text-muted);
  font-size: 0.75rem;
  overflow-wrap: anywhere;
  word-break: break-word;
}

.expand-indicator {
  display: inline-flex;
  align-items: center;
  color: var(--text-muted);
  margin-left: auto;
  flex-shrink: 0;
}

.log-extra-expanded {
  margin: 8px 0 2px;
  padding: 10px 12px;
  border-radius: var(--radius-sm, 8px);
  background: var(--bg-subtle);
  border: 1px solid var(--border-subtle);
  color: var(--text-secondary);
  font-family: var(--font-mono);
  font-size: 0.75rem;
  line-height: 1.5;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
  word-break: break-word;
}

.console-empty {
  display: flex;
  align-items: center;
  justify-content: center;
  min-height: 320px;
  padding: 24px 16px;
  font-family: var(--font-sans);
}

.jump-bottom-pill {
  position: absolute;
  right: 16px;
  bottom: 14px;
  display: inline-flex;
  align-items: center;
  gap: 6px;
  min-height: 38px;
  padding: 0 14px;
  border-radius: 999px;
  border: 1px solid var(--accent-primary);
  background: var(--bg-elevated);
  color: var(--accent-primary);
  font-size: 0.75rem;
  font-weight: 600;
  box-shadow: 0 6px 20px rgba(0, 0, 0, 0.16);
  cursor: pointer;
}

@media (max-width: 639px) {
  .console-actions {
    width: 100%;
  }

  .console-actions :deep(button) {
    flex: 1 1 calc(50% - 6px);
    min-height: 44px;
  }

  .level-pill {
    min-height: 44px;
  }

  .search-input-wrap {
    max-width: none;
    flex: 1 1 100%;
  }

  .toolbar-right {
    justify-content: space-between;
  }

  .log-viewport {
    height: calc(100vh - 340px);
    min-height: 320px;
  }

  .log-row {
    grid-template-columns: minmax(0, 1fr);
    gap: 6px;
    padding: 10px 12px;
  }

  .log-meta-col {
    justify-content: flex-start;
  }

  .log-time-desktop {
    display: none;
  }

  .log-time-mobile {
    display: inline;
    order: 2;
  }

  .log-level-tag {
    order: 1;
  }

  .jump-bottom-pill {
    min-height: 44px;
  }
}

@media (prefers-reduced-motion: reduce) {
  .level-pill {
    transition: none;
  }
}
</style>
