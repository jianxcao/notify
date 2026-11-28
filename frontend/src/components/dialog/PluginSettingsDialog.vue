<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { usePluginsStore, type PluginInfo, type UIConfig } from '@/store/plugins'
import { useToastNotify } from '@/store/ui'
import { deepClone } from '@/common/utils'
import FormRender from '@/components/FormRender.vue'
import {
  UiBadge,
  UiButton,
  UiCodeBlock,
  UiEmptyState,
  UiIcon,
  UiInput,
  UiModal,
  UiSwitch,
  UiTextarea,
} from '@/components/ui'

interface Props {
  modelValue: boolean
  plugin: PluginInfo | null
  initialTab?: 'settings' | 'sandbox'
}

const props = withDefaults(defineProps<Props>(), {
  initialTab: 'settings',
})

const emit = defineEmits<{
  (e: 'update:modelValue', value: boolean): void
  (e: 'saved', settings: Record<string, any>): void
}>()

const pluginsStore = usePluginsStore()
const toast = useToastNotify()

const isOpen = computed({
  get: () => props.modelValue,
  set: (v: boolean) => emit('update:modelValue', v),
})

const activeTab = ref<'settings' | 'sandbox'>('settings')
const smartEditMode = ref<'form' | 'json'>('form')

const editableSettings = ref<Record<string, any>>({})
const baselineSettingsJson = ref('{}')
const complexDrafts = reactive<Record<string, string>>({})
const complexErrors = reactive<Record<string, string>>({})
const rawSettingsJson = ref('{}')
const rawSettingsError = ref('')
const saving = ref(false)

// 沙盒测试状态
const defaultSandboxSample = {
  title: '测试标题',
  content: '测试内容',
  level: 'info',
}
const sandboxInputText = ref('')
const sandboxInputError = ref('')
const testing = ref(false)
const sandboxError = ref('')
const sandboxOutput = ref<Record<string, any> | null>(null)
const coverImageLoaded = ref(false)
const coverImageBroken = ref(false)

const isEmbyPlugin = computed(() => {
  if (!props.plugin) {
    return false
  }
  return (
    props.plugin.id.toLowerCase() === 'emby' ||
    props.plugin.name.toLowerCase().includes('emby')
  )
})

const hasUiSchema = computed(() => {
  return Boolean(props.plugin?.ui && typeof props.plugin.ui === 'object')
})

const smartFieldEntries = computed(() => {
  const obj = editableSettings.value || {}
  return Object.keys(obj).map((key) => {
    const val = obj[key]
    let kind: 'boolean' | 'number' | 'complex' | 'string' = 'string'
    if (typeof val === 'boolean') {
      kind = 'boolean'
    } else if (typeof val === 'number') {
      kind = 'number'
    } else if (val !== null && typeof val === 'object') {
      kind = 'complex'
    }
    return {
      key,
      kind,
      value: val,
    }
  })
})

const isSettingsDirty = computed(() => {
  try {
    return JSON.stringify(editableSettings.value) !== baselineSettingsJson.value
  } catch {
    return false
  }
})

const buildDefaultTestJson = (plugin: PluginInfo | null): string => {
  const seed =
    plugin?.test_data && typeof plugin.test_data === 'object'
      ? plugin.test_data
      : defaultSandboxSample
  return JSON.stringify(seed, null, 2)
}

const syncComplexDraftsFromSettings = (settingsObj: Record<string, any>) => {
  for (const key of Object.keys(complexDrafts)) {
    delete complexDrafts[key]
  }
  for (const key of Object.keys(complexErrors)) {
    delete complexErrors[key]
  }
  for (const [key, val] of Object.entries(settingsObj)) {
    if (val !== null && typeof val === 'object') {
      complexDrafts[key] = JSON.stringify(val, null, 2)
    }
  }
}

