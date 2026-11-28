<template>
  <UiModal
    v-model="dialogVisible"
    :title="app ? `测试通知工作台 · ${app.name}` : '测试通知工作台'"
    :subtitle="
      app
        ? `向 /api/v1/notify/${app.appId} 发送真实连通性测试请求`
        : '构造表单或自定义 JSON 载荷验证消息渲染与渠道触达'
    "
    size="lg"
    @close="handleClose"
  >
    <div class="test-bench">
      <!-- 目标应用摘要条 -->
      <div v-if="app" class="target-app-strip">
        <div class="strip-item">
          <UiIcon name="link" :size="15" class="strip-icon" />
          <code class="strip-code">/api/v1/notify/{{ app.appId }}</code>
        </div>
        <div class="strip-badges">
          <UiBadge :variant="app.auth?.enabled ? 'warning' : 'neutral'" size="sm">
            <UiIcon :name="app.auth?.enabled ? 'lock' : 'unlock'" :size="12" />
            <span>{{ app.auth?.enabled ? '自动附带 Bearer Token' : '免鉴权' }}</span>
          </UiBadge>
          <UiBadge v-if="boundPlugin" variant="info" size="sm">
            插件: {{ boundPlugin.name }}
          </UiBadge>
          <UiBadge v-else-if="app.templateId" variant="primary" size="sm">
            模板: {{ app.templateId }}
          </UiBadge>
        </div>
      </div>

      <!-- 模式切换：标准表单 vs 自定义 JSON 载荷 -->
      <div class="mode-switch-bar" role="tablist" aria-label="测试载荷模式">
        <button
          type="button"
          role="tab"
          class="mode-tab-btn"
          :class="{ 'is-active': payloadMode === 'form' }"
          :aria-selected="payloadMode === 'form'"
          @click="switchMode('form')"
        >
          <UiIcon name="sliders" :size="15" />
          <span>标准表单模式</span>
        </button>
        <button
          type="button"
          role="tab"
          class="mode-tab-btn"
          :class="{ 'is-active': payloadMode === 'json' }"
          :aria-selected="payloadMode === 'json'"
          @click="switchMode('json')"
        >
          <UiIcon name="code" :size="15" />
          <span>自定义 JSON 载荷</span>
        </button>
      </div>

      <!-- 模式 1：标准表单 + 动态扩展变量 -->
      <div v-if="payloadMode === 'form'" class="form-mode-panel">
        <div class="two-col-row">
          <UiInput
            v-model="form.title"
            label="通知标题 (title)"
            placeholder="请输入测试通知标题"
          />
          <UiSelect
            v-model="form.level"
            :items="levelOptions"
            label="通知级别 (level)"
          />
        </div>

        <UiTextarea
          v-model="form.content"
          label="通知正文 (content)"
          placeholder="请输入测试通知正文内容..."
          :rows="3"
        />

        <div class="two-col-row">
          <UiInput
            v-model="form.url"
            label="跳转链接 (url)"
            placeholder="https://example.com/detail"
            icon="link"
            clearable
          />
          <UiInput
            v-model="form.image"
            label="封面图片 (image)"
            placeholder="https://example.com/cover.png"
            icon="image"
            clearable
          />
        </div>

        <UiInput
          v-model="form.targets"
          label="指定接收目标 (targets)"
          placeholder="可选，多个目标用英文逗号分隔，留空使用渠道默认配置"
          clearable
        />

        <!-- 额外模板变量 -->
        <div class="extra-fields-box">
          <div class="extra-fields-header">
            <span class="extra-title">扩展模板变量（可选）</span>
            <UiButton
              type="button"
              variant="secondary"
              size="sm"
              icon="plus"
              @click="addCustomField"
            >
              添加变量
            </UiButton>
          </div>

          <p v-if="customFields.length === 0" class="extra-empty-text">
            如需测试模板中的自定义占位符（例如 <code>&#123;&#123;.env&#125;&#125;</code> 或 <code>&#123;&#123;.host&#125;&#125;</code>），可点击上方添加。
          </p>

          <div v-else class="extra-fields-list">
            <div
              v-for="(item, idx) in customFields"
              :key="idx"
              class="extra-field-row"
            >
              <UiInput
                v-model="item.name"
                label="变量名"
                placeholder="例如: env"
                monospace
              />
              <UiInput
                v-model="item.value"
                label="变量值"
                placeholder="例如: production"
              />
              <UiButton
                type="button"
                variant="danger"
                size="md"
                icon="trash"
                :aria-label="`删除第 ${idx + 1} 个扩展变量`"
                class="remove-field-btn"
                @click="removeCustomField(idx)"
              />
            </div>
          </div>
        </div>
      </div>

      <!-- 模式 2：自定义 JSON 载荷 -->
      <div v-else class="json-mode-panel">
        <div class="json-presets-bar">
          <span class="preset-label">快速填充：</span>
          <div class="preset-btns">
            <UiButton
              v-if="boundPlugin"
              type="button"
              variant="secondary"
              size="sm"
              icon="sparkles"
              @click="loadPluginPreset"
            >
              插件示例载荷 ({{ boundPlugin.name }})
            </UiButton>
            <UiButton
              type="button"
              variant="ghost"
              size="sm"
              @click="loadStandardJsonPreset"
            >
              标准消息示例
            </UiButton>
            <UiButton
              type="button"
              variant="ghost"
              size="sm"
              icon="code"
              @click="formatJsonText"
            >
              格式化 JSON
            </UiButton>
          </div>
        </div>

        <UiTextarea
          v-model="jsonPayloadText"
          label="JSON 请求体 (application/json)"
          placeholder='{"title": "测试通知", "content": "测试内容", "level": "info"}'
          :rows="10"
          monospace
          :error="jsonError"
          @update:model-value="jsonError = ''"
        />
      </div>

      <!-- 发送结果反馈面板 -->
      <div
        v-if="sendResult"
        class="result-feedback-card"
        :class="sendResult.ok ? 'is-success' : 'is-error'"
        role="status"
        aria-live="polite"
      >
        <div class="result-head">
          <div class="result-title-group">
            <UiIcon :name="sendResult.ok ? 'success' : 'error'" :size="18" />
            <strong>{{ sendResult.ok ? '测试通知发送成功' : '测试通知发送失败' }}</strong>
          </div>
          <span class="result-meta">{{ sendResult.time }} · {{ sendResult.durationMs }}ms</span>
        </div>
        <p class="result-message">{{ sendResult.message }}</p>
      </div>
    </div>

    <template #footer>
      <div class="bench-footer">
        <UiButton
          variant="secondary"
          size="md"
          :disabled="sending"
          @click="handleClose"
        >
          关闭
        </UiButton>
        <UiButton
          variant="primary"
          size="md"
          icon="send"
          :loading="sending"
          :disabled="!app"
          @click="handleSend"
        >
          发送测试通知
        </UiButton>
      </div>
    </template>
  </UiModal>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import {
  UiBadge,
  UiButton,
  UiIcon,
  UiInput,
  UiModal,
  UiSelect,
  UiTextarea,
} from '@/components/ui'
import { useAppsStore } from '@/store/apps'
import { usePluginsStore } from '@/store/plugins'
import { formatErrorMessage } from '@/common/utils'
import type { NotificationApp } from '@/common/types'

