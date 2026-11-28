<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useTemplatesStore, type IMessageTemplate } from '@/store/templates'
import { useAppsStore } from '@/store/apps'
import { useConfirmDialog, useToastNotify } from '@/store/ui'
import { copyToClipboard } from '@/common/utils'
import type { NotificationApp } from '@/common/types'
import {
  UiBadge,
  UiButton,
  UiCard,
  UiEmptyState,
  UiIcon,
  UiInput,
  UiSkeleton,
} from '@/components/ui'
import TemplateEditDialog from '@/components/dialog/TemplateEditDialog.vue'
import TemplateImportDialog from '@/components/dialog/TemplateImportDialog.vue'

const templatesStore = useTemplatesStore()
const appsStore = useAppsStore()
const toast = useToastNotify()
const { confirm } = useConfirmDialog()

const pageLoading = ref(true)
const searchQuery = ref('')
const filterMode = ref<'all' | 'bound' | 'unbound'>('all')

const showEditDialog = ref(false)
const showImportDialog = ref(false)
const editingTemplate = ref<IMessageTemplate | null>(null)
const defaultSyntaxFallback = '{{.content}}'

const samplePreviewVars = {
  title: '集群负载告警',
  content: '节点 worker-02 内存占用升至 88%，请检查容器调度状态。',
  level: 'warning',
  message: '节点 worker-02 内存占用升至 88%',
  url: 'https://status.example.com/incidents/42',
  image: '',
  targets: 'ops-oncall',
}

const allTemplates = computed<IMessageTemplate[]>(() => {
  return Object.values(templatesStore.templates)
})

const boundAppsByTemplateId = computed<Record<string, NotificationApp[]>>(() => {
  const map: Record<string, NotificationApp[]> = {}
  for (const app of Object.values(appsStore.apps)) {
    const tid = app.templateId
    if (!tid) {
      continue
    }
    if (!map[tid]) {
      map[tid] = []
    }
    map[tid].push(app)
  }
  return map
})

const boundCount = computed(() => {
  return allTemplates.value.filter((t) => (boundAppsByTemplateId.value[t.id]?.length || 0) > 0)
    .length
})

const unboundCount = computed(() => {
  return Math.max(0, allTemplates.value.length - boundCount.value)
})

const filteredTemplates = computed<IMessageTemplate[]>(() => {
  const q = searchQuery.value.trim().toLowerCase()
  return allTemplates.value.filter((tpl) => {
    const boundApps = boundAppsByTemplateId.value[tpl.id] || []
    if (filterMode.value === 'bound' && boundApps.length === 0) {
      return false
    }
    if (filterMode.value === 'unbound' && boundApps.length > 0) {
      return false
    }
    if (!q) {
      return true
    }
    return (
      tpl.name.toLowerCase().includes(q) ||
      tpl.id.toLowerCase().includes(q) ||
      (tpl.title || '').toLowerCase().includes(q) ||
      (tpl.content || '').toLowerCase().includes(q)
    )
  })
})

const renderCardPreview = (rawField: string): string => {
  if (!rawField || !rawField.trim()) {
    return ''
  }
  return templatesStore.previewTemplate(rawField, samplePreviewVars)
}

const getBoundApps = (templateId: string): NotificationApp[] => {
  return boundAppsByTemplateId.value[templateId] || []
}

const loadData = async () => {
  await Promise.allSettled([templatesStore.fetchTemplates(), appsStore.fetchApps()])
}

const openCreateDialog = () => {
  editingTemplate.value = null
  showEditDialog.value = true
}

const openEditTemplate = (template: IMessageTemplate) => {
  editingTemplate.value = template
  showEditDialog.value = true
}

const handleSaveTemplate = async (formData: IMessageTemplate) => {
  try {
    if (editingTemplate.value) {
      await templatesStore.updateTemplate(editingTemplate.value.id, formData)
    } else {
      await templatesStore.createTemplate(formData)
    }
    showEditDialog.value = false
    editingTemplate.value = null
  } catch (err) {
    console.error('保存模板失败:', err)
  }
}

const handleCancelEdit = () => {
  showEditDialog.value = false
  editingTemplate.value = null
}

const copyTemplateId = async (id: string) => {
  const ok = await copyToClipboard(id)
  if (ok) {
    toast.success(`已复制模板 ID: ${id}`)
  } else {
    toast.error('复制失败')
  }
}

const resetFilters = () => {
  searchQuery.value = ''
  filterMode.value = 'all'
}

