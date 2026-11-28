<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { useTemplatesStore, type IMessageTemplate } from '@/store/templates'
import {
  UiBadge,
  UiButton,
  UiIcon,
  UiInput,
  UiModal,
  UiSelect,
  UiTextarea,
} from '@/components/ui'

interface Props {
  modelValue?: boolean
  editingTemplate?: IMessageTemplate | null
  existingIds?: string[]
  loading?: boolean
}

const props = withDefaults(defineProps<Props>(), {
  modelValue: false,
  editingTemplate: null,
  existingIds: () => [],
  loading: false,
})

const emit = defineEmits<{
  (e: 'update:modelValue', value: boolean): void
  (e: 'save', data: IMessageTemplate): void
  (e: 'cancel'): void
}>()

const templatesStore = useTemplatesStore()

const isOpen = computed({
  get: () => props.modelValue,
  set: (v: boolean) => emit('update:modelValue', v),
})

const isEditMode = computed(() => Boolean(props.editingTemplate))

type TemplateFieldKey = 'title' | 'content' | 'url' | 'image' | 'targets'

const mobileTab = ref<'edit' | 'preview'>('edit')
const activeField = ref<TemplateFieldKey>('content')
const previewSurface = ref<'auto' | 'light' | 'dark'>('auto')
const sampleMode = ref<'form' | 'json'>('form')
const imageLoaded = ref(false)
const imageLoadFailed = ref(false)

const form = reactive<IMessageTemplate>({
  id: '',
  name: '',
  title: '{{.title}}',
  content: '{{.content}}',
  url: '{{.url}}',
  image: '{{.image}}',
  targets: '{{.targets}}',
})

const errors = reactive<{
  id: string
  name: string
  title: string
  content: string
}>({
  id: '',
  name: '',
  title: '',
  content: '',
})

const defaultSampleVars = () => ({
  title: '生产环境构建完成',
  content: '镜像 notify:v0.2.0 已推送至仓库并通过健康检查。',
  level: 'info',
  message: '镜像已推送至仓库',
  url: 'https://ci.example.com/builds/819',
  image: '',
  targets: 'devops,release-channel',
})

const sampleForm = reactive(defaultSampleVars())
const sampleJsonText = ref(JSON.stringify(defaultSampleVars(), null, 2))
const sampleJsonError = ref('')

const fieldLabels: Record<TemplateFieldKey, string> = {
  title: '通知标题',
  content: '通知内容',
  url: '跳转链接',
  image: '封面图片',
  targets: '投递目标',
}

const quickTokens = [
  { label: '标题 {{.title}}', token: '{{.title}}' },
  { label: '内容 {{.content}}', token: '{{.content}}' },
  { label: '级别大写 {{.level | upper}}', token: '{{.level | upper}}' },
  { label: '去空格 {{.content | trim}}', token: '{{.content | trim}}' },
  { label: '时间戳 {{.timestamp}}', token: '{{.timestamp}}' },
  { label: '链接 {{.url}}', token: '{{.url}}' },
  { label: '图片 {{.image}}', token: '{{.image}}' },
  { label: '目标 {{.targets}}', token: '{{.targets}}' },
  { label: '条件分支 {{if .url}}...{{end}}', token: '{{if .url}}\n查看详情：{{.url}}\n{{end}}' },
]

const levelOptions = [
  { title: 'INFO (信息)', value: 'info' },
  { title: 'SUCCESS (成功)', value: 'success' },
  { title: 'WARNING (警告)', value: 'warning' },
  { title: 'ERROR (错误)', value: 'error' },
]

const resetDialogState = () => {
  errors.id = ''
  errors.name = ''
  errors.title = ''
  errors.content = ''
  mobileTab.value = 'edit'
  activeField.value = 'content'
  imageLoaded.value = false
  imageLoadFailed.value = false

  const freshSample = defaultSampleVars()
  Object.assign(sampleForm, freshSample)
  sampleJsonText.value = JSON.stringify(freshSample, null, 2)
  sampleJsonError.value = ''

  if (props.editingTemplate) {
    form.id = props.editingTemplate.id || ''
    form.name = props.editingTemplate.name || ''
    form.title = props.editingTemplate.title ?? ''
    form.content = props.editingTemplate.content ?? ''
    form.url = props.editingTemplate.url ?? ''
    form.image = props.editingTemplate.image ?? ''
    form.targets = props.editingTemplate.targets ?? ''
  } else {
    form.id = ''
    form.name = ''
    form.title = '{{.title}}'
    form.content = '{{.content}}'
    form.url = '{{.url}}'
    form.image = '{{.image}}'
    form.targets = '{{.targets}}'
  }
}

