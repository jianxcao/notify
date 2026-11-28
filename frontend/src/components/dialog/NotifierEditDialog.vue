<template>
  <UiModal
    v-model="dialogVisible"
    :title="isEditing ? `编辑通知渠道 · ${notifierKey}` : '新增通知渠道'"
    :subtitle="
      isEditing
        ? '已对服务端密钥字段自动脱敏保护，保持 *** 不变将安全保留原密钥'
        : '选择渠道服务商并配置凭证参数，保存后即可绑定至任意通知应用'
    "
    size="lg"
    @close="handleCancel"
  >
    <div class="notifier-dialog-body">
      <!-- 编辑模式：只读实例标识横幅 -->
      <div v-if="isEditing" class="editing-identity-banner">
        <div class="identity-left">
          <div class="brand-badge-icon">
            <UiIcon :name="getBrandIcon(currentNotifierType)" :size="28" />
          </div>
          <div class="identity-texts">
            <div class="identity-key">{{ notifierKey }}</div>
            <div class="identity-provider">
              {{ getNotifierTypeName(currentNotifierType) }}
            </div>
          </div>
        </div>

        <UiSwitch
          v-model="form.enabled"
          label="启用该渠道"
          size="sm"
        />
      </div>

      <!-- 新增模式：实例名称 + 启用开关 + 5 大服务商全彩图标选择器 -->
      <template v-else>
        <div class="create-top-row">
          <div class="name-input-col">
            <UiInput
              v-model="form.name"
              label="渠道实例名称"
              placeholder="例如: prod-wechat 或 tg-ops-bot"
              hint="2~50 个字符，作为在通知应用中绑定的唯一渠道标识"
              required
              :error="nameError"
              @update:model-value="nameError = ''"
            />
          </div>

          <div class="switch-col">
            <UiSwitch
              v-model="form.enabled"
              label="创建后立即启用"
              size="md"
            />
          </div>
        </div>

        <div class="provider-picker-group">
          <div id="provider-group-label" class="picker-label">
            选择渠道服务商 <span class="req-mark">*</span>
          </div>
          <div
            class="provider-cards-grid"
            role="radiogroup"
            aria-labelledby="provider-group-label"
          >
            <button
              v-for="item in providerChoices"
              :key="item.value"
              type="button"
              role="radio"
              class="provider-choice-card"
              :class="{ 'is-selected': form.type === item.value }"
              :aria-checked="form.type === item.value"
              @click="selectProviderType(item.value)"
            >
              <UiIcon :name="item.icon" :size="24" />
              <span class="choice-title">{{ item.title }}</span>
            </button>
          </div>
        </div>
      </template>

      <!-- 编辑详情拉取骨架 -->
      <div v-if="detailLoading" class="detail-loading-box" role="status" aria-live="polite">
        <UiSkeleton height="44px" :count="3" rounded="var(--radius-md)" />
      </div>

      <!-- 动态渠道专属配置表单 -->
      <div v-else-if="configComponent" class="provider-config-container">
        <component
          :is="configComponent"
          ref="configFormRef"
          :model-value="form.config"
          :is-editing="isEditing"
          @update:model-value="handleConfigUpdate"
        />
      </div>
    </div>

    <template #footer>
      <div class="modal-footer-actions">
        <UiButton
          variant="secondary"
          size="md"
          :disabled="loading || detailLoading"
          @click="handleCancel"
        >
          取消
        </UiButton>
        <UiButton
          variant="primary"
          size="md"
          icon="check"
          :loading="loading"
          :disabled="detailLoading"
          @click="handleSave"
        >
          {{ isEditing ? '保存配置' : '创建渠道' }}
        </UiButton>
      </div>
    </template>
  </UiModal>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { UiButton, UiIcon, UiInput, UiModal, UiSkeleton, UiSwitch } from '@/components/ui'
import { useNotifiersStore, type INotifierInstance } from '@/store/notifiers'
import { getNotifierTypeName } from '@/common/utils'
import { NotifierTypeMap, type NotifierType } from '@/common/types'
import { notifierConfigComponents, type NotifierConfigType } from './notifier-configs'

