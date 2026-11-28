<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import type { IMessageTemplate } from '@/store/templates'
import {
  UiBadge,
  UiButton,
  UiIcon,
  UiModal,
  UiTextarea,
} from '@/components/ui'

interface Props {
  modelValue?: boolean
  existingTemplates?: Record<string, IMessageTemplate>
  loading?: boolean
}

const props = withDefaults(defineProps<Props>(), {
  modelValue: false,
  existingTemplates: () => ({}),
  loading: false,
})

const emit = defineEmits<{
  (e: 'update:modelValue', value: boolean): void
  (
    e: 'import',
    data: {
      templates: IMessageTemplate[]
      conflictStrategy: 'skip' | 'overwrite' | 'generate'
    }
  ): void
  (e: 'cancel'): void
}>()

const isOpen = computed({
  get: () => props.modelValue,
  set: (v: boolean) => emit('update:modelValue', v),
})

const fileInputRef = ref<HTMLInputElement | null>(null)
const isDragging = ref(false)
const uploadedFileName = ref('')
const importText = ref('')
const parsedTemplates = ref<IMessageTemplate[]>([])
const selectedIds = ref<string[]>([])
const conflictStrategy = ref<'skip' | 'overwrite' | 'generate'>('generate')
const errorMessage = ref('')

const strategyOptions: Array<{
  value: 'skip' | 'overwrite' | 'generate'
  title: string
  description: string
}> = [
  {
    value: 'skip',
    title: '跳过已存在',
    description: '保留现有同 ID 模板不变，仅导入新增模板',
  },
  {
    value: 'overwrite',
    title: '覆盖已存在',
    description: '使用导入的 JSON 数据替换现有的同 ID 模板',
  },
  {
    value: 'generate',
    title: '自动生成新 ID',
    description: '为冲突模板自动附加唯一随机后缀，安全保留两份模板',
  },
]

const isConflicting = (tpl: IMessageTemplate): boolean => {
  return Boolean(props.existingTemplates[tpl.id])
}

const conflictCount = computed(() => {
  return parsedTemplates.value.filter((tpl) => isConflicting(tpl)).length
})

const newCount = computed(() => {
  return parsedTemplates.value.length - conflictCount.value
})

const canImport = computed(() => {
  return parsedTemplates.value.length > 0 && selectedIds.value.length > 0 && !props.loading
})

const allSelected = computed(() => {
  return (
    parsedTemplates.value.length > 0 &&
    selectedIds.value.length === parsedTemplates.value.length
  )
})

const clearParsed = () => {
  parsedTemplates.value = []
  selectedIds.value = []
}

const resetState = () => {
  importText.value = ''
  uploadedFileName.value = ''
  isDragging.value = false
  conflictStrategy.value = 'generate'
  errorMessage.value = ''
  clearParsed()
}

watch(
  () => props.modelValue,
  (visible) => {
    if (!visible) {
      resetState()
    }
  }
)

const parseTemplateJson = (rawText: string) => {
  const trimmed = rawText.trim()
  if (!trimmed) {
    errorMessage.value = ''
    clearParsed()
    return
  }

  try {
    errorMessage.value = ''
    const parsed = JSON.parse(trimmed)
    let rawList: any[] = []

    if (Array.isArray(parsed)) {
      rawList = parsed
    } else if (parsed && typeof parsed === 'object' && Array.isArray(parsed.templates)) {
      rawList = parsed.templates
    } else if (parsed && typeof parsed === 'object' && parsed.id && parsed.name) {
      rawList = [parsed]
    } else if (parsed && typeof parsed === 'object') {
      rawList = Object.values(parsed)
    } else {
      throw new Error('不支持的 JSON 结构，请提供模板数组或导出的 JSON 对象')
    }

    const seenIds = new Set<string>()
    const validList: IMessageTemplate[] = []

    for (const item of rawList) {
      if (
        item &&
        typeof item === 'object' &&
        typeof item.id === 'string' &&
        item.id.trim() &&
        typeof item.name === 'string' &&
        item.name.trim() &&
        typeof item.title === 'string' &&
        typeof item.content === 'string'
      ) {
        const cleanId = item.id.trim()
        if (!seenIds.has(cleanId)) {
          seenIds.add(cleanId)
          validList.push({
            id: cleanId,
            name: item.name.trim(),
            title: item.title,
            content: item.content,
            url: typeof item.url === 'string' ? item.url : '',
            image: typeof item.image === 'string' ? item.image : '',
            targets: typeof item.targets === 'string' ? item.targets : '',
          })
        }
      }
    }

    if (validList.length === 0) {
      throw new Error('未识别到包含 id、name、title、content 的有效模板记录')
    }

    parsedTemplates.value = validList
    selectedIds.value = validList.map((t) => t.id)
  } catch (err: any) {
    clearParsed()
    errorMessage.value = `JSON 解析校验失败：${err?.message || '格式无效'}`
  }
}