watch(
  [() => props.modelValue, () => props.editingTemplate],
  ([visible]) => {
    if (visible) {
      resetDialogState()
    }
  },
  { immediate: true }
)

const handleSampleJsonChange = (val: string | null) => {
  const raw = val ?? ''
  sampleJsonText.value = raw
  if (!raw.trim()) {
    sampleJsonError.value = '测试变量 JSON 不能为空'
    return
  }
  try {
    const parsed = JSON.parse(raw)
    if (!parsed || typeof parsed !== 'object' || Array.isArray(parsed)) {
      sampleJsonError.value = '测试变量必须为 JSON 对象格式'
      return
    }
    sampleJsonError.value = ''
  } catch (err: any) {
    sampleJsonError.value = `JSON 语法错误: ${err?.message || '格式无效'}`
  }
}

const switchSampleMode = (mode: 'form' | 'json') => {
  if (mode === sampleMode.value) {
    return
  }
  if (mode === 'json') {
    sampleJsonText.value = JSON.stringify({ ...sampleForm }, null, 2)
    sampleJsonError.value = ''
  } else if (!sampleJsonError.value) {
    try {
      const parsed = JSON.parse(sampleJsonText.value)
      if (parsed && typeof parsed === 'object' && !Array.isArray(parsed)) {
        sampleForm.title = String(parsed.title ?? '')
        sampleForm.content = String(parsed.content ?? '')
        sampleForm.level = String(parsed.level ?? 'info')
        sampleForm.url = String(parsed.url ?? '')
        sampleForm.image = String(parsed.image ?? '')
        sampleForm.targets = String(parsed.targets ?? '')
      }
    } catch {
      // Keep current form values on invalid JSON
    }
  }
  sampleMode.value = mode
}

const resetSampleData = () => {
  const defaults = defaultSampleVars()
  Object.assign(sampleForm, defaults)
  sampleJsonText.value = JSON.stringify(defaults, null, 2)
  sampleJsonError.value = ''
  imageLoaded.value = false
  imageLoadFailed.value = false
}

const activeSampleVars = computed<Record<string, any>>(() => {
  if (sampleMode.value === 'json' && !sampleJsonError.value) {
    try {
      const parsed = JSON.parse(sampleJsonText.value)
      if (parsed && typeof parsed === 'object' && !Array.isArray(parsed)) {
        return {
          timestamp: new Date().toLocaleString('zh-CN'),
          ...parsed,
        }
      }
    } catch {
      // Fall back to sampleForm
    }
  }
  return {
    ...sampleForm,
    timestamp: new Date().toLocaleString('zh-CN'),
  }
})

const evaluateFieldPreview = (templateStr: string): string => {
  if (!templateStr) {
    return ''
  }
  const vars = activeSampleVars.value
  return templatesStore.previewTemplate(templateStr, {
    ...vars,
    title: vars.title ?? '',
    content: vars.content ?? '',
    level: vars.level ?? 'info',
    message: vars.message ?? vars.content ?? '',
    image: vars.image ?? '',
    url: vars.url ?? '',
  })
}

const renderedPreview = computed(() => {
  const targetsStr = evaluateFieldPreview(form.targets)
  const targetList = targetsStr
    .split(',')
    .map((s) => s.trim())
    .filter(Boolean)

  return {
    title: evaluateFieldPreview(form.title),
    content: evaluateFieldPreview(form.content),
    url: evaluateFieldPreview(form.url).trim(),
    image: evaluateFieldPreview(form.image).trim(),
    targets: targetList,
    level: String(activeSampleVars.value.level || 'info').toLowerCase(),
  }
})