interface ConfigFormExposed {
  validate?: () => boolean
  resetValidation?: () => void
}

interface Props {
  modelValue: boolean
  notifierKey?: string
  loading?: boolean
}

interface Emits {
  (e: 'update:modelValue', value: boolean): void
  (e: 'save', key: string, config: INotifierInstance): void
  (e: 'cancel'): void
}

const props = withDefaults(defineProps<Props>(), {
  notifierKey: '',
  loading: false,
})

const emit = defineEmits<Emits>()
const notifierStore = useNotifiersStore()

const dialogVisible = computed({
  get: () => props.modelValue,
  set: (val: boolean) => emit('update:modelValue', val),
})

const isEditing = computed(() => Boolean(props.notifierKey))

const providerChoices: Array<{ title: string; value: NotifierType; icon: string }> = [
  { title: '企业微信应用', value: NotifierTypeMap.wechatWorkAPPBot, icon: 'brand-wechat' },
  {
    title: '企业微信群机器人',
    value: NotifierTypeMap.wechatWorkWebhookBot,
    icon: 'brand-wechat-webhook',
  },
  { title: 'Telegram', value: NotifierTypeMap.telegramAppBot, icon: 'brand-telegram' },
  { title: '钉钉', value: NotifierTypeMap.dingTalkAppBot, icon: 'brand-dingtalk' },
  { title: '飞书', value: NotifierTypeMap.feishuAppBot, icon: 'brand-feishu' },
]

const getBrandIcon = (type: string): string => {
  const found = providerChoices.find((p) => p.value === type)
  return found ? found.icon : 'notifiers'
}

const form = ref<{
  name: string
  enabled: boolean
  type: string
  config: Record<string, any>
}>({
  name: '',
  enabled: true,
  type: NotifierTypeMap.wechatWorkAPPBot,
  config: {},
})

const nameError = ref('')
const detailLoading = ref(false)
const configFormRef = ref<ConfigFormExposed | null>(null)

const currentNotifierType = computed(() => form.value.type)

const configComponent = computed(() => {
  return notifierConfigComponents[currentNotifierType.value as NotifierConfigType] || null
})

const selectProviderType = (nextType: NotifierType) => {
  if (isEditing.value || form.value.type === nextType) {
    return
  }
  form.value.type = nextType
  form.value.config = {}
  configFormRef.value?.resetValidation?.()
}

let loadSeq = 0

watch(
  [() => props.modelValue, () => props.notifierKey],
  async ([visible, key]) => {
    if (!visible) {
      return
    }
    const seq = ++loadSeq
    nameError.value = ''

    if (key) {
      // 先用列表快照填充类型和开关，再通过 getNotifier 拉取服务端完整脱敏配置 (GET /api/v1/admin/notifiers/:name)
      const cached = notifierStore.notifiers[key]
      form.value = {
        name: key,
        enabled: cached?.enabled ?? true,
        type: cached?.type || NotifierTypeMap.wechatWorkAPPBot,
        config: {},
      }
      detailLoading.value = true
      try {
        const detail = await notifierStore.getNotifier(key)
        if (seq === loadSeq && props.modelValue && detail) {
          form.value = {
            name: key,
            enabled: detail.enabled ?? cached?.enabled ?? true,
            type: detail.type || cached?.type || NotifierTypeMap.wechatWorkAPPBot,
            config: { ...(detail.config || {}) },
          }
        }
      } catch {
        if (seq === loadSeq && cached) {
          form.value.config = { ...(cached.config || {}) }
        }
      } finally {
        if (seq === loadSeq) {
          detailLoading.value = false
        }
      }
    } else {
      detailLoading.value = false
      form.value = {
        name: '',
        enabled: true,
        type: NotifierTypeMap.wechatWorkAPPBot,
        config: {},
      }
      configFormRef.value?.resetValidation?.()
    }
  },
  { immediate: true }
)

const handleConfigUpdate = (newConfig: Record<string, any>) => {
  form.value.config = { ...newConfig }
}