const initModalState = async () => {
  activeTab.value = props.initialTab || 'settings'
  smartEditMode.value = 'form'
  rawSettingsError.value = ''
  sandboxInputError.value = ''
  sandboxError.value = ''
  sandboxOutput.value = null
  coverImageLoaded.value = false
  coverImageBroken.value = false

  if (!props.plugin) {
    editableSettings.value = {}
    baselineSettingsJson.value = '{}'
    rawSettingsJson.value = '{}'
    sandboxInputText.value = JSON.stringify(defaultSandboxSample, null, 2)
    return
  }

  // 先使用当前缓存初始化，确保零延迟渲染，同时拉取最新单插件详情
  const cloned = deepClone(props.plugin.settings || {})
  editableSettings.value = cloned
  baselineSettingsJson.value = JSON.stringify(cloned)
  rawSettingsJson.value = JSON.stringify(cloned, null, 2)
  syncComplexDraftsFromSettings(cloned)
  sandboxInputText.value = buildDefaultTestJson(props.plugin)

  try {
    await pluginsStore.fetchOne(props.plugin.id)
    const refreshed = pluginsStore.getById(props.plugin.id)
    if (refreshed) {
      const freshClone = deepClone(refreshed.settings || {})
      editableSettings.value = freshClone
      baselineSettingsJson.value = JSON.stringify(freshClone)
      rawSettingsJson.value = JSON.stringify(freshClone, null, 2)
      syncComplexDraftsFromSettings(freshClone)
      if (!sandboxOutput.value) {
        sandboxInputText.value = buildDefaultTestJson(refreshed)
      }
    }
  } catch {
    // Keep local settings if fetchOne fails
  }
}

watch(
  [() => props.modelValue, () => props.plugin?.id],
  ([visible]) => {
    if (visible) {
      void initModalState()
    }
  },
  { immediate: true }
)

watch(
  () => props.initialTab,
  (tab) => {
    if (props.modelValue && tab) {
      activeTab.value = tab
    }
  }
)

const formatKeyTitle = (key: string): string => {
  const friendlyMap: Record<string, string> = {
    prefix: '标题前缀 (prefix)',
    debug: '调试日志模式 (debug)',
    add_timestamp: '附加时间戳 (add_timestamp)',
    default_image: '默认封面图片 (default_image)',
    targets: '投递目标列表 (targets)',
  }
  if (friendlyMap[key]) {
    return friendlyMap[key]
  }
  return key
}

const updateSmartNumber = (key: string, val: string | number | null) => {
  if (val === '' || val === null) {
    editableSettings.value[key] = 0
    return
  }
  const num = Number(val)
  editableSettings.value[key] = Number.isNaN(num) ? 0 : num
}

const updateSmartComplex = (key: string, val: string | null) => {
  const raw = val ?? ''
  complexDrafts[key] = raw
  try {
    const parsed = JSON.parse(raw)
    editableSettings.value[key] = parsed
    complexErrors[key] = ''
  } catch (err: any) {
    complexErrors[key] = `JSON 格式错误：${err?.message || '请检查语法'}`
  }
}

const switchSmartMode = (mode: 'form' | 'json') => {
  if (mode === smartEditMode.value) {
    return
  }
  if (mode === 'json') {
    rawSettingsJson.value = JSON.stringify(editableSettings.value, null, 2)
    rawSettingsError.value = ''
    smartEditMode.value = 'json'
  } else {
    if (rawSettingsError.value) {
      toast.warning('请先修正 JSON 语法错误再切换回表单模式')
      return
    }
    smartEditMode.value = 'form'
  }
}

const handleRawSettingsInput = (val: string | null) => {
  const raw = val ?? ''
  rawSettingsJson.value = raw
  try {
    const parsed = JSON.parse(raw)
    if (!parsed || typeof parsed !== 'object' || Array.isArray(parsed)) {
      rawSettingsError.value = '配置根节点必须是 JSON 对象 {}'
      return
    }
    editableSettings.value = parsed
    syncComplexDraftsFromSettings(parsed)
    rawSettingsError.value = ''
  } catch (err: any) {
    rawSettingsError.value = `JSON 语法错误：${err?.message || '格式无效'}`
  }
}

const validateSettingsBeforeSave = (): boolean => {
  if (!hasUiSchema.value && smartEditMode.value === 'json' && rawSettingsError.value) {
    toast.error(rawSettingsError.value)
    return false
  }
  for (const [key, errMsg] of Object.entries(complexErrors)) {
    if (errMsg) {
      toast.error(`字段 ${key} 存在格式错误：${errMsg}`)
      return false
    }
  }
  return true
}