const onTextUpdate = (val: string | null) => {
  importText.value = val ?? ''
  parseTemplateJson(importText.value)
}

const triggerFileSelect = () => {
  fileInputRef.value?.click()
}

const readJsonFile = async (file: File) => {
  if (!file.name.toLowerCase().endsWith('.json') && file.type !== 'application/json') {
    errorMessage.value = '请选择 .json 格式的模板文件'
    return
  }
  try {
    const content = await file.text()
    uploadedFileName.value = file.name
    importText.value = content
    parseTemplateJson(content)
  } catch {
    errorMessage.value = '读取文件失败，请重试或直接粘贴 JSON 文本'
  }
}

const handleFileChange = async (e: Event) => {
  const input = e.target as HTMLInputElement
  const file = input.files?.[0]
  if (file) {
    await readJsonFile(file)
  }
  input.value = ''
}

const handleDrop = async (e: DragEvent) => {
  isDragging.value = false
  const file = e.dataTransfer?.files?.[0]
  if (file) {
    await readJsonFile(file)
  }
}

const toggleSelectAll = () => {
  if (allSelected.value) {
    selectedIds.value = []
  } else {
    selectedIds.value = parsedTemplates.value.map((t) => t.id)
  }
}

const toggleTemplateId = (id: string) => {
  if (selectedIds.value.includes(id)) {
    selectedIds.value = selectedIds.value.filter((item) => item !== id)
  } else {
    selectedIds.value = [...selectedIds.value, id]
  }
}

const handleConfirmImport = () => {
  const chosen = parsedTemplates.value.filter((t) => selectedIds.value.includes(t.id))
  if (chosen.length === 0) {
    return
  }
  emit('import', {
    templates: chosen,
    conflictStrategy: conflictStrategy.value,
  })
}

const handleClose = () => {
  isOpen.value = false
  emit('cancel')
}
</script>

