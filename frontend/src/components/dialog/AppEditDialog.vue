<template>
  <UiModal
    v-model="dialogVisible"
    :title="isEditing ? '编辑通知应用' : '创建通知应用'"
    :subtitle="
      isEditing
        ? `正在更新应用 ${form.appId} 的路由与鉴权配置`
        : '定义应用标识、鉴权令牌、模板/插件编排与目标通知渠道'
    "
    size="lg"
    @close="handleCancel"
  >
    <form class="app-edit-form" novalidate @submit.prevent="handleSave">
      <!-- 1. 基础信息 -->
      <section class="form-section">
        <div class="section-head">
          <div class="section-title-wrap">
            <UiIcon name="apps" :size="16" class="section-icon" />
            <h3 class="section-title">基础信息</h3>
          </div>
          <UiSwitch
            v-model="form.enabled"
            label="启用应用"
            size="sm"
          />
        </div>

        <div class="grid-two-col">
          <UiInput
            v-model="form.appId"
            label="应用 ID (appId)"
            placeholder="例如: ops-alert 或 emby-webhook"
            hint="唯一路径标识，仅允许字母、数字、下划线(_)与连字符(-)"
            monospace
            required
            :disabled="isEditing"
            :error="errors.appId"
            @update:model-value="errors.appId = ''"
          />

          <UiInput
            v-model="form.name"
            label="应用显示名称"
            placeholder="例如: 核心监控告警"
            required
            :error="errors.name"
            @update:model-value="errors.name = ''"
          />
        </div>

        <UiTextarea
          v-model="form.description"
          label="应用描述"
          placeholder="可选，说明该通知应用的调用方与使用场景"
          :rows="2"
        />

        <UiInput
          v-model="form.defaultImage"
          label="默认配图 URL"
          placeholder="https://example.com/default-cover.png"
          hint="可选，当请求参数与模板均未提供图片时使用的默认封面图"
          icon="image"
          clearable
          :error="errors.defaultImage"
          @update:model-value="errors.defaultImage = ''"
        />
      </section>

      <!-- 2. 路由编排 -->
      <section class="form-section">
        <div class="section-head">
          <div class="section-title-wrap">
            <UiIcon name="layers" :size="16" class="section-icon" />
            <h3 class="section-title">路由编排</h3>
          </div>
        </div>

        <UiSelect
          v-model="form.notifiers"
          :items="notifierSelectItems"
          label="目标通知渠道"
          placeholder="选择一个或多个通知渠道实例"
          hint="消息将并发投递至所有选中的已启用渠道"
          multiple
          required
          :error="errors.notifiers"
          @update:model-value="errors.notifiers = ''"
        />

        <div class="grid-two-col">
          <UiSelect
            v-model="form.pluginId"
            :items="pluginSelectItems"
            label="事件处理插件（可选）"
            placeholder="不使用插件（使用标准消息模板）"
            hint="选择插件（如 Emby）后，请求体由插件解析，消息模板不生效"
            clearable
            @update:model-value="handlePluginChange"
          />

          <UiSelect
            v-model="form.templateId"
            :items="templateSelectItems"
            label="消息渲染模板"
            placeholder="选择消息模板"
            :hint="form.pluginId ? '当前已启用插件转换，无需选择模板' : '使用 Go Template 语法渲染标题与正文'"
            :disabled="Boolean(form.pluginId)"
            :required="!form.pluginId"
            :error="errors.templateId"
            @update:model-value="errors.templateId = ''"
          />
        </div>
      </section>

      <!-- 3. 安全认证 -->
      <section class="form-section">
        <div class="section-head">
          <div class="section-title-wrap">
            <UiIcon name="shield" :size="16" class="section-icon" />
            <h3 class="section-title">安全认证</h3>
          </div>
          <UiSwitch
            v-model="form.auth.enabled"
            label="开启 Token 鉴权"
            size="sm"
            @update:model-value="handleAuthToggle"
          />
        </div>

        <p class="section-helper">
          开启后，调用 <code>/api/v1/notify/{{ form.appId || ':appId' }}</code> 必须携带
          <code>Authorization: Bearer &lt;token&gt;</code> 请求头或 <code>?token=&lt;token&gt;</code> 查询参数。
        </p>

        <div v-if="form.auth.enabled" class="token-config-box">
          <div class="token-input-row">
            <div class="token-input-col">
              <UiInput
                v-model="form.auth.token"
                label="访问令牌 (Bearer Token)"
                placeholder="请输入访问令牌或点击右侧一键生成"
                icon="key"
                monospace
                required
                :error="errors.authToken"
                @update:model-value="errors.authToken = ''"
              />
            </div>

            <div class="token-btn-group">
              <UiButton
                type="button"
                variant="secondary"
                size="md"
                icon="sparkles"
                @click="generateSecureToken"
              >
                随机生成令牌
              </UiButton>
              <UiButton
                v-if="form.auth.token"
                type="button"
                variant="ghost"
                size="md"
                :icon="tokenCopied ? 'check' : 'copy'"
                aria-label="复制当前访问令牌"
                title="复制令牌"
                @click="copyToken"
              >
                {{ tokenCopied ? '已复制' : '复制' }}
              </UiButton>
            </div>
          </div>
        </div>
      </section>

      <!-- 4. 高级字段映射（可折叠 + 一键清空） -->
      <section class="form-section">
        <div class="section-head">
          <button
            type="button"
            class="collapse-trigger"
            :aria-expanded="showFieldMapping"
            @click="showFieldMapping = !showFieldMapping"
          >
            <UiIcon
              :name="showFieldMapping ? 'chevron-down' : 'chevron-right'"
              :size="16"
            />
            <UiIcon name="sliders" :size="16" class="section-icon" />
            <span class="section-title">高级字段映射 (fieldMapping)</span>
            <UiBadge v-if="activeMappingCount > 0" variant="info" size="sm">
              已配置 {{ activeMappingCount }} 项
            </UiBadge>
          </button>

          <UiButton
            v-if="activeMappingCount > 0"
            type="button"
            variant="ghost"
            size="sm"
            icon="close"
            @click="clearFieldMapping"
          >
            清空映射
          </UiButton>
        </div>

        <div v-if="showFieldMapping" class="mapping-panel">
          <p class="section-helper">
            可选：将第三方 Webhook 载荷中的自定义字段名映射至标准通知字段（留空则保持默认同名字段）。
          </p>
          <div class="grid-two-col">
            <UiInput
              v-model="fieldMappingState.title"
              label="标题字段 (title)"
              placeholder="例如: subject 或 alert_name"
              monospace
              clearable
            />
            <UiInput
              v-model="fieldMappingState.content"
              label="正文字段 (content)"
              placeholder="例如: message 或 description"
              monospace
              clearable
            />
            <UiInput
              v-model="fieldMappingState.level"
              label="级别字段 (level)"
              placeholder="例如: severity 或 priority"
              monospace
              clearable
            />
            <UiInput
              v-model="fieldMappingState.url"
              label="链接字段 (url)"
              placeholder="例如: link 或 html_url"
              monospace
              clearable
            />
            <UiInput
              v-model="fieldMappingState.image"
              label="图片字段 (image)"
              placeholder="例如: cover 或 avatar_url"
              monospace
              clearable
            />
          </div>
        </div>
      </section>
    </form>

    <template #footer>
      <div class="modal-footer-actions">
        <UiButton
          variant="secondary"
          size="md"
          :disabled="loading"
          @click="handleCancel"
        >
          取消
        </UiButton>
        <UiButton
          variant="primary"
          size="md"
          icon="check"
          :loading="loading"
          @click="handleSave"
        >
          {{ isEditing ? '保存修改' : '创建应用' }}
        </UiButton>
      </div>
    </template>
  </UiModal>