watch(
  () => renderedPreview.value.image,
  () => {
    imageLoaded.value = false
    imageLoadFailed.value = false
  }
)

const handlePreviewImageLoad = () => {
  imageLoaded.value = true
  imageLoadFailed.value = false
}

const handlePreviewImageError = () => {
  imageLoadFailed.value = true
  imageLoaded.value = false
}

const insertToken = (token: string) => {
  const targetKey = activeField.value
  const current = form[targetKey] || ''
  if (!current) {
    form[targetKey] = token
    return
  }
  const needsSpace =
    !current.endsWith(' ') && !current.endsWith('\n') && !token.startsWith('\n')
  form[targetKey] = `${current}${needsSpace ? ' ' : ''}${token}`
}

const validateForm = (): boolean => {
  let valid = true
  errors.id = ''
  errors.name = ''
  errors.title = ''
  errors.content = ''

  const trimmedId = form.id.trim()
  if (!trimmedId) {
    errors.id = '请输入模板唯一 ID'
    valid = false
  } else if (!/^[a-zA-Z0-9_-]+$/.test(trimmedId)) {
    errors.id = '模板 ID 仅允许包含字母、数字、下划线(_)和连字符(-)'
    valid = false
  } else if (!isEditMode.value && props.existingIds.includes(trimmedId)) {
    errors.id = `模板 ID「${trimmedId}」已存在，请更换`
    valid = false
  }

  if (!form.name.trim()) {
    errors.name = '请输入模板名称'
    valid = false
  }

  if (!form.title.trim()) {
    errors.title = '请输入通知标题模板'
    valid = false
  }

  if (!form.content.trim()) {
    errors.content = '请输入通知内容模板'
    valid = false
  }

  if (!valid) {
    mobileTab.value = 'edit'
  }

  return valid
}

const handleSave = () => {
  if (!validateForm()) {
    return
  }
  emit('save', {
    id: form.id.trim(),
    name: form.name.trim(),
    title: form.title,
    content: form.content,
    url: form.url,
    image: form.image,
    targets: form.targets,
  })
}

const handleCancel = () => {
  isOpen.value = false
  emit('cancel')
}
</script>