<template>
  <UiModal
    v-model="isOpen"
    title="导入消息模板"
    subtitle="上传 .json 导出文件或粘贴分享 JSON，自动校验 ID 冲突并按策略安全导入"
    size="lg"
    @close="emit('cancel')"
  >
    <div class="import-body">
      <!-- 拖拽或选择 JSON 文件上传区 -->
      <div
        class="upload-dropzone"
        :class="{ 'is-dragging': isDragging }"
        role="button"
        tabindex="0"
        aria-label="点击或拖拽上传模板 JSON 文件"
        @click="triggerFileSelect"
        @keydown.enter.prevent="triggerFileSelect"
        @keydown.space.prevent="triggerFileSelect"
        @dragover.prevent="isDragging = true"
        @dragleave.prevent="isDragging = false"
        @drop.prevent="handleDrop"
      >
        <input
          ref="fileInputRef"
          type="file"
          accept=".json,application/json"
          class="sr-only-input"
          @change="handleFileChange"
        />
        <div class="dropzone-icon">
          <UiIcon name="upload" :size="22" />
        </div>
        <div class="dropzone-copy">
          <div class="dropzone-title">
            {{ uploadedFileName ? `已加载文件：${uploadedFileName}` : '拖拽 .json 文件到此处，或点击选择文件' }}
          </div>
          <div class="dropzone-hint">
            支持单个模板、批量导出包（templates 数组）及键值字典格式
          </div>
        </div>
      </div>

      <!-- JSON 粘贴文本框 -->
      <UiTextarea
        :model-value="importText"
        label="或直接粘贴模板 JSON 内容"
        placeholder='{"templates": [{"id": "alert_tpl", "name": "告警模板", "title": "{{.title}}", "content": "{{.content}}"}]}'
        :rows="6"
        monospace
        @update:model-value="onTextUpdate"
      />

      <!-- 错误提示横幅 -->
      <div v-if="errorMessage" class="error-banner" role="alert">
        <UiIcon name="error" :size="18" />
        <span>{{ errorMessage }}</span>
      </div>

      <!-- 校验预览列表与冲突策略 -->
      <template v-if="parsedTemplates.length > 0">
        <div class="preview-section">
          <div class="preview-head">
            <div class="preview-stats">
              <span class="section-label">解析校验预览</span>
              <UiBadge variant="primary" size="sm">共 {{ parsedTemplates.length }} 个</UiBadge>
              <UiBadge v-if="newCount > 0" variant="success" size="sm">新增 {{ newCount }}</UiBadge>
              <UiBadge v-if="conflictCount > 0" variant="warning" size="sm">
                冲突 {{ conflictCount }}
              </UiBadge>
            </div>
            <button type="button" class="select-all-btn" @click="toggleSelectAll">
              {{ allSelected ? '取消全选' : '全选全部' }}
            </button>
          </div>

          <div class="preview-table-wrap">
            <table class="preview-table">
              <thead>
                <tr>
                  <th class="col-check">选择</th>
                  <th>模板名称 / ID</th>
                  <th>包含字段</th>
                  <th>状态校验</th>
                </tr>
              </thead>
              <tbody>
                <tr
                  v-for="tpl in parsedTemplates"
                  :key="tpl.id"
                  class="preview-row"
                  @click="toggleTemplateId(tpl.id)"
                >
                  <td class="col-check" @click.stop>
                    <input
                      type="checkbox"
                      class="native-checkbox"
                      :checked="selectedIds.includes(tpl.id)"
                      :aria-label="`选择模板 ${tpl.name}`"
                      @change="toggleTemplateId(tpl.id)"
                    />
                  </td>
                  <td>
                    <div class="row-name">{{ tpl.name }}</div>
                    <code class="row-id">{{ tpl.id }}</code>
                  </td>
                  <td>
                    <div class="row-fields">
                      <span class="mini-tag">标题</span>
                      <span class="mini-tag">内容</span>
                      <span v-if="tpl.url" class="mini-tag">链接</span>
                      <span v-if="tpl.image" class="mini-tag">图片</span>
                      <span v-if="tpl.targets" class="mini-tag">目标</span>
                    </div>
                  </td>
                  <td>
                    <UiBadge
                      :variant="isConflicting(tpl) ? 'warning' : 'success'"
                      size="sm"
                    >
                      {{ isConflicting(tpl) ? '已存在冲突' : '全新模板' }}
                    </UiBadge>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>

        <!-- 冲突处理策略 -->
        <div class="strategy-section">
          <div class="section-label">ID 冲突处理策略</div>
          <div class="strategy-grid" role="radiogroup" aria-label="ID 冲突处理策略">
            <label
              v-for="opt in strategyOptions"
              :key="opt.value"
              class="strategy-card"
              :class="{ 'is-selected': conflictStrategy === opt.value }"
            >
              <input
                v-model="conflictStrategy"
                type="radio"
                name="template-conflict-strategy"
                :value="opt.value"
                class="strategy-radio"
              />
              <div class="strategy-content">
                <div class="strategy-title">{{ opt.title }}</div>
                <div class="strategy-desc">{{ opt.description }}</div>
              </div>
            </label>
          </div>
        </div>
      </template>
    </div>

    <template #footer>
      <div class="modal-footer-bar">
        <UiButton variant="secondary" @click="handleClose">取消</UiButton>
        <UiButton
          variant="primary"
          icon="upload"
          :disabled="!canImport"
          :loading="loading"
          @click="handleConfirmImport"
        >
          导入已选 ({{ selectedIds.length }})
        </UiButton>
      </div>
    </template>
  </UiModal>
</template>

<style scoped>
.import-body {
  display: flex;
  flex-direction: column;
  gap: 16px;
  min-width: 0;
}

.upload-dropzone {
  display: flex;
  align-items: center;
  gap: 14px;
  padding: 16px;
  border-radius: var(--radius-md, 12px);
  border: 1.5px dashed var(--border-strong);
  background: var(--bg-subtle);
  cursor: pointer;
  transition: border-color 0.16s ease, background-color 0.16s ease;
}

.upload-dropzone:hover,
.upload-dropzone.is-dragging {
  border-color: var(--accent-primary);
  background: var(--accent-primary-soft);
}

.sr-only-input {
  position: absolute;
  width: 1px;
  height: 1px;
  opacity: 0;
  pointer-events: none;
}