const persistSettings = async (closeAfterSave: boolean): Promise<boolean> => {
  if (!props.plugin) {
    return false
  }
  if (!validateSettingsBeforeSave()) {
    return false
  }
  saving.value = true
  try {
    const payload = deepClone(editableSettings.value)
    const res = await pluginsStore.updateSettings(props.plugin.id, payload)
    if (res && res.code === 0) {
      baselineSettingsJson.value = JSON.stringify(payload)
      emit('saved', payload)
      if (closeAfterSave) {
        isOpen.value = false
      }
      return true
    }
    return false
  } catch (err) {
    console.error('保存插件配置失败:', err)
    return false
  } finally {
    saving.value = false
  }
}

const handleSandboxInputChange = (val: string | null) => {
  const raw = val ?? ''
  sandboxInputText.value = raw
  if (!raw.trim()) {
    sandboxInputError.value = '请输入 JSON 格式的测试负载'
    return
  }
  try {
    const parsed = JSON.parse(raw)
    if (!parsed || typeof parsed !== 'object' || Array.isArray(parsed)) {
      sandboxInputError.value = '测试负载必须是 JSON 对象（如 {"title": "..."}）'
      return
    }
    sandboxInputError.value = ''
  } catch (err: any) {
    sandboxInputError.value = `JSON 解析错误：${err?.message || '语法无效'}`
  }
}

const resetSandboxInput = () => {
  sandboxInputText.value = buildDefaultTestJson(props.plugin)
  sandboxInputError.value = ''
  sandboxError.value = ''
}

const formatSandboxInput = () => {
  try {
    const parsed = JSON.parse(sandboxInputText.value)
    sandboxInputText.value = JSON.stringify(parsed, null, 2)
    sandboxInputError.value = ''
  } catch (err: any) {
    sandboxInputError.value = `无法格式化：${err?.message || 'JSON 语法无效'}`
  }
}

const runSandboxTest = async (saveFirst = false) => {
  if (!props.plugin) {
    return
  }
  if (saveFirst) {
    const savedOk = await persistSettings(false)
    if (!savedOk) {
      return
    }
  }

  let parsedInput: Record<string, any>
  try {
    parsedInput = JSON.parse(sandboxInputText.value)
    if (!parsedInput || typeof parsedInput !== 'object' || Array.isArray(parsedInput)) {
      sandboxInputError.value = '测试输入必须为 JSON 对象'
      return
    }
    sandboxInputError.value = ''
  } catch (err: any) {
    sandboxInputError.value = `JSON 解析错误：${err?.message || '语法无效'}`
    return
  }

  testing.value = true
  sandboxError.value = ''
  coverImageLoaded.value = false
  coverImageBroken.value = false

  try {
    const res = await pluginsStore.testPlugin(props.plugin.id, parsedInput)
    if (res && res.code === 0 && res.data) {
      const out = res.data.output ?? res.data
      sandboxOutput.value = out
      toast.success('插件沙盒测试执行成功')
    } else {
      sandboxOutput.value = null
      sandboxError.value = res?.msg || '插件测试返回异常'
      toast.error(sandboxError.value)
    }
  } catch (err: any) {
    sandboxOutput.value = null
    sandboxError.value =
      err?.response?.data?.msg || err?.message || '请求插件测试接口失败'
    toast.error(sandboxError.value)
  } finally {
    testing.value = false
  }
}

const outputIsNotify = computed<boolean>(() => {
  if (!sandboxOutput.value) {
    return false
  }
  if (typeof sandboxOutput.value.isNotify === 'boolean') {
    return sandboxOutput.value.isNotify
  }
  if (typeof sandboxOutput.value.is_notify === 'boolean') {
    return sandboxOutput.value.is_notify
  }
  return true
})

const outputTargets = computed<string[]>(() => {
  if (!sandboxOutput.value) {
    return []
  }
  const raw = sandboxOutput.value.targets
  if (Array.isArray(raw)) {
    return raw.map((item) => String(item)).filter(Boolean)
  }
  if (typeof raw === 'string' && raw.trim()) {
    return raw
      .split(',')
      .map((s) => s.trim())
      .filter(Boolean)
  }
  return []
})

const formattedOutputJson = computed(() => {
  if (!sandboxOutput.value) {
    return ''
  }
  return JSON.stringify(sandboxOutput.value, null, 2)
})

const handleCoverImageLoad = () => {
  coverImageLoaded.value = true
  coverImageBroken.value = false
}

const handleCoverImageError = () => {
  coverImageBroken.value = true
  coverImageLoaded.value = false
}

watch(
  () => sandboxOutput.value?.image,
  () => {
    coverImageLoaded.value = false
    coverImageBroken.value = false
  }
)
</script>