<template>
  <UiModal
    v-model="isOpen"
    :title="isEditMode ? `编辑模板 · ${editingTemplate?.name || ''}` : '新建消息模板'"
    subtitle="左侧编写 Go 模板语法，右侧实时模拟通知卡片渲染与动态过滤结果"
    size="xl"
    @close="emit('cancel')"
  >
    <!-- 移动端分栏切换 Tabs (< 768px 显示) -->
    <div class="mobile-studio-tabs" role="tablist" aria-label="模板编辑与实时预览切换">
      <button
        type="button"
        role="tab"
        class="studio-tab-btn"
        :class="{ 'is-active': mobileTab === 'edit' }"
        :aria-selected="mobileTab === 'edit'"
        @click="mobileTab = 'edit'"
      >
        <UiIcon name="code" :size="16" />
        <span>编辑模板</span>
      </button>
      <button
        type="button"
        role="tab"
        class="studio-tab-btn"
        :class="{ 'is-active': mobileTab === 'preview' }"
        :aria-selected="mobileTab === 'preview'"
        @click="mobileTab = 'preview'"
      >
        <UiIcon name="eye" :size="16" />
        <span>实时预览</span>
      </button>
    </div>

    <div class="studio-split">
      <!-- 左栏：模板字段与变量快捷插入 -->
      <div class="studio-pane" :class="{ 'is-mobile-hidden': mobileTab !== 'edit' }">
        <div class="form-row-two">
          <UiInput
            v-model="form.id"
            label="模板 ID"
            placeholder="例如：deploy_alert"
            hint="唯一标识符，创建后不可修改"
            :error="errors.id"
            :readonly="isEditMode"
            :disabled="isEditMode"
            required
            monospace
          />
          <UiInput
            v-model="form.name"
            label="模板名称"
            placeholder="例如：生产发布通知"
            hint="便于在应用中识别与绑定"
            :error="errors.name"
            required
          />
        </div>

        <!-- 1-Click 变量快捷插入栏 -->
        <div class="token-bar-card">
          <div class="token-bar-header">
            <span class="token-bar-title">
              <UiIcon name="bolt" :size="14" />
              <span>一键插入模板语法</span>
            </span>
            <div class="target-selector">
              <span class="target-label">插入至：</span>
              <button
                v-for="(label, key) in fieldLabels"
                :key="key"
                type="button"
                class="target-chip"
                :class="{ 'is-selected': activeField === key }"
                @click="activeField = key"
              >
                {{ label }}
              </button>
            </div>
          </div>
          <div class="token-chips">
            <button
              v-for="item in quickTokens"
              :key="item.token"
              type="button"
              class="token-btn"
              @click="insertToken(item.token)"
            >
              <code>{{ item.label }}</code>
            </button>
          </div>
        </div>

        <!-- 模板主体字段（全部支持自动增高与拖拽缩放，完整展示长 Go 模板表达式） -->
        <div class="field-focus-wrap" @focusin="activeField = 'title'">
          <UiTextarea
            v-model="form.title"
            label="通知标题模板"
            placeholder="例如：[{{.level | upper}}] {{.title}}"
            :rows="2"
            auto-grow
            :max-height="220"
            :error="errors.title"
            required
            monospace
            copyable
          />
        </div>

        <div class="field-focus-wrap" @focusin="activeField = 'content'">
          <UiTextarea
            v-model="form.content"
            label="通知内容模板"
            placeholder="支持多行文本、{{.content}} 变量及 {{if .url}}...{{end}} 条件判断"
            :rows="6"
            auto-grow
            :max-height="420"
            :error="errors.content"
            required
            monospace
            copyable
          />
        </div>

        <div class="optional-fields-box">
          <div class="optional-heading">扩展路由与富媒体字段（可选 · 支持长表达式自动换行）</div>
          <div class="field-focus-wrap" @focusin="activeField = 'url'">
            <UiTextarea
              v-model="form.url"
              label="跳转链接 (url)"
              icon="link"
              placeholder="{{.url}} 或 Go 模板条件表达式"
              :rows="2"
              auto-grow
              :max-height="220"
              clearable
              copyable
              monospace
            />
          </div>
          <div class="field-focus-wrap" @focusin="activeField = 'image'">
            <UiTextarea
              v-model="form.image"
              label="封面图片 (image)"
              icon="image"
              placeholder="{{.image}} 或 Go 模板条件表达式"
              :rows="2"
              auto-grow
              :max-height="240"
              clearable
              copyable
              monospace
            />
          </div>
          <div class="field-focus-wrap" @focusin="activeField = 'targets'">
            <UiTextarea
              v-model="form.targets"
              label="指定目标 (targets)"
              icon="send"
              placeholder="{{.targets}} 或 user1,user2"
              hint="覆盖通知渠道默认接收人，多个目标以英文逗号分隔，支持 Go 模板表达式"
              :rows="2"
              auto-grow
              :max-height="200"
              clearable
              copyable
              monospace
            />
          </div>
        </div>
      </div>

      <!-- 右栏：实时消息卡片预览 + 可编辑测试变量 -->
      <div
        class="studio-pane studio-pane--preview"
        :class="{ 'is-mobile-hidden': mobileTab !== 'preview' }"
      >
        <div class="preview-stage-card">
          <div class="preview-stage-head">
            <span class="stage-title">
              <UiIcon name="eye" :size="15" />
              <span>实时推送卡片预览</span>
            </span>
            <div class="surface-toggle" role="group" aria-label="预览背景模式">
              <button
                type="button"
                class="surface-btn"
                :class="{ 'is-active': previewSurface === 'auto' }"
                @click="previewSurface = 'auto'"
              >
                跟随主题
              </button>
              <button
                type="button"
                class="surface-btn"
                :class="{ 'is-active': previewSurface === 'light' }"
                @click="previewSurface = 'light'"
              >
                浅色
              </button>
              <button
                type="button"
                class="surface-btn"
                :class="{ 'is-active': previewSurface === 'dark' }"
                @click="previewSurface = 'dark'"
              >
                深色
              </button>
            </div>
          </div>

          <!-- 拟真消息通知卡片 -->
          <div class="mockup-backdrop" :data-surface="previewSurface">
            <article class="notif-mockup-card">
              <div class="notif-mockup-meta">
                <span class="notif-app-brand">
                  <span class="notif-brand-dot" :data-level="renderedPreview.level" />
                  <span>Notify Push</span>
                </span>
                <span class="notif-time">刚刚</span>
              </div>

              <div
                v-if="renderedPreview.image && !imageLoadFailed"
                v-show="imageLoaded"
                class="notif-cover-wrap"
              >
                <img
                  :src="renderedPreview.image"
                  alt="通知封面预览"
                  class="notif-cover-img"
                  @load="handlePreviewImageLoad"
                  @error="handlePreviewImageError"
                />
              </div>
              <div
                v-if="renderedPreview.image && (!imageLoaded || imageLoadFailed)"
                class="notif-image-pill"
              >
                <UiIcon name="image" :size="14" />
                <span>封面图片：{{ renderedPreview.image }}</span>
              </div>

              <h3 class="notif-title">
                {{ renderedPreview.title || '（标题渲染结果为空）' }}
              </h3>

              <div class="notif-body">
                {{ renderedPreview.content || '（内容渲染结果为空）' }}
              </div>

              <div v-if="renderedPreview.url" class="notif-link-row">
                <UiIcon name="external-link" :size="14" />
                <span class="notif-link-text">{{ renderedPreview.url }}</span>
              </div>

              <div v-if="renderedPreview.targets.length > 0" class="notif-targets-row">
                <span class="targets-caption">投递目标：</span>
                <UiBadge
                  v-for="t in renderedPreview.targets"
                  :key="t"
                  variant="neutral"
                  size="sm"
                >
                  {{ t }}
                </UiBadge>
              </div>
            </article>
          </div>
        </div>

        <!-- 可编辑测试变量沙盒 -->
        <div class="sample-vars-card">
          <div class="sample-vars-head">
            <span class="stage-title">
              <UiIcon name="sliders" :size="15" />
              <span>测试变量沙盒</span>
            </span>
            <div class="sample-head-controls">
              <button
                type="button"
                class="surface-btn"
                :class="{ 'is-active': sampleMode === 'form' }"
                @click="switchSampleMode('form')"
              >
                表单输入
              </button>
              <button
                type="button"
                class="surface-btn"
                :class="{ 'is-active': sampleMode === 'json' }"
                @click="switchSampleMode('json')"
              >
                JSON 变量
              </button>
              <button type="button" class="reset-link-btn" @click="resetSampleData">
                重置示例
              </button>
            </div>
          </div>

          <div v-if="sampleMode === 'form'" class="sample-form-grid">
            <UiInput v-model="sampleForm.title" label="示例 title" clearable />
            <UiSelect
              v-model="sampleForm.level"
              :items="levelOptions"
              label="示例 level (测试 upper/lower)"
            />
            <div class="span-full">
              <UiTextarea
                v-model="sampleForm.content"
                label="示例 content"
                :rows="2"
              />
            </div>
            <UiInput
              v-model="sampleForm.url"
              label="示例 url (清空可测试 {{if .url}})"
              clearable
              monospace
            />
            <UiInput
              v-model="sampleForm.targets"
              label="示例 targets"
              clearable
              monospace
            />
          </div>

          <div v-else class="sample-json-box">
            <UiTextarea
              :model-value="sampleJsonText"
              label="自定义请求 JSON 变量（支持任意自定义字段如 {{.service}}）"
              :rows="6"
              :error="sampleJsonError"
              monospace
              @update:model-value="handleSampleJsonChange"
            />
          </div>
        </div>
      </div>
    </div>

    <template #footer>
      <div class="modal-footer-bar">
        <UiButton variant="secondary" @click="handleCancel">取消</UiButton>
        <UiButton variant="primary" icon="check" :loading="loading" @click="handleSave">
          {{ isEditMode ? '保存修改' : '创建模板' }}
        </UiButton>
      </div>
    </template>
  </UiModal>