interface CustomField {
  name: string
  value: string
}

interface SendResultState {
  ok: boolean
  message: string
  time: string
  durationMs: number
}

interface Props {
  modelValue: boolean
  app?: NotificationApp | null
  loading?: boolean
}

interface Emits {
  (e: 'update:modelValue', value: boolean): void
  (e: 'sent', responseData: any): void
  (e: 'cancel'): void
}

const props = withDefaults(defineProps<Props>(), {
  app: null,
  loading: false,
})

const emit = defineEmits<Emits>()

const appsStore = useAppsStore()
const pluginsStore = usePluginsStore()

const dialogVisible = computed({
  get: () => props.modelValue,
  set: (val: boolean) => emit('update:modelValue', val),
})

const payloadMode = ref<'form' | 'json'>('form')
const sending = ref(false)
const jsonError = ref('')
const sendResult = ref<SendResultState | null>(null)

const levelOptions = [
  { title: 'Info · 普通信息', value: 'info' },
  { title: 'Success · 成功通知', value: 'success' },
  { title: 'Warning · 告警提示', value: 'warning' },
  { title: 'Error · 严重错误', value: 'error' },
]

const createDefaultForm = () => ({
  title: '测试通知',
  content: '这是一条来自 Notify 控制台的连通性测试消息。',
  level: 'info',
  url: '',
  image: '',
  targets: '',
})