const validateName = (): boolean => {
  if (isEditing.value) {
    return true
  }
  const trimmed = form.value.name.trim()
  if (!trimmed) {
    nameError.value = '请输入渠道实例名称'
    return false
  }
  if (trimmed.length < 2) {
    nameError.value = '渠道实例名称至少需要 2 个字符'
    return false
  }
  if (trimmed.length > 50) {
    nameError.value = '渠道实例名称不能超过 50 个字符'
    return false
  }
  if (/[/?#\\]/.test(trimmed)) {
    nameError.value = '渠道名称不能包含 / ? # \\ 等特殊路径字符'
    return false
  }
  if (notifierStore.notifiers[trimmed]) {
    nameError.value = `通知渠道「${trimmed}」已存在，请更换名称`
    return false
  }
  nameError.value = ''
  return true
}

const handleSave = () => {
  const isNameOk = validateName()
  const isConfigOk = configFormRef.value?.validate ? configFormRef.value.validate() : true

  if (!isNameOk || !isConfigOk) {
    return
  }

  const saveKey = isEditing.value ? props.notifierKey : form.value.name.trim()
  const savePayload: INotifierInstance = {
    enabled: Boolean(form.value.enabled),
    type: currentNotifierType.value,
    config: { ...form.value.config },
  }

  emit('save', saveKey, savePayload)
}

const handleCancel = () => {
  dialogVisible.value = false
  emit('cancel')
}
</script>

<style scoped>
.notifier-dialog-body {
  display: flex;
  flex-direction: column;
  gap: 18px;
}

.editing-identity-banner {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 14px;
  flex-wrap: wrap;
  padding: 14px 16px;
  border-radius: var(--radius-md);
  background: var(--bg-subtle);
  border: 1px solid var(--border-subtle);
}

.identity-left {
  display: flex;
  align-items: center;
  gap: 12px;
  min-width: 0;
}

.brand-badge-icon {
  width: 44px;
  height: 44px;
  border-radius: var(--radius-md);
  background: var(--bg-surface);
  border: 1px solid var(--border-subtle);
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
}

.identity-texts {
  min-width: 0;
}

.identity-key {
  font-size: 1rem;
  font-weight: 700;
  color: var(--text-primary);
  word-break: break-word;
}

.identity-provider {
  font-size: 0.8125rem;
  color: var(--text-secondary);
}

.create-top-row {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 16px;
  flex-wrap: wrap;
}

.name-input-col {
  flex: 1 1 260px;
  min-width: 0;
}

.switch-col {
  padding-top: 26px;
}

.provider-picker-group {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.picker-label {
  font-size: 0.8125rem;
  font-weight: 600;
  color: var(--text-primary);
}

.req-mark {
  color: var(--color-danger);
}

.provider-cards-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(128px, 1fr));
  gap: 8px;
}

.provider-choice-card {
  min-height: 68px;
  padding: 10px 8px;
  border-radius: var(--radius-md);
  border: 1px solid var(--border-subtle);
  background: var(--bg-subtle);
  color: var(--text-secondary);
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 7px;
  cursor: pointer;
  transition: all 0.16s ease;
}

.provider-choice-card:hover {
  background: var(--bg-hover);
  color: var(--text-primary);
  border-color: var(--border-default);
}

.provider-choice-card.is-selected {
  background: var(--accent-primary-soft);
  border-color: var(--accent-primary);
  color: var(--text-primary);
  box-shadow: var(--glass-specular, none);
}

.provider-choice-card:focus-visible {
  outline: 2px solid var(--border-focus);
  outline-offset: 2px;
}

.choice-title {
  font-size: 0.78125rem;
  font-weight: 600;
  text-align: center;
  line-height: 1.25;
}

.detail-loading-box {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.provider-config-container {
  padding-top: 4px;
}

.modal-footer-actions {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 10px;
  width: 100%;
  flex-wrap: wrap;
}

@media (max-width: 560px) {
  .switch-col {
    padding-top: 0;
  }

  .provider-cards-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  .modal-footer-actions > * {
    flex: 1 1 auto;
  }
}

@media (max-width: 350px) {
  .provider-cards-grid {
    grid-template-columns: 1fr;
  }
}
</style>