</template>

<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import {
  UiBadge,
  UiButton,
  UiIcon,
  UiInput,
  UiModal,
  UiSelect,
  UiSwitch,
  UiTextarea,
} from '@/components/ui'
import { useAppsStore } from '@/store/apps'
import { useNotifiersStore } from '@/store/notifiers'
import { useTemplatesStore } from '@/store/templates'
import { usePluginsStore } from '@/store/plugins'
import { useToastNotify } from '@/store/ui'
import { copyToClipboard, getNotifierTypeName, isValidUrl } from '@/common/utils'
import type { FieldMapping, NotificationApp } from '@/common/types'

interface Props {
  modelValue: boolean
  editingApp?: NotificationApp | null
  loading?: boolean
}

interface Emits {
  (e: 'update:modelValue', value: boolean): void
  (e: 'save', appData: NotificationApp): void
  (e: 'cancel'): void
}

const props = withDefaults(defineProps<Props>(), {
  editingApp: null,
  loading: false,
})

const emit = defineEmits<Emits>()

const appsStore = useAppsStore()
const notifiersStore = useNotifiersStore()
const templatesStore = useTemplatesStore()
const pluginsStore = usePluginsStore()
const toast = useToastNotify()

const dialogVisible = computed({
  get: () => props.modelValue,
  set: (val: boolean) => emit('update:modelValue', val),
})