<template>
  <UiModal
    v-model="isOpen"
    :title="plugin ? `${plugin.name} · 插件工作台` : '插件工作台'"
    :subtitle="
      plugin
        ? `ID: ${plugin.id} · v${plugin.version} · ${plugin.description || '配置插件运行参数或使用测试负载验证转换结果'}`
        : ''
    "
    size="xl"
  >
    <div v-if="plugin" class="plugin-workbench">
      <!-- 顶部双模态切换栏 -->
      <div class="workbench-tabs-bar">
        <div class="workbench-tabs" role="tablist" aria-label="插件配置与沙盒测试切换">
          <button
            type="button"
            role="tab"
            class="wb-tab"
            :class="{ 'is-active': activeTab === 'settings' }"
            :aria-selected="activeTab === 'settings'"
            @click="activeTab = 'settings'"
          >
            <UiIcon name="sliders" :size="16" />
            <span>插件配置</span>
            <span v-if="isSettingsDirty" class="dirty-dot" title="有未保存的修改" />
          </button>
          <button
            type="button"
            role="tab"
            class="wb-tab"
            :class="{ 'is-active': activeTab === 'sandbox' }"
            :aria-selected="activeTab === 'sandbox'"
            @click="activeTab = 'sandbox'"
          >
            <UiIcon name="play" :size="16" />
            <span>沙盒测试</span>
          </button>
        </div>

        <div class="workbench-plugin-pill">
          <UiIcon :name="isEmbyPlugin ? 'brand-emby' : 'plugins'" :size="16" />
          <span>{{ plugin.name }}</span>
          <UiBadge :variant="plugin.enabled ? 'success' : 'neutral'" size="sm">
            {{ plugin.enabled ? '已启用' : '已停用' }}
          </UiBadge>
        </div>
      </div>

      <!-- Tab 1: 插件参数配置 -->
      <section v-show="activeTab === 'settings'" class="tab-panel">
        <!-- 情况 A: 插件定义了动态 UI Schema (如内置 Emby 插件) -->
        <div v-if="hasUiSchema" class="schema-form-panel">
          <FormRender
            :config="(plugin.ui as UIConfig)"
            :model="editableSettings"
          />
        </div>

        <!-- 情况 B: 插件未定义 UI Schema (如 Demo 插件) -> 智能类型推断配置表单 + JSON 源码模式 -->
        <div v-else class="smart-form-panel">
          <div class="smart-panel-head">
            <div class="smart-head-info">
              <UiIcon name="bolt" :size="16" />
              <span>
                该插件未声明自定义 UI 描述文件，已根据参数结构自动生成可视化配置表单
              </span>
            </div>
            <div class="smart-mode-switch">
              <button
                type="button"
                class="mini-mode-btn"
                :class="{ 'is-active': smartEditMode === 'form' }"
                @click="switchSmartMode('form')"
              >
                智能表单
              </button>
              <button
                type="button"
                class="mini-mode-btn"
                :class="{ 'is-active': smartEditMode === 'json' }"
                @click="switchSmartMode('json')"
              >
                JSON 源码
              </button>
            </div>
          </div>

          <div v-if="smartEditMode === 'form'" class="smart-fields-grid">
            <template v-if="smartFieldEntries.length > 0">
              <div
                v-for="field in smartFieldEntries"
                :key="field.key"
                class="smart-field-item"
                :class="{ 'is-full': field.kind === 'complex' }"
              >
                <!-- Boolean -> UiSwitch -->
                <div v-if="field.kind === 'boolean'" class="smart-switch-tile">
                  <UiSwitch
                    v-model="editableSettings[field.key]"
                    :label="formatKeyTitle(field.key)"
                    :description="`布尔开关 · 字段键名: ${field.key}`"
                  />
                </div>

                <!-- Number -> UiInput number -->
                <UiInput
                  v-else-if="field.kind === 'number'"
                  :model-value="editableSettings[field.key]"
                  :label="formatKeyTitle(field.key)"
                  type="number"
                  monospace
                  @update:model-value="(v) => updateSmartNumber(field.key, v)"
                />

                <!-- Array / Object -> Monospace JSON UiTextarea -->
                <UiTextarea
                  v-else-if="field.kind === 'complex'"
                  :model-value="complexDrafts[field.key]"
                  :label="`${formatKeyTitle(field.key)} (JSON 数组/对象)`"
                  :rows="4"
                  :error="complexErrors[field.key]"
                  monospace
                  @update:model-value="(v) => updateSmartComplex(field.key, v)"
                />

                <!-- String -> UiInput -->
                <UiInput
                  v-else
                  v-model="editableSettings[field.key]"
                  :label="formatKeyTitle(field.key)"
                  :placeholder="`输入 ${field.key}...`"
                  clearable
                />
              </div>
            </template>

            <div v-else class="smart-empty-wrap">
              <UiEmptyState
                icon="sliders"
                title="当前插件无预设配置项"
                description="您可以切换到「JSON 源码」模式添加自定义键值对参数"
              />
            </div>
          </div>

          <div v-else class="smart-json-editor">
            <UiTextarea
              :model-value="rawSettingsJson"
              label="插件配置 JSON (settings)"
              :rows="10"
              :error="rawSettingsError"
              monospace
              copyable
              @update:model-value="handleRawSettingsInput"
            />
          </div>
        </div>
      </section>

      <!-- Tab 2: 沙盒调试测试 (POST /api/v1/admin/plugins/:id/test) -->
      <section v-show="activeTab === 'sandbox'" class="tab-panel">
        <!-- 未保存修改提示条 -->
        <div v-if="isSettingsDirty" class="unsaved-notice">
          <div class="unsaved-text">
            <UiIcon name="warning" :size="16" />
            <span>检测到「插件配置」中有未保存的参数改动，后端沙盒使用已保存的配置执行。</span>
          </div>
          <UiButton
            variant="tonal"
            size="sm"
            icon="check"
            :loading="saving || testing"
            @click="runSandboxTest(true)"
          >
            保存配置并测试
          </UiButton>
        </div>

        <div class="sandbox-split">
          <!-- 左栏：输入负载 JSON -->
          <div class="sandbox-col">
            <div class="sandbox-col-head">
              <span class="col-title">
                <UiIcon name="code" :size="15" />
                <span>模拟输入负载 (input JSON)</span>
              </span>
              <div class="col-tools">
                <button type="button" class="tool-link" @click="formatSandboxInput">
                  格式化
                </button>
                <button type="button" class="tool-link" @click="resetSandboxInput">
                  重置默认数据
                </button>
              </div>
            </div>

            <UiTextarea
              :model-value="sandboxInputText"
              label="Webhook / 原始请求 JSON"
              :rows="13"
              :error="sandboxInputError"
              monospace
              @update:model-value="handleSandboxInputChange"
            />

            <UiButton
              variant="primary"
              icon="play"
              block
              :loading="testing"
              @click="runSandboxTest(false)"
            >
              运行插件测试
            </UiButton>
          </div>

          <!-- 右栏：转换输出预览 + JSON 代码块 -->
          <div class="sandbox-col">
            <div class="sandbox-col-head">
              <span class="col-title">
                <UiIcon name="eye" :size="15" />
                <span>插件处理输出 (output)</span>
              </span>
              <UiBadge
                v-if="sandboxOutput"
                :variant="outputIsNotify ? 'success' : 'warning'"
                dot
                size="sm"
              >
                {{ outputIsNotify ? '触发通知 (isNotify: true)' : '静默跳过 (isNotify: false)' }}
              </UiBadge>
            </div>

            <div v-if="sandboxError" class="sandbox-error-card" role="alert">
              <UiIcon name="error" :size="18" />
              <span>{{ sandboxError }}</span>
            </div>

            <template v-else-if="sandboxOutput">
              <!-- 可视化结果卡片 -->
              <article class="output-preview-card">
                <div class="output-meta-row">
                  <span class="output-plugin-tag">
                    Plugin: <code>{{ sandboxOutput.meta?.pluginId || plugin.id }}</code>
                  </span>
                  <span v-if="sandboxOutput.meta?.processedAt" class="output-time">
                    {{ sandboxOutput.meta.processedAt }}
                  </span>
                </div>

                <div
                  v-if="sandboxOutput.image && !coverImageBroken"
                  v-show="coverImageLoaded"
                  class="output-image-frame"
                >
                  <img
                    :src="sandboxOutput.image"
                    alt="插件输出图片预览"
                    class="output-image"
                    @load="handleCoverImageLoad"
                    @error="handleCoverImageError"
                  />
                </div>
                <div
                  v-if="sandboxOutput.image && (!coverImageLoaded || coverImageBroken)"
                  class="output-url-chip"
                >
                  <UiIcon name="image" :size="14" />
                  <span>图片地址：{{ sandboxOutput.image }}</span>
                </div>

                <h3 class="output-title">
                  {{ sandboxOutput.title || '（无标题输出）' }}
                </h3>

                <div class="output-content">
                  {{ sandboxOutput.content || '（无正文输出）' }}
                </div>

                <div v-if="sandboxOutput.url" class="output-url-chip">
                  <UiIcon name="external-link" :size="14" />
                  <span>跳转链接：{{ sandboxOutput.url }}</span>
                </div>

                <div v-if="outputTargets.length > 0" class="output-targets">
                  <span class="targets-label">目标覆盖：</span>
                  <UiBadge
                    v-for="t in outputTargets"
                    :key="t"
                    variant="info"
                    size="sm"
                  >
                    {{ t }}
                  </UiBadge>
                </div>
              </article>

              <!-- 原始输出 JSON 代码块 -->
              <UiCodeBlock
                :code="formattedOutputJson"
                language="json"
                label="标准 Output JSON"
                max-height="240px"
              />
            </template>

            <div v-else class="sandbox-placeholder">
              <UiEmptyState
                icon="terminal"
                title="等待执行沙盒测试"
                description="点击左侧「运行插件测试」按钮，调用 POST /api/v1/admin/plugins/:id/test 实时验证数据解析效果"
              />
            </div>
          </div>
        </div>
      </section>
    </div>

    <template #footer>
      <div class="modal-footer-bar">
        <UiButton variant="secondary" @click="isOpen = false">关闭</UiButton>
        <UiButton
          v-if="activeTab === 'settings'"
          variant="primary"
          icon="check"
          :loading="saving"
          @click="persistSettings(true)"
        >
          保存配置
        </UiButton>
        <UiButton
          v-else
          variant="primary"
          icon="play"
          :loading="testing"
          @click="runSandboxTest(false)"
        >
          运行插件测试
        </UiButton>
      </div>
    </template>
  </UiModal>