const shareTemplateJson = async (template: IMessageTemplate) => {
  await templatesStore.shareTemplateToClipboard(template)
}

const downloadJsonFile = (filename: string, payload: unknown) => {
  const jsonText = JSON.stringify(payload, null, 2)
  const blob = new Blob([jsonText], { type: 'application/json;charset=utf-8' })
  const url = URL.createObjectURL(blob)
  const link = document.createElement('a')
  link.href = url
  link.download = filename
  document.body.appendChild(link)
  link.click()
  document.body.removeChild(link)
  URL.revokeObjectURL(url)
}

const exportSingleTemplateFile = (template: IMessageTemplate) => {
  const payload = {
    version: '1.0',
    exportTime: new Date().toISOString(),
    exportType: 'single',
    templates: [template],
  }
  downloadJsonFile(`notify-template-${template.id}.json`, payload)
  toast.success(`已导出模板文件 notify-template-${template.id}.json`)
}

const exportAllTemplatesFile = () => {
  const list = allTemplates.value
  if (list.length === 0) {
    toast.warning('当前没有可导出的模板')
    return
  }
  const dateTag = new Date().toISOString().slice(0, 10).replace(/-/g, '')
  const payload = {
    version: '1.0',
    exportTime: new Date().toISOString(),
    exportType: 'batch',
    templates: list,
  }
  downloadJsonFile(`notify-templates-${dateTag}.json`, payload)
  toast.success(`已导出全部 ${list.length} 个模板`)
}

const copyAllTemplatesJson = async () => {
  const list = allTemplates.value
  if (list.length === 0) {
    toast.warning('当前没有可复制的模板')
    return
  }
  const payload = {
    version: '1.0',
    exportTime: new Date().toISOString(),
    exportType: 'batch',
    templates: list,
  }
  const ok = await copyToClipboard(JSON.stringify(payload, null, 2))
  if (ok) {
    toast.success(`已复制全部 ${list.length} 个模板 JSON 到剪贴板`)
  } else {
    toast.error('复制模板 JSON 失败')
  }
}

const handleDeleteTemplate = async (template: IMessageTemplate) => {
  const boundApps = getBoundApps(template.id)
  const boundNames = boundApps.map((app) => app.name || app.appId).join('、')
  const warningNote =
    boundApps.length > 0
      ? `\n\n注意：该模板当前正被 ${boundApps.length} 个应用（${boundNames}）引用，受关联保护策略限制，解绑前后端将拒绝删除。`
      : ''

  const ok = await confirm({
    title: '删除消息模板',
    message: `确定要删除模板「${template.name}」(${template.id}) 吗？此操作不可撤销。${warningNote}`,
    confirmText: '确认删除',
    cancelText: '取消',
    variant: 'danger',
  })

  if (!ok) {
    return
  }

  try {
    await templatesStore.deleteTemplate(template.id)
  } catch (err) {
    console.error('删除模板被拒绝或失败:', err)
  }
}

const handleImportTemplates = async (data: {
  templates: IMessageTemplate[]
  conflictStrategy: 'skip' | 'overwrite' | 'generate'
}) => {
  try {
    await templatesStore.importTemplates(
      data.templates,
      data.conflictStrategy === 'overwrite',
      data.conflictStrategy === 'generate'
    )
    showImportDialog.value = false
  } catch (err) {
    console.error('批量导入模板失败:', err)
  }
}

onMounted(async () => {
  try {
    await loadData()
  } finally {
    pageLoading.value = false
  }
})
</script>