</template>

<style scoped>
.mobile-studio-tabs {
  display: none;
  gap: 8px;
  margin-bottom: 14px;
  padding: 4px;
  border-radius: var(--radius-md, 12px);
  background: var(--bg-subtle);
  border: 1px solid var(--border-subtle);
}

.studio-tab-btn {
  flex: 1;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  min-height: 44px;
  border: 0;
  border-radius: var(--radius-sm, 8px);
  background: transparent;
  color: var(--text-secondary);
  font-size: 0.875rem;
  font-weight: 600;
  cursor: pointer;
}

.studio-tab-btn.is-active {
  background: var(--bg-surface);
  color: var(--accent-primary);
  box-shadow: 0 1px 4px rgba(0, 0, 0, 0.08);
}

.studio-split {
  display: grid;
  grid-template-columns: minmax(0, 1.08fr) minmax(0, 0.92fr);
  gap: 20px;
  align-items: start;
  width: 100%;
  min-width: 0;
}

.studio-pane {
  display: flex;
  flex-direction: column;
  gap: 14px;
  min-width: 0;
}

@media (min-width: 768px) {
  .studio-pane--preview {
    position: sticky;
    top: 0;
  }
}

.form-row-two {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;
  min-width: 0;
}

.field-focus-wrap {
  min-width: 0;
}