const form = ref(createDefaultForm())
const customFields = ref<CustomField[]>([])
const jsonPayloadText = ref('')

const boundPlugin = computed(() => {
  if (!props.app?.pluginId) {
    return null
  }
  return pluginsStore.getById(props.app.pluginId) || null
})

const buildFormObject = (): Record<string, any> => {
  const payload: Record<string, any> = {
    title: form.value.title,
    content: form.value.content,
    level: form.value.level,
  }
  if (form.value.url.trim()) {
    payload.url = form.value.url.trim()
  }
  if (form.value.image.trim()) {
    payload.image = form.value.image.trim()
  }
  if (form.value.targets.trim()) {
    payload.targets = form.value.targets.trim()
  }
  for (const field of customFields.value) {
    const key = field.name.trim()
    if (key) {
      payload[key] = field.value
    }
  }
  return payload
}

const loadPluginPreset = () => {
  const sample = boundPlugin.value?.test_data || {
    title: '插件测试通知',
    content: '这是一条用于验证插件处理链路的测试消息',
    level: 'info',
  }
  jsonPayloadText.value = JSON.stringify(sample, null, 2)
  jsonError.value = ''
}

const loadStandardJsonPreset = () => {
  jsonPayloadText.value = JSON.stringify(buildFormObject(), null, 2)
  jsonError.value = ''
}

const formatJsonText = () => {
  try {
    const parsed = JSON.parse(jsonPayloadText.value)
    jsonPayloadText.value = JSON.stringify(parsed, null, 2)
    jsonError.value = ''
  } catch {
    jsonError.value = 'JSON 语法有误，无法自动格式化，请检查括号与引号'
  }
}

const switchMode = (nextMode: 'form' | 'json') => {
  if (nextMode === payloadMode.value) {
    return
  }
  if (nextMode === 'json' && !jsonPayloadText.value.trim()) {
    if (boundPlugin.value) {
      loadPluginPreset()
    } else {
      loadStandardJsonPreset()
    }
  }
  payloadMode.value = nextMode
}

const addCustomField = () => {
  customFields.value.push({ name: '', value: '' })
}

const removeCustomField = (index: number) => {
  customFields.value.splice(index, 1)
}

watch(
  [() => props.modelValue, () => props.app],
  async ([visible, currentApp]) => {
    if (!visible) {
      return
    }
    form.value = createDefaultForm()
    customFields.value = []
    jsonError.value = ''
    sendResult.value = null

    if (currentApp?.pluginId && pluginsStore.list.length === 0) {
      try {
        await pluginsStore.fetchList()
      } catch {
        // 忽略列表加载异常
      }
    }

    if (currentApp?.pluginId) {
      payloadMode.value = 'json'
      loadPluginPreset()
    } else {
      payloadMode.value = 'form'
      jsonPayloadText.value = JSON.stringify(createDefaultForm(), null, 2)
    }
  },
  { immediate: true }
)

const handleSend = async () => {
  if (!props.app || sending.value) {
    return
  }

  let payload: Record<string, any>
  if (payloadMode.value === 'json') {
    const trimmed = jsonPayloadText.value.trim()
    if (!trimmed) {
      payload = {}
    } else {
      try {
        const parsed = JSON.parse(trimmed)
        if (!parsed || typeof parsed !== 'object' || Array.isArray(parsed)) {
          jsonError.value = '请求体必须是合法的 JSON 对象 {...}'
          return
        }
        payload = parsed
        jsonError.value = ''
      } catch {
        jsonError.value = 'JSON 格式不正确，请修正语法错误后再发送'
        return
      }
    }
  } else {
    payload = buildFormObject()
  }

  sending.value = true
  sendResult.value = null
  const startAt = performance.now()

  try {
    const resData = await appsStore.sendTestNotification(props.app.appId, payload)
    const durationMs = Math.max(1, Math.round(performance.now() - startAt))
    sendResult.value = {
      ok: true,
      time: new Date().toLocaleTimeString('zh-CN', { hour12: false }),
      durationMs,
      message: `已成功提交至应用「${resData?.appName || props.app.name}」（HTTP ${resData?.method || 'POST'}）。`,
    }
    emit('sent', resData)
  } catch (error: any) {
    const durationMs = Math.max(1, Math.round(performance.now() - startAt))
    sendResult.value = {
      ok: false,
      time: new Date().toLocaleTimeString('zh-CN', { hour12: false }),
      durationMs,
      message: formatErrorMessage(error),
    }
  } finally {
    sending.value = false
  }
}