</template>

<style scoped>
.plugin-workbench {
  display: flex;
  flex-direction: column;
  gap: 16px;
  min-width: 0;
}

.workbench-tabs-bar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding-bottom: 12px;
  border-bottom: 1px solid var(--border-subtle);
}

.workbench-tabs {
  display: inline-flex;
  gap: 6px;
  padding: 4px;
  border-radius: var(--radius-md, 12px);
  background: var(--bg-subtle);
  border: 1px solid var(--border-subtle);
}

.wb-tab {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  min-height: 40px;
  padding: 0 14px;
  border: 0;
  border-radius: var(--radius-sm, 8px);
  background: transparent;
  color: var(--text-secondary);
  font-size: 0.875rem;
  font-weight: 600;
  cursor: pointer;
  transition: background-color 0.15s ease, color 0.15s ease;
}

.wb-tab.is-active {
  background: var(--bg-surface);
  color: var(--accent-primary);
  box-shadow: 0 1px 4px rgba(0, 0, 0, 0.08);
}

.dirty-dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: var(--color-warning);
}

.workbench-plugin-pill {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  font-size: 0.8125rem;
  font-weight: 500;
  color: var(--text-secondary);
}

.tab-panel {
  min-width: 0;
}

.schema-form-panel {
  min-width: 0;
}

