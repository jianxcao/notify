<template>
  <div class="channel-config-fields">
    <UiInput
      v-model="config.access_token"
      type="password"
      label="钉钉机器人 Access Token (access_token)"
      placeholder="复制 Webhook URL 中 access_token= 后的参数值"
      :hint="
        isAccessTokenMasked
          ? '已保存密钥，保持 *** 不变将保留原密钥'
          : '在钉钉群「智能群助手 → 自定义机器人」Webhook 地址中获取'
      "
      monospace
      required
      :error="errors.access_token"
      @update:model-value="onFieldChange('access_token')"
    />

    <UiInput
      v-model="config.secret"
      type="password"
      label="加签密钥 (secret · 可选)"
      placeholder="可选，例如: SECxxxxxxxxxxxxxxxx"
      :hint="
        isSecretMasked
          ? '已保存密钥，保持 *** 不变将保留原密钥'
          : '可选，若机器人安全设置启用了「加签」，请填写 SEC 开头的加签密钥'
      "
      monospace
      clearable
      @update:model-value="emitChange"
    />

    <div class="two-col-fields">
      <UiInput
        v-model="config.targets"
        label="默认 @ 接收人 (targets)"
        placeholder="可选，手机号或钉钉 userId，逗号分隔"
        hint="自动识别手机号（atMobiles）与用户 ID（atUserIds）"
        clearable
        @update:model-value="emitChange"
      />

      <UiInput
        v-model="config.proxy"
        label="代理服务器 (proxy)"
        placeholder="可选，例如: http://proxy.example.com:8080"
        hint="可选，HTTP/HTTPS 代理服务器地址"
        clearable
        :error="errors.proxy"
        @update:model-value="onFieldChange('proxy')"
      />
    </div>

    <div class="guide-callout">
      <div class="guide-title">
        <UiIcon name="info" :size="15" class="guide-icon" />
        <span>钉钉群自定义机器人配置指引</span>
      </div>
      <ol class="guide-steps">
        <li>进入目标钉钉群「群设置 → 智能群助手 → 添加机器人 → 自定义」。</li>
        <li>复制生成的 Webhook URL 中 <code>access_token=</code> 参数值填入上方。</li>
        <li>若安全设置勾选了「加签」，将 <code>SEC...</code> 签名密钥填入「加签密钥」；若使用关键词或 IP 白名单可留空。</li>
      </ol>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { UiIcon, UiInput } from '@/components/ui'
import { isValidUrl } from '@/common/utils'
import type { DingTalkConfig } from '@/common/types'

interface Props {
  modelValue: Partial<DingTalkConfig>
  isEditing?: boolean
}

interface Emits {
  (e: 'update:modelValue', value: Partial<DingTalkConfig>): void
}

const props = withDefaults(defineProps<Props>(), {
  isEditing: false,
})

const emit = defineEmits<Emits>()

const config = ref<Partial<DingTalkConfig>>({
  access_token: '',
  secret: '',
  targets: '',
  proxy: '',
  ...props.modelValue,
})

const errors = reactive({
  access_token: '',
  proxy: '',
})

const isAccessTokenMasked = computed(() => config.value.access_token === '***')
const isSecretMasked = computed(() => config.value.secret === '***')

const resetValidation = () => {
  errors.access_token = ''
  errors.proxy = ''
}

watch(
  () => props.modelValue,
  (nextVal) => {
    config.value = {
      access_token: '',
      secret: '',
      targets: '',
      proxy: '',
      ...nextVal,
    }
  },
  { deep: true }
)

const emitChange = () => {
  const payload: Partial<DingTalkConfig> = {
    access_token: (config.value.access_token || '').trim(),
    targets: (config.value.targets || '').trim(),
    proxy: (config.value.proxy || '').trim(),
  }
  const trimmedSecret = (config.value.secret || '').trim()
  if (trimmedSecret) {
    payload.secret = trimmedSecret
  }
  emit('update:modelValue', payload)
}

const onFieldChange = (field: keyof typeof errors) => {
  errors[field] = ''
  emitChange()
}

const validate = (): boolean => {
  resetValidation()
  let valid = true

  if (!(config.value.access_token || '').trim()) {
    errors.access_token = '请输入钉钉机器人 Access Token'
    valid = false
  }
  const proxyVal = (config.value.proxy || '').trim()
  if (proxyVal && !isValidUrl(proxyVal)) {
    errors.proxy = '请输入有效的代理服务器 URL'
    valid = false
  }

  if (valid) {
    emitChange()
  }
  return valid
}

defineExpose({
  validate,
  resetValidation,
})
</script>

<style scoped>
.channel-config-fields {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.two-col-fields {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;
}

.guide-callout {
  padding: 12px 14px;
  border-radius: var(--radius-md);
  background: var(--bg-subtle);
  border: 1px solid var(--border-subtle);
  font-size: 0.8125rem;
  color: var(--text-secondary);
}

.guide-title {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-weight: 600;
  color: var(--text-primary);
  margin-bottom: 6px;
}

.guide-icon {
  color: var(--accent-primary);
}

.guide-steps {
  margin: 0;
  padding-left: 18px;
  display: flex;
  flex-direction: column;
  gap: 4px;
  line-height: 1.5;
}

.guide-steps code {
  font-family: var(--font-mono);
  font-size: 0.75rem;
}

@media (max-width: 600px) {
  .two-col-fields {
    grid-template-columns: 1fr;
  }
}
</style>