const isEditing = computed(() => Boolean(props.editingApp))

const createDefaultForm = (): NotificationApp => ({
  appId: '',
  name: '',
  description: '',
  enabled: true,
  notifiers: [],
  templateId: '',
  pluginId: '',
  defaultImage: '',
  auth: {
    enabled: false,
    token: '',
  },
})

const form = ref<NotificationApp>(createDefaultForm())

const fieldMappingState = reactive<Required<FieldMapping>>({
  title: '',
  content: '',
  image: '',
  url: '',
  level: '',
})

const showFieldMapping = ref(false)
const tokenCopied = ref(false)

const errors = reactive({
  appId: '',
  name: '',
  notifiers: '',
  templateId: '',
  authToken: '',
  defaultImage: '',
})

const resetErrors = () => {
  errors.appId = ''
  errors.name = ''
  errors.notifiers = ''
  errors.templateId = ''
  errors.authToken = ''
  errors.defaultImage = ''
}

const resetFieldMapping = (mapping?: FieldMapping) => {
  fieldMappingState.title = mapping?.title || ''
  fieldMappingState.content = mapping?.content || ''
  fieldMappingState.image = mapping?.image || ''
  fieldMappingState.url = mapping?.url || ''
  fieldMappingState.level = mapping?.level || ''
}

const clearFieldMapping = () => {
  resetFieldMapping(undefined)
}

const activeMappingCount = computed(() => {
  return Object.values(fieldMappingState).filter((v) => Boolean(v && v.trim())).length
})

const applyAppToForm = (app: NotificationApp, fallbackMapping?: FieldMapping) => {
  const mergedMapping = app.fieldMapping || fallbackMapping
  form.value = {
    appId: app.appId || '',
    name: app.name || '',
    description: app.description || '',
    enabled: app.enabled ?? true,
    notifiers: Array.isArray(app.notifiers) ? [...app.notifiers] : [],
    templateId: app.templateId || '',
    pluginId: app.pluginId || '',
    defaultImage: app.defaultImage || '',
    auth: app.auth
      ? { enabled: Boolean(app.auth.enabled), token: app.auth.token || '' }
      : { enabled: false, token: '' },
  }
  resetFieldMapping(mergedMapping)
  showFieldMapping.value = activeMappingCount.value > 0
}

let fetchSeq = 0