.smart-form-panel {
  display: flex;
  flex-direction: column;
  gap: 14px;
  min-width: 0;
}

.smart-panel-head {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding: 10px 14px;
  border-radius: var(--radius-md, 12px);
  background: var(--color-info-soft);
  border: 1px solid var(--border-subtle);
}

.smart-head-info {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  font-size: 0.8125rem;
  color: var(--text-primary);
  min-width: 0;
  flex: 1 1 240px;
}

.smart-mode-switch {
  display: inline-flex;
  gap: 6px;
}

.mini-mode-btn {
  min-height: 32px;
  padding: 4px 10px;
  border-radius: 999px;
  border: 1px solid var(--border-default);
  background: var(--bg-surface);
  color: var(--text-secondary);
  font-size: 0.75rem;
  font-weight: 600;
  cursor: pointer;
}

.mini-mode-btn.is-active {
  border-color: var(--accent-primary);
  background: var(--accent-primary-soft);
  color: var(--accent-primary);
}

.smart-fields-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 14px;
  min-width: 0;
}

.smart-field-item {
  min-width: 0;
}

.smart-field-item.is-full,
.smart-empty-wrap {
  grid-column: 1 / -1;
}

.smart-switch-tile {
  display: flex;
  align-items: center;
  min-height: 56px;
  padding: 10px 14px;
  border-radius: var(--radius-md, 12px);
  background: var(--bg-subtle);
  border: 1px solid var(--border-subtle);
}

