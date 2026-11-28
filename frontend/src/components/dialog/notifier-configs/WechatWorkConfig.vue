<template>
  <div class="channel-config-fields">
    <div class="two-col-fields">
      <UiInput
        v-model="config.corp_id"
        label="企业 ID (corp_id)"
        placeholder="例如: ww1234567890abcdef"
        monospace
        required
        :error="errors.corp_id"
        @update:model-value="onFieldChange('corp_id')"
      />

      <UiInput
        v-model="config.agent_id"
        label="自建应用 AgentId (agent_id)"
        placeholder="例如: 1000002"
        monospace
        required
        :error="errors.agent_id"
        @update:model-value="onFieldChange('agent_id')"
      />
    </div>

    <UiInput
      v-model="config.secret"
      type="password"
      label="应用密钥 (secret)"
      placeholder="请输入企业微信自建应用 Secret"
      :hint="
        isSecretMasked
          ? '已保存密钥，保持 *** 不变将保留原密钥'
          : '在企业微信管理后台「应用管理 → 自建应用详情」中获取'
      "
      monospace
      required
      :error="errors.secret"
      @update:model-value="onFieldChange('secret')"
    />

    <div class="two-col-fields">
      <UiInput
        v-model="config.targets"
        label="默认接收目标 (targets)"
        placeholder="可选，默认 @all"
        hint="多个用户 ID 用英文逗号分隔，留空默认推送给应用可见范围全体成员"
        clearable
        @update:model-value="emitChange"
      />

      <UiInput
        v-model="config.proxy"
        label="代理服务器 / API 转发地址 (proxy)"
        placeholder="可选，例如: https://qyapi-proxy.example.com"
        hint="支持企业微信可信 IP 反代网关地址"
        clearable
        :error="errors.proxy"
        @update:model-value="onFieldChange('proxy')"
      />
    </div>

    <div class="guide-callout">
      <div class="guide-title">
        <UiIcon name="info" :size="15" class="guide-icon" />
        <span>企业微信自建应用配置指引</span>
      </div>
      <ol class="guide-steps">
        <li>登录企业微信管理后台，在「我的企业 → 企业信息」底部复制 <strong>企业 ID</strong>。</li>
        <li>进入「应用管理 → 自建 → 创建应用」，记录应用详情页中的 <strong>AgentId</strong> 与 <strong>Secret</strong>。</li>
        <li>在应用详情页底部配置「企业可信 IP」，或通过上方代理转发地址固定出口 IP。</li>
      </ol>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { UiIcon, UiInput } from '@/components/ui'
import { isValidUrl } from '@/common/utils'
import type { WechatWorkConfig } from '@/common/types'

interface Props {
  modelValue: Partial<WechatWorkConfig>
  isEditing?: boolean
}

interface Emits {
  (e: 'update:modelValue', value: Partial<WechatWorkConfig>): void
}

const props = withDefaults(defineProps<Props>(), {
  isEditing: false,
})

const emit = defineEmits<Emits>()

const config = ref<Partial<WechatWorkConfig>>({
  corp_id: '',
  agent_id: '',
  secret: '',
  targets: '',
  proxy: '',
  ...props.modelValue,
})

const errors = reactive({
  corp_id: '',
  agent_id: '',
  secret: '',
  proxy: '',
})

const isSecretMasked = computed(() => config.value.secret === '***')

const resetValidation = () => {
  errors.corp_id = ''
  errors.agent_id = ''
  errors.secret = ''
  errors.proxy = ''
}

watch(
  () => props.modelValue,
  (nextVal) => {
    config.value = {
      corp_id: '',
      agent_id: '',
      secret: '',
      targets: '',
      proxy: '',
      ...nextVal,
    }
  },
  { deep: true }
)

const emitChange = () => {
  emit('update:modelValue', {
    corp_id: (config.value.corp_id || '').trim(),
    agent_id: String(config.value.agent_id ?? '').trim(),
    secret: (config.value.secret || '').trim(),
    targets: (config.value.targets || '').trim(),
    proxy: (config.value.proxy || '').trim(),
  })
}

const onFieldChange = (field: keyof typeof errors) => {
  errors[field] = ''
  emitChange()
}

const validate = (): boolean => {
  resetValidation()
  let valid = true

  if (!(config.value.corp_id || '').trim()) {
    errors.corp_id = '请输入企业微信企业 ID (corp_id)'
    valid = false
  }
  if (!String(config.value.agent_id ?? '').trim()) {
    errors.agent_id = '请输入企业微信应用 AgentId'
    valid = false
  }
  const secretVal = (config.value.secret || '').trim()
  if (!secretVal) {
    errors.secret = '请输入企业微信应用密钥 (secret)'
    valid = false
  }
  const proxyVal = (config.value.proxy || '').trim()
  if (proxyVal && !isValidUrl(proxyVal)) {
    errors.proxy = '请输入有效的 HTTP/HTTPS 地址'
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

@media (max-width: 600px) {
  .two-col-fields {
    grid-template-columns: 1fr;
  }
}
</style>