<template>
  <div class="templates-page">
    <!-- 顶部标题与批量操作栏 -->
    <header class="page-hero">
      <div class="hero-main">
        <div class="hero-title-row">
          <div class="hero-icon-badge" aria-hidden="true">
            <UiIcon name="templates" :size="22" />
          </div>
          <div>
            <h1 class="page-title">消息模板工作台</h1>
            <p class="page-subtitle">
              编排 Go 模板变量、条件分支与过滤器，实时预览多渠道消息卡片渲染效果
            </p>
          </div>
        </div>
        <div class="kpi-strip" aria-label="模板统计概览">
          <span class="kpi-pill">
            <span class="kpi-label">全部模板</span>
            <strong class="kpi-val">{{ allTemplates.length }}</strong>
          </span>
          <span class="kpi-pill">
            <span class="kpi-label">已关联应用</span>
            <strong class="kpi-val kpi-val--accent">{{ boundCount }}</strong>
          </span>
          <span class="kpi-pill">
            <span class="kpi-label">独立空闲</span>
            <strong class="kpi-val">{{ unboundCount }}</strong>
          </span>
        </div>
      </div>

      <div class="hero-actions">
        <UiButton
          variant="secondary"
          size="md"
          icon="upload"
          @click="showImportDialog = true"
        >
          导入模板
        </UiButton>
        <UiButton
          v-if="allTemplates.length > 0"
          variant="secondary"
          size="md"
          icon="download"
          title="导出全部模板为 JSON 文件"
          @click="exportAllTemplatesFile"
        >
          批量导出
        </UiButton>
        <UiButton
          v-if="allTemplates.length > 0"
          variant="ghost"
          size="md"
          icon="copy"
          title="复制全部模板 JSON 到剪贴板"
          aria-label="复制全部模板 JSON"
          @click="copyAllTemplatesJson"
        >
          复制全部
        </UiButton>
        <UiButton variant="primary" size="md" icon="plus" @click="openCreateDialog">
          新建模板
        </UiButton>
      </div>
    </header>

    <!-- 搜索与筛选工具栏 -->
    <section v-if="!pageLoading && allTemplates.length > 0" class="toolbar-card">
      <div class="search-box">
        <UiInput
          v-model="searchQuery"
          icon="search"
          clearable
          placeholder="搜索模板名称、ID 或模板内容语法..."
          aria-label="搜索模板"
        />
      </div>
      <div class="filter-tabs" role="tablist" aria-label="模板关联状态筛选">
        <button
          type="button"
          role="tab"
          class="filter-pill"
          :class="{ 'is-active': filterMode === 'all' }"
          :aria-selected="filterMode === 'all'"
          @click="filterMode = 'all'"
        >
          <span>全部</span>
          <span class="pill-count">{{ allTemplates.length }}</span>
        </button>
        <button
          type="button"
          role="tab"
          class="filter-pill"
          :class="{ 'is-active': filterMode === 'bound' }"
          :aria-selected="filterMode === 'bound'"
          @click="filterMode = 'bound'"
        >
          <span>已绑定应用</span>
          <span class="pill-count">{{ boundCount }}</span>
        </button>
        <button
          type="button"
          role="tab"
          class="filter-pill"
          :class="{ 'is-active': filterMode === 'unbound' }"
          :aria-selected="filterMode === 'unbound'"
          @click="filterMode = 'unbound'"
        >
          <span>未绑定</span>
          <span class="pill-count">{{ unboundCount }}</span>
        </button>
      </div>
    </section>

    <!-- 骨架屏加载态 -->
    <div v-if="pageLoading" class="templates-grid" aria-busy="true">
      <UiCard v-for="idx in 6" :key="idx" padding="md">
        <UiSkeleton height="24px" width="55%" />
        <div style="margin-top: 10px">
          <UiSkeleton height="16px" width="35%" />
        </div>
        <div style="margin-top: 16px">
          <UiSkeleton height="96px" width="100%" />
        </div>
        <div style="margin-top: 14px">
          <UiSkeleton height="36px" width="100%" />
        </div>
      </UiCard>
    </div>

    <!-- 模板卡片网格 -->
    <div v-else-if="filteredTemplates.length > 0" class="templates-grid">
      <UiCard
        v-for="tpl in filteredTemplates"
        :key="tpl.id"
        padding="md"
        class="tpl-card"
      >
        <div class="tpl-card-inner">
          <!-- 卡片头部 -->
          <div class="tpl-head">
            <div class="tpl-title-group">
              <h2 class="tpl-name">{{ tpl.name }}</h2>
              <div class="tpl-id-row">
                <code class="tpl-id">{{ tpl.id }}</code>
                <button
                  type="button"
                  class="id-copy-btn"
                  :aria-label="`复制模板 ID ${tpl.id}`"
                  title="复制模板 ID"
                  @click="copyTemplateId(tpl.id)"
                >
                  <UiIcon name="copy" :size="14" />
                </button>
              </div>
            </div>
            <UiBadge
              :variant="getBoundApps(tpl.id).length > 0 ? 'primary' : 'neutral'"
              :dot="getBoundApps(tpl.id).length > 0"
              size="sm"
            >
              {{
                getBoundApps(tpl.id).length > 0
                  ? `关联 ${getBoundApps(tpl.id).length} 个应用`
                  : '未关联'
              }}
            </UiBadge>
          </div>

          <!-- 实时迷你渲染预览 -->
          <div class="mini-preview-box">
            <div class="mini-preview-header">
              <span class="mini-preview-tag">
                <UiIcon name="eye" :size="13" />
                <span>实时渲染快照</span>
              </span>
              <div class="field-flags">
                <span v-if="tpl.url" class="field-flag" title="已配置跳转链接">URL</span>
                <span v-if="tpl.image" class="field-flag" title="已配置封面图片">IMG</span>
                <span v-if="tpl.targets" class="field-flag" title="已配置投递目标">TARGET</span>
              </div>
            </div>
            <div class="mini-preview-title">
              {{ renderCardPreview(tpl.title) || '（空标题）' }}
            </div>
            <div class="mini-preview-content">
              {{ renderCardPreview(tpl.content) || '（空内容）' }}
            </div>
            <div class="mini-syntax-row">
              <code class="syntax-snippet">{{ tpl.content || defaultSyntaxFallback }}</code>
            </div>
          </div>

          <!-- 绑定应用徽章与保护标识 -->
          <div class="bound-apps-section">
            <span class="bound-section-label">绑定应用：</span>
            <div v-if="getBoundApps(tpl.id).length > 0" class="bound-badges">
              <UiBadge
                v-for="app in getBoundApps(tpl.id)"
                :key="app.appId"
                variant="info"
                size="sm"
              >
                {{ app.name || app.appId }}
              </UiBadge>
            </div>
            <span v-else class="unbound-hint">暂未绑定通知应用</span>
          </div>

          <!-- 操作按钮区 -->
          <div class="tpl-actions">
            <UiButton
              variant="tonal"
              size="sm"
              icon="edit"
              @click="openEditTemplate(tpl)"
            >
              编辑 / 预览
            </UiButton>
            <div class="tpl-secondary-actions">
              <UiButton
                variant="ghost"
                size="sm"
                icon="share"
                title="复制分享 JSON"
                :aria-label="`分享复制模板 ${tpl.name}`"
                @click="shareTemplateJson(tpl)"
              >
                分享
              </UiButton>
              <UiButton
                variant="ghost"
                size="sm"
                icon="download"
                title="导出模板 JSON 文件"
                :aria-label="`导出模板 ${tpl.name} 文件`"
                @click="exportSingleTemplateFile(tpl)"
              >
                导出
              </UiButton>
              <UiButton
                variant="ghost"
                size="sm"
                icon="trash"
                :title="
                  getBoundApps(tpl.id).length > 0
                    ? '该模板已绑定应用，受删除保护'
                    : '删除模板'
                "
                :aria-label="`删除模板 ${tpl.name}`"
                @click="handleDeleteTemplate(tpl)"
              />
            </div>
          </div>
        </div>
      </UiCard>
    </div>

    <!-- 搜索无匹配状态 -->
    <UiCard v-else-if="allTemplates.length > 0" padding="lg">
      <UiEmptyState
        icon="search"
        title="未找到匹配的模板"
        description="请尝试调整搜索关键词或切换关联状态筛选条件"
      >
        <template #action>
          <UiButton
            variant="secondary"
            icon="refresh"
            @click="resetFilters"
          >
            重置筛选条件
          </UiButton>
        </template>
      </UiEmptyState>
    </UiCard>

    <!-- 初始空状态 -->
    <UiCard v-else padding="lg">
      <UiEmptyState
        icon="templates"
        title="暂无消息模板"
        description="创建您的第一个消息模板，使用 Go 模板语法统一编排多渠道推送排版，或直接导入已有 JSON 模板。"
      >
        <template #action>
          <div class="empty-actions">
            <UiButton variant="secondary" icon="upload" @click="showImportDialog = true">
              导入 JSON 模板
            </UiButton>
            <UiButton variant="primary" icon="plus" @click="openCreateDialog">
              新建消息模板
            </UiButton>
          </div>
        </template>
      </UiEmptyState>
    </UiCard>

    <!-- 新建/编辑实时工作台弹窗 -->
    <TemplateEditDialog
      v-model="showEditDialog"
      :editing-template="editingTemplate"
      :existing-ids="Object.keys(templatesStore.templates)"
      :loading="templatesStore.loading"
      @save="handleSaveTemplate"
      @cancel="handleCancelEdit"
    />

    <!-- 导入模板弹窗 -->
    <TemplateImportDialog
      v-model="showImportDialog"
      :existing-templates="templatesStore.templates"
      :loading="templatesStore.loading"
      @import="handleImportTemplates"
      @cancel="showImportDialog = false"
    />
  </div>