.unsaved-notice {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  margin-bottom: 14px;
  padding: 10px 14px;
  border-radius: var(--radius-md, 12px);
  background: var(--color-warning-soft);
  border: 1px solid var(--color-warning);
}

.unsaved-text {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  font-size: 0.8125rem;
  color: var(--text-primary);
  min-width: 0;
  flex: 1 1 240px;
}

.sandbox-split {
  display: grid;
  grid-template-columns: minmax(0, 0.95fr) minmax(0, 1.05fr);
  gap: 18px;
  align-items: start;
  min-width: 0;
}

.sandbox-col {
  display: flex;
  flex-direction: column;
  gap: 12px;
  min-width: 0;
}

.sandbox-col-head {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  min-height: 28px;
}

.col-title {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: 0.875rem;
  font-weight: 600;
  color: var(--text-primary);
}

.col-tools {
  display: inline-flex;
  align-items: center;
  gap: 10px;
}

.tool-link {
  min-height: 32px;
  padding: 2px 8px;
  border: 0;
  border-radius: var(--radius-sm, 8px);
  background: var(--bg-subtle);
  color: var(--accent-primary);
  font-size: 0.75rem;
  font-weight: 600;
  cursor: pointer;
}

.tool-link:hover {
  background: var(--accent-primary-soft);
}

.sandbox-error-card {
  display: flex;
  align-items: flex-start;
  gap: 8px;
  padding: 12px 14px;
  border-radius: var(--radius-md, 12px);
  background: var(--color-danger-soft);
  border: 1px solid var(--color-danger);
  color: var(--text-primary);
  font-size: 0.8125rem;
  overflow-wrap: anywhere;
}

.output-preview-card {
  display: flex;
  flex-direction: column;
  gap: 10px;
  padding: 14px 16px;
  border-radius: var(--radius-md, 12px);
  background: var(--bg-subtle);
  border: 1px solid var(--border-default);
  min-width: 0;
}

.output-meta-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 6px;
  font-size: 0.75rem;
  color: var(--text-muted);
}

.output-plugin-tag code {
  font-family: var(--font-mono);
  color: var(--text-secondary);
}

.output-time {
  font-family: var(--font-mono);
}

.output-image-frame {
  border-radius: 10px;
  overflow: hidden;
  max-height: 150px;
  border: 1px solid var(--border-subtle);
}

.output-image {
  display: block;
  width: 100%;
  height: 140px;
  object-fit: cover;
}

.output-title {
  margin: 0;
  font-size: 1rem;
  font-weight: 700;
  line-height: 1.4;
  color: var(--text-primary);
  overflow-wrap: anywhere;
}

.output-content {
  font-size: 0.875rem;
  line-height: 1.6;
  color: var(--text-secondary);
  white-space: pre-wrap;
  overflow-wrap: anywhere;
}

.output-url-chip {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 6px 10px;
  border-radius: var(--radius-sm, 8px);
  background: var(--bg-surface);
  border: 1px solid var(--border-subtle);
  color: var(--accent-primary);
  font-size: 0.75rem;
  font-family: var(--font-mono);
  overflow-wrap: anywhere;
}

.output-targets {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
}

.targets-label {
  font-size: 0.75rem;
  color: var(--text-muted);
}

.sandbox-placeholder {
  padding: 20px 12px;
  border-radius: var(--radius-md, 12px);
  border: 1px dashed var(--border-default);
  background: var(--bg-subtle);
}

.modal-footer-bar {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 10px;
  width: 100%;
}

@media (max-width: 767px) {
  .workbench-tabs {
    width: 100%;
  }

  .wb-tab {
    flex: 1;
    justify-content: center;
    min-height: 44px;
  }

  .smart-fields-grid,
  .sandbox-split {
    grid-template-columns: minmax(0, 1fr);
  }

  .mini-mode-btn,
  .tool-link {
    min-height: 44px;
  }
}

@media (prefers-reduced-motion: reduce) {
  .wb-tab {
    transition: none;
  }
}
</style>
