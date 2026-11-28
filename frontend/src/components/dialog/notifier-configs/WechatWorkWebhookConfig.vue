<template>
  <div class="channel-config-fields">
    <UiInput
      v-model="config.key"
      type="password"
      label="群机器人 Webhook Key (key)"
      placeholder="例如: 693a91f6-7xxx-4bc4-97a0-0ec2sifa5aaa"
      :hint="
        isKeyMasked
          ? '已保存密钥，保持 *** 不变将保留原密钥'
          : '复制企业微信群自定义机器人 Webhook 地址中 ?key= 后面的参数值'
      "
      monospace
      required
      :error="errors.key"
      @update:model-value="onFieldChange('key')"
    />

    <UiInput
      v-model="config.proxy"
      label="代理服务器 (proxy)"
      placeholder="可选，例如: http://proxy.example.com:8080"
      hint="可选，网络受限环境下用于转发企业微信 Webhook 请求"
      clearable
      :error="errors.proxy"
      @update:model-value="onFieldChange('proxy')"
    />

    <div class="guide-callout">
      <div class="guide-title">
        <UiIcon name="info" :size="15" class="guide-icon" />
        <span>如何获取群机器人 Key</span>
      </div>
      <ol class="guide-steps">
        <li>打开企业微信群聊，点击右上角「··· → 添加群机器人 → 新创建一个机器人」。</li>
        <li>在生成的 Webhook 地址 <code>https://qyapi.weixin.qq.com/cgi-bin/webhook/send?key=XXXX</code> 中提取 <strong>key</strong> 参数值即可。</li>
      </ol>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { UiIcon, UiInput } from '@/components/ui'
import { isValidUrl } from '@/common/utils'
import type { WechatWorkWebhookConfig } from '@/common/types'

interface Props {
  modelValue: Partial<WechatWorkWebhookConfig>
  isEditing?: boolean
}

interface Emits {
  (e: 'update:modelValue', value: Partial<WechatWorkWebhookConfig>): void
}

const props = withDefaults(defineProps<Props>(), {
  isEditing: false,
})

const emit = defineEmits<Emits>()

const config = ref<Partial<WechatWorkWebhookConfig>>({
  key: '',
  proxy: '',
  ...props.modelValue,
})

const errors = reactive({
  key: '',
  proxy: '',
})

const isKeyMasked = computed(() => config.value.key === '***')

const resetValidation = () => {
  errors.key = ''
  errors.proxy = ''
}

watch(
  () => props.modelValue,
  (nextVal) => {
    config.value = {
      key: '',
      proxy: '',
      ...nextVal,
    }
  },
  { deep: true }
)

const emitChange = () => {
  emit('update:modelValue', {
    key: (config.value.key || '').trim(),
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

  if (!(config.value.key || '').trim()) {
    errors.key = '请输入企业微信群机器人 Key'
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
  word-break: break-all;
}
</style>