watch(
  [() => props.modelValue, () => props.editingApp],
  async ([visible, app]) => {
    if (!visible) {
      return
    }
    const seq = ++fetchSeq
    resetErrors()
    tokenCopied.value = false

    if (app) {
      applyAppToForm(app)
      // 同步拉取服务端最新单应用配置 (GET /api/v1/admin/apps/:id)
      try {
        const remoteApp = await appsStore.getApp(app.appId)
        if (seq === fetchSeq && props.modelValue && remoteApp) {
          applyAppToForm(remoteApp, app.fieldMapping)
        }
      } catch {
        // 保持本地快照即可
      }
    } else {
      form.value = createDefaultForm()
      resetFieldMapping(undefined)
      showFieldMapping.value = false
    }
  },
  { immediate: true }
)

const notifierSelectItems = computed(() => {
  const selectedSet = new Set(form.value.notifiers || [])
  return Object.entries(notifiersStore.notifiers)
    .filter(([key, inst]) => inst.enabled || selectedSet.has(key))
    .map(([key, inst]) => ({
      value: key,
      title: `${key} · ${getNotifierTypeName(inst.type)}${inst.enabled ? '' : '（已停用）'}`,
      subtitle: inst.enabled ? '已启用渠道' : '当前已停用',
    }))
})

const pluginSelectItems = computed(() => {
  return pluginsStore.list
    .filter((p) => p.enabled || p.id === form.value.pluginId)
    .map((p) => ({
      value: p.id,
      title: `${p.name} (${p.id})${p.enabled ? '' : ' - 已停用'}`,
      subtitle: p.description || `v${p.version}`,
    }))
})

const templateSelectItems = computed(() => {
  return templatesStore.getTemplateOptions()
})

const handlePluginChange = (pluginVal: string) => {
  if (pluginVal) {
    errors.templateId = ''
  }
}

const handleAuthToggle = (enabled: boolean) => {
  if (!enabled) {
    errors.authToken = ''
  }
}

const generateSecureToken = () => {
  const alphabet = 'ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789'
  const bytes = new Uint8Array(32)
  if (typeof window !== 'undefined' && window.crypto?.getRandomValues) {
    window.crypto.getRandomValues(bytes)
  } else {
    for (let i = 0; i < bytes.length; i++) {
      bytes[i] = Math.floor(Math.random() * 256)
    }
  }
  let tokenBody = ''
  for (let i = 0; i < bytes.length; i++) {
    tokenBody += alphabet[bytes[i] % alphabet.length]
  }
  form.value.auth.token = `ntf_${tokenBody}`
  errors.authToken = ''
}

const copyToken = async () => {
  if (!form.value.auth.token) {
    return
  }
  const ok = await copyToClipboard(form.value.auth.token)
  if (ok) {
    tokenCopied.value = true
    toast.success('访问令牌已复制到剪贴板')
    setTimeout(() => {
      tokenCopied.value = false
    }, 1800)
  }
}

const validateForm = (): boolean => {
  resetErrors()
  let valid = true

  const trimmedId = form.value.appId.trim()
  if (!trimmedId) {
    errors.appId = '请输入应用 ID'
    valid = false
  } else if (!/^[a-zA-Z0-9_-]+$/.test(trimmedId)) {
    errors.appId = '应用 ID 只能包含字母、数字、下划线(_)与连字符(-)'
    valid = false
  } else if (!isEditing.value && appsStore.apps[trimmedId]) {
    errors.appId = `应用 ID "${trimmedId}" 已存在`
    valid = false
  }

  if (!form.value.name.trim()) {
    errors.name = '请输入应用显示名称'
    valid = false
  }

  if (!Array.isArray(form.value.notifiers) || form.value.notifiers.length === 0) {
    errors.notifiers = '请至少选择一个目标通知渠道'
    valid = false
  }

  if (!form.value.pluginId && !form.value.templateId) {
    errors.templateId = '未使用插件时必须选择一个消息渲染模板'
    valid = false
  }

  if (form.value.auth.enabled && !form.value.auth.token.trim()) {
    errors.authToken = '启用鉴权后访问令牌不能为空'
    valid = false
  }

  const trimmedImg = (form.value.defaultImage || '').trim()
  if (trimmedImg && !isValidUrl(trimmedImg)) {
    errors.defaultImage = '请输入有效的 HTTP/HTTPS 图片 URL'
    valid = false
  }

  return valid
}