.dropzone-icon {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 44px;
  height: 44px;
  border-radius: var(--radius-md, 12px);
  background: var(--bg-surface);
  color: var(--accent-primary);
  flex-shrink: 0;
}

.dropzone-copy {
  min-width: 0;
  flex: 1;
}

.dropzone-title {
  font-size: 0.875rem;
  font-weight: 600;
  color: var(--text-primary);
  overflow-wrap: anywhere;
}

.dropzone-hint {
  margin-top: 2px;
  font-size: 0.75rem;
  color: var(--text-secondary);
}

.error-banner {
  display: flex;
  align-items: flex-start;
  gap: 8px;
  padding: 10px 12px;
  border-radius: var(--radius-md, 12px);
  background: var(--color-danger-soft);
  border: 1px solid var(--color-danger);
  color: var(--text-primary);
  font-size: 0.8125rem;
  overflow-wrap: anywhere;
}

.preview-section,
.strategy-section {
  display: flex;
  flex-direction: column;
  gap: 10px;
  min-width: 0;
}

.preview-head {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.preview-stats {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
}

.section-label {
  font-size: 0.875rem;
  font-weight: 600;
  color: var(--text-primary);
}

.select-all-btn {
  min-height: 36px;
  padding: 4px 10px;
  border-radius: var(--radius-sm, 8px);
  border: 1px solid var(--border-subtle);
  background: var(--bg-subtle);
  color: var(--accent-primary);
  font-size: 0.75rem;
  font-weight: 600;
  cursor: pointer;
}

.preview-table-wrap {
  max-height: 220px;
  overflow-y: auto;
  border-radius: var(--radius-md, 12px);
  border: 1px solid var(--border-subtle);
  background: var(--bg-surface);
}

.preview-table {
  width: 100%;
  border-collapse: collapse;
  font-size: 0.8125rem;
}

.preview-table th {
  position: sticky;
  top: 0;
  z-index: 1;
  text-align: left;
  padding: 8px 12px;
  background: var(--bg-subtle);
  color: var(--text-secondary);
  font-weight: 600;
  border-bottom: 1px solid var(--border-subtle);
}

.preview-table td {
  padding: 10px 12px;
  border-bottom: 1px solid var(--border-subtle);
  vertical-align: middle;
}

.preview-row {
  cursor: pointer;
}

.preview-row:hover {
  background: var(--bg-hover);
}

.col-check {
  width: 48px;
  text-align: center;
}

.native-checkbox {
  width: 18px;
  height: 18px;
  accent-color: var(--accent-primary);
  cursor: pointer;
}

.row-name {
  font-weight: 600;
  color: var(--text-primary);
  overflow-wrap: anywhere;
}

.row-id {
  font-family: var(--font-mono);
  font-size: 0.75rem;
  color: var(--text-muted);
  overflow-wrap: anywhere;
}

.row-fields {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
}

.mini-tag {
  padding: 1px 6px;
  border-radius: 6px;
  background: var(--bg-subtle);
  color: var(--text-secondary);
  font-size: 0.6875rem;
}

.strategy-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 10px;
}

.strategy-card {
  display: flex;
  align-items: flex-start;
  gap: 8px;
  padding: 12px;
  min-height: 44px;
  border-radius: var(--radius-md, 12px);
  border: 1px solid var(--border-default);
  background: var(--bg-surface);
  cursor: pointer;
  transition: border-color 0.15s ease, background-color 0.15s ease;
}

.strategy-card.is-selected {
  border-color: var(--accent-primary);
  background: var(--accent-primary-soft);
}

.strategy-radio {
  margin-top: 3px;
  accent-color: var(--accent-primary);
  flex-shrink: 0;
}

.strategy-content {
  min-width: 0;
}

.strategy-title {
  font-size: 0.8125rem;
  font-weight: 600;
  color: var(--text-primary);
}

.strategy-desc {
  margin-top: 3px;
  font-size: 0.75rem;
  line-height: 1.4;
  color: var(--text-secondary);
}

.modal-footer-bar {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 10px;
  width: 100%;
}

@media (max-width: 640px) {
  .strategy-grid {
    grid-template-columns: minmax(0, 1fr);
  }

  .preview-table th:nth-child(3),
  .preview-table td:nth-child(3) {
    display: none;
  }

  .select-all-btn {
    min-height: 44px;
  }
}

@media (prefers-reduced-motion: reduce) {
  .upload-dropzone,
  .strategy-card {
    transition: none;
  }
}
</style>