.token-bar-card {
  display: flex;
  flex-direction: column;
  gap: 10px;
  padding: 12px;
  border-radius: var(--radius-md, 12px);
  background: var(--bg-subtle);
  border: 1px solid var(--border-subtle);
}

.token-bar-header {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.token-bar-title {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  font-size: 0.8125rem;
  font-weight: 600;
  color: var(--text-primary);
}

.target-selector {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 4px;
}

.target-label {
  font-size: 0.75rem;
  color: var(--text-muted);
}

.target-chip {
  min-height: 28px;
  padding: 2px 8px;
  border-radius: 999px;
  border: 1px solid var(--border-subtle);
  background: var(--bg-surface);
  color: var(--text-secondary);
  font-size: 0.75rem;
  cursor: pointer;
}

.target-chip.is-selected {
  border-color: var(--accent-primary);
  background: var(--accent-primary-soft);
  color: var(--accent-primary);
  font-weight: 600;
}

.token-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}

.token-btn {
  min-height: 34px;
  padding: 4px 10px;
  border-radius: var(--radius-sm, 8px);
  border: 1px solid var(--border-default);
  background: var(--bg-surface);
  color: var(--text-primary);
  font-size: 0.75rem;
  cursor: pointer;
  transition: border-color 0.15s ease, background-color 0.15s ease;
}

.token-btn:hover {
  border-color: var(--accent-primary);
  background: var(--accent-primary-soft);
  color: var(--accent-primary);
}

.token-btn code {
  font-family: var(--font-mono);
}

.optional-fields-box {
  display: flex;
  flex-direction: column;
  gap: 12px;
  padding: 12px;
  border-radius: var(--radius-md, 12px);
  background: var(--bg-subtle);
  border: 1px solid var(--border-subtle);
}

.optional-heading {
  font-size: 0.8125rem;
  font-weight: 600;
  color: var(--text-secondary);
}

.preview-stage-card,
.sample-vars-card {
  display: flex;
  flex-direction: column;
  gap: 12px;
  padding: 14px;
  border-radius: var(--radius-lg, 16px);
  background: var(--bg-subtle);
  border: 1px solid var(--border-subtle);
  min-width: 0;
}