const handleClose = () => {
  dialogVisible.value = false
  emit('cancel')
}
</script>

<style scoped>
.test-bench {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.target-app-strip {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  flex-wrap: wrap;
  padding: 10px 14px;
  border-radius: var(--radius-md);
  background: var(--bg-subtle);
  border: 1px solid var(--border-subtle);
}

.strip-item {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
}

.strip-icon {
  color: var(--accent-primary);
  flex-shrink: 0;
}

.strip-code {
  font-family: var(--font-mono);
  font-size: 0.8125rem;
  color: var(--text-primary);
  word-break: break-all;
}

.strip-badges {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
}

.mode-switch-bar {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 8px;
  padding: 4px;
  border-radius: var(--radius-md);
  background: var(--bg-subtle);
  border: 1px solid var(--border-subtle);
}

.mode-tab-btn {
  min-height: 40px;
  padding: 6px 12px;
  border-radius: var(--radius-sm);
  border: 1px solid transparent;
  background: transparent;
  color: var(--text-secondary);
  font-size: 0.8125rem;
  font-weight: 600;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 7px;
  cursor: pointer;
  transition: all 0.16s ease;
}

.mode-tab-btn:hover {
  color: var(--text-primary);
}

.mode-tab-btn.is-active {
  background: var(--bg-surface);
  border-color: var(--border-default);
  color: var(--accent-primary);
  box-shadow: var(--glass-specular, none);
}

.mode-tab-btn:focus-visible {
  outline: 2px solid var(--border-focus);
  outline-offset: 2px;
}

.form-mode-panel,
.json-mode-panel {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.two-col-row {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;
}

.extra-fields-box {
  padding: 12px;
  border-radius: var(--radius-md);
  background: var(--bg-subtle);
  border: 1px solid var(--border-subtle);
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.extra-fields-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  flex-wrap: wrap;
}

.extra-title {
  font-size: 0.8125rem;
  font-weight: 600;
  color: var(--text-primary);
}

.extra-empty-text {
  margin: 0;
  font-size: 0.75rem;
  line-height: 1.5;
  color: var(--text-muted);
}

.extra-empty-text code {
  font-family: var(--font-mono);
  color: var(--accent-primary);
}

.extra-fields-list {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.extra-field-row {
  display: grid;
  grid-template-columns: minmax(0, 1fr) minmax(0, 1.4fr) auto;
  gap: 10px;
  align-items: end;
}

.json-presets-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  flex-wrap: wrap;
}

.preset-label {
  font-size: 0.75rem;
  font-weight: 600;
  color: var(--text-muted);
}

.preset-btns {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
}

.result-feedback-card {
  padding: 12px 14px;
  border-radius: var(--radius-md);
  border: 1px solid var(--border-default);
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.result-feedback-card.is-success {
  background: var(--color-success-soft);
  border-color: var(--color-success);
}

.result-feedback-card.is-success .result-title-group {
  color: var(--color-success);
}

.result-feedback-card.is-error {
  background: var(--color-danger-soft);
  border-color: var(--color-danger);
}

.result-feedback-card.is-error .result-title-group {
  color: var(--color-danger);
}

.result-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  flex-wrap: wrap;
}

.result-title-group {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  font-size: 0.875rem;
}

.result-meta {
  font-family: var(--font-mono);
  font-size: 0.75rem;
  color: var(--text-secondary);
}

.result-message {
  margin: 0;
  font-size: 0.8125rem;
  line-height: 1.55;
  color: var(--text-primary);
  white-space: pre-wrap;
  word-break: break-word;
}

.bench-footer {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 10px;
  width: 100%;
  flex-wrap: wrap;
}

@media (max-width: 767px) {
  :deep(.ui-btn),
  .mode-tab-btn {
    min-height: 44px;
  }
}

@media (max-width: 600px) {
  .two-col-row {
    grid-template-columns: 1fr;
  }

  .extra-field-row {
    grid-template-columns: 1fr;
  }

  .bench-footer > * {
    flex: 1 1 auto;
  }
}
</style>