const buildFieldMappingPayload = (): FieldMapping | undefined => {
  const cleaned: FieldMapping = {}
  const keys: Array<keyof FieldMapping> = ['title', 'content', 'image', 'url', 'level']
  for (const k of keys) {
    const val = fieldMappingState[k].trim()
    if (val) {
      cleaned[k] = val
    }
  }
  return Object.keys(cleaned).length > 0 ? cleaned : undefined
}

const handleSave = () => {
  if (!validateForm()) {
    return
  }

  const payload: NotificationApp = {
    appId: form.value.appId.trim(),
    name: form.value.name.trim(),
    description: (form.value.description || '').trim(),
    enabled: Boolean(form.value.enabled),
    notifiers: [...(form.value.notifiers || [])],
    templateId: form.value.templateId || '',
    pluginId: form.value.pluginId || '',
    defaultImage: (form.value.defaultImage || '').trim(),
    auth: {
      enabled: Boolean(form.value.auth.enabled),
      token: form.value.auth.token.trim(),
    },
  }

  const mapping = buildFieldMappingPayload()
  if (mapping) {
    payload.fieldMapping = mapping
  }

  emit('save', payload)
}

const handleCancel = () => {
  dialogVisible.value = false
  emit('cancel')
}
</script>

<style scoped>
.app-edit-form {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.form-section {
  padding: 16px;
  border-radius: var(--radius-md);
  background: var(--bg-subtle);
  border: 1px solid var(--border-subtle);
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.section-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
}

.section-title-wrap {
  display: inline-flex;
  align-items: center;
  gap: 8px;
}

.section-icon {
  color: var(--accent-primary);
  flex-shrink: 0;
}

.section-title {
  margin: 0;
  font-size: 0.9375rem;
  font-weight: 700;
  color: var(--text-primary);
}

.section-helper {
  margin: 0;
  font-size: 0.8125rem;
  line-height: 1.5;
  color: var(--text-secondary);
}

.section-helper code {
  font-family: var(--font-mono);
  font-size: 0.75rem;
  padding: 1px 5px;
  border-radius: var(--radius-sm);
  background: var(--bg-surface);
  border: 1px solid var(--border-subtle);
}

.grid-two-col {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 14px;
}

.token-config-box {
  padding: 12px;
  border-radius: var(--radius-md);
  background: var(--bg-surface);
  border: 1px solid var(--border-default);
}

.token-input-row {
  display: flex;
  align-items: flex-end;
  gap: 10px;
  flex-wrap: wrap;
}

.token-input-col {
  flex: 1 1 240px;
  min-width: 0;
}

.token-btn-group {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}

.collapse-trigger {
  min-height: 36px;
  padding: 0;
  border: none;
  background: transparent;
  color: var(--text-primary);
  display: inline-flex;
  align-items: center;
  gap: 8px;
  cursor: pointer;
  text-align: left;
  flex-wrap: wrap;
}

.collapse-trigger:focus-visible {
  outline: 2px solid var(--border-focus);
  outline-offset: 2px;
  border-radius: var(--radius-sm);
}

.mapping-panel {
  display: flex;
  flex-direction: column;
  gap: 12px;
  padding-top: 8px;
  border-top: 1px dashed var(--border-subtle);
}

.modal-footer-actions {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 10px;
  width: 100%;
  flex-wrap: wrap;
}

@media (max-width: 767px) {
  :deep(.ui-btn),
  .collapse-trigger {
    min-height: 44px;
  }
}

@media (max-width: 640px) {
  .form-section {
    padding: 12px;
  }

  .grid-two-col {
    grid-template-columns: 1fr;
  }

  .token-btn-group {
    width: 100%;
  }

  .token-btn-group > * {
    flex: 1 1 auto;
  }

  .modal-footer-actions > * {
    flex: 1 1 auto;
  }
}
</style>