.preview-stage-head,
.sample-vars-head {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.stage-title {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: 0.875rem;
  font-weight: 600;
  color: var(--text-primary);
}

.surface-toggle,
.sample-head-controls {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
}

.surface-btn {
  min-height: 32px;
  padding: 4px 10px;
  border-radius: 999px;
  border: 1px solid var(--border-subtle);
  background: var(--bg-surface);
  color: var(--text-secondary);
  font-size: 0.75rem;
  font-weight: 500;
  cursor: pointer;
}

.surface-btn.is-active {
  border-color: var(--accent-primary);
  background: var(--accent-primary-soft);
  color: var(--accent-primary);
  font-weight: 600;
}

.reset-link-btn {
  min-height: 32px;
  padding: 4px 8px;
  border: 0;
  background: transparent;
  color: var(--accent-primary);
  font-size: 0.75rem;
  font-weight: 500;
  cursor: pointer;
}

.mockup-backdrop {
  padding: 16px;
  border-radius: var(--radius-md, 12px);
  background: var(--bg-canvas);
  border: 1px solid var(--border-subtle);
}

.mockup-backdrop[data-surface='light'] {
  --mockup-bg: #ffffff;
  --mockup-text: #0f172a;
  --mockup-sub: #475569;
  --mockup-border: rgba(15, 23, 42, 0.1);
  background: linear-gradient(145deg, #e0f2fe 0%, #f1f5f9 100%);
}

.mockup-backdrop[data-surface='dark'] {
  --mockup-bg: rgba(15, 23, 38, 0.92);
  --mockup-text: #f1f5f9;
  --mockup-sub: #94a3b8;
  --mockup-border: rgba(255, 255, 255, 0.14);
  background: linear-gradient(145deg, #060b14 0%, #0f172a 100%);
}

.notif-mockup-card {
  display: flex;
  flex-direction: column;
  gap: 10px;
  padding: 14px 16px;
  border-radius: 14px;
  background: var(--mockup-bg, var(--bg-surface));
  color: var(--mockup-text, var(--text-primary));
  border: 1px solid var(--mockup-border, var(--border-default));
  box-shadow: 0 8px 24px rgba(0, 0, 0, 0.08);
  min-width: 0;
}

.notif-mockup-meta {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  font-size: 0.75rem;
  color: var(--mockup-sub, var(--text-muted));
}

.notif-app-brand {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-weight: 600;
}

.notif-brand-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: var(--accent-primary);
}

.notif-brand-dot[data-level='warning'] {
  background: var(--color-warning);
}

.notif-brand-dot[data-level='error'] {
  background: var(--color-danger);
}

.notif-brand-dot[data-level='success'] {
  background: var(--color-success);
}

.notif-cover-wrap {
  border-radius: 10px;
  overflow: hidden;
  max-height: 150px;
  border: 1px solid var(--mockup-border, var(--border-subtle));
}

.notif-cover-img {
  display: block;
  width: 100%;
  height: 140px;
  object-fit: cover;
}

.notif-image-pill {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 6px 10px;
  border-radius: 8px;
  background: var(--bg-subtle);
  color: var(--mockup-sub, var(--text-secondary));
  font-family: var(--font-mono);
  font-size: 0.75rem;
  overflow-wrap: anywhere;
}

.notif-title {
  margin: 0;
  font-size: 1rem;
  font-weight: 700;
  line-height: 1.4;
  overflow-wrap: anywhere;
}

.notif-body {
  font-size: 0.875rem;
  line-height: 1.6;
  color: var(--mockup-sub, var(--text-secondary));
  white-space: pre-wrap;
  overflow-wrap: anywhere;
}

.notif-link-row {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding-top: 6px;
  border-top: 1px solid var(--mockup-border, var(--border-subtle));
  color: var(--accent-primary);
  font-size: 0.8125rem;
  font-weight: 500;
  min-width: 0;
}

.notif-link-text {
  overflow-wrap: anywhere;
}

.notif-targets-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
  padding-top: 4px;
}

.targets-caption {
  font-size: 0.75rem;
  color: var(--mockup-sub, var(--text-muted));
}

.sample-form-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 10px;
  min-width: 0;
}

.span-full {
  grid-column: 1 / -1;
}

.sample-json-box {
  min-width: 0;
}

.modal-footer-bar {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 10px;
  width: 100%;
}

@media (max-width: 767px) {
  .mobile-studio-tabs {
    display: flex;
  }

  .studio-split {
    grid-template-columns: minmax(0, 1fr);
  }

  .studio-pane.is-mobile-hidden {
    display: none;
  }

  .form-row-two,
  .sample-form-grid {
    grid-template-columns: minmax(0, 1fr);
  }

  .token-btn,
  .target-chip,
  .surface-btn,
  .reset-link-btn {
    min-height: 44px;
  }
}

@media (prefers-reduced-motion: reduce) {
  .token-btn {
    transition: none;
  }
}
</style>