</template>

<style scoped>
.templates-page {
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

.kpi-val--accent {
  color: var(--accent-primary);
}

.hero-actions {
  display: flex;
  flex-wrap: wrap;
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

.templates-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(min(100%, 340px), 1fr));
  gap: 16px;
  width: 100%;
  min-width: 0;
}

.tpl-card {
  height: 100%;
  min-width: 0;
}

.tpl-card-inner {
  display: flex;
  flex-direction: column;
  gap: 14px;
  height: 100%;
  min-width: 0;
}

.tpl-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 10px;
  min-width: 0;
}

.tpl-title-group {
  min-width: 0;
  flex: 1;
}

.tpl-name {
  margin: 0;
  font-size: 1.0625rem;
  font-weight: 600;
  line-height: 1.35;
  color: var(--text-primary);
  overflow-wrap: anywhere;
}

.tpl-id-row {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  margin-top: 4px;
  max-width: 100%;
}

.tpl-id {
  font-family: var(--font-mono);
  font-size: 0.75rem;
  padding: 2px 7px;
  border-radius: var(--radius-sm, 8px);
  background: var(--bg-subtle);
  color: var(--text-secondary);
  overflow-wrap: anywhere;
}

.id-copy-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-width: 32px;
  min-height: 32px;
  padding: 4px;
  border: 0;
  border-radius: var(--radius-sm, 8px);
  background: transparent;
  color: var(--text-muted);
  cursor: pointer;
}

.id-copy-btn:hover {
  background: var(--bg-hover);
  color: var(--text-primary);
}

.mini-preview-box {
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding: 12px;
  border-radius: var(--radius-md, 12px);
  background: var(--bg-subtle);
  border: 1px solid var(--border-subtle);
  min-width: 0;
}

.mini-preview-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  flex-wrap: wrap;
}

.mini-preview-tag {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  font-size: 0.75rem;
  font-weight: 500;
  color: var(--text-muted);
}

.field-flags {
  display: inline-flex;
  flex-wrap: wrap;
  gap: 4px;
}

.field-flag {
  font-family: var(--font-mono);
  font-size: 0.6875rem;
  font-weight: 600;
  padding: 1px 6px;
  border-radius: 6px;
  background: var(--bg-surface);
  border: 1px solid var(--border-subtle);
  color: var(--text-secondary);
}

.mini-preview-title {
  font-size: 0.9375rem;
  font-weight: 600;
  color: var(--text-primary);
  line-height: 1.4;
  display: -webkit-box;
  -webkit-line-clamp: 1;
  -webkit-box-orient: vertical;
  overflow: hidden;
  overflow-wrap: anywhere;
}

.mini-preview-content {
  font-size: 0.8125rem;
  color: var(--text-secondary);
  line-height: 1.5;
  white-space: pre-wrap;
  display: -webkit-box;
  -webkit-line-clamp: 3;
  -webkit-box-orient: vertical;
  overflow: hidden;
  overflow-wrap: anywhere;
}

.mini-syntax-row {
  padding-top: 6px;
  border-top: 1px dashed var(--border-subtle);
  min-width: 0;
}

.syntax-snippet {
  display: block;
  font-family: var(--font-mono);
  font-size: 0.75rem;
  color: var(--text-muted);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.bound-apps-section {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
  margin-top: auto;
  padding-top: 4px;
  min-width: 0;
}

.bound-section-label {
  font-size: 0.75rem;
  color: var(--text-muted);
  flex-shrink: 0;
}

.bound-badges {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  min-width: 0;
}

.unbound-hint {
  font-size: 0.75rem;
  color: var(--text-muted);
}

.tpl-actions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding-top: 10px;
  border-top: 1px solid var(--border-subtle);
}

.tpl-secondary-actions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}

.empty-actions {
  display: flex;
  flex-wrap: wrap;
  justify-content: center;
  gap: 10px;
}

@media (max-width: 640px) {
  .hero-actions {
    width: 100%;
  }

  .hero-actions :deep(button) {
    flex: 1 1 calc(50% - 6px);
  }

  .id-copy-btn {
    min-width: 44px;
    min-height: 44px;
  }

  .tpl-actions :deep(button) {
    min-height: 44px;
  }
}

@media (prefers-reduced-motion: reduce) {
  .filter-pill {
    transition: none;
  }
}
</style>
