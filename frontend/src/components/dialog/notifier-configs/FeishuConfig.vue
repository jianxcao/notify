<template>
  <div class="channel-config-fields">
    <div class="two-col-fields">
      <UiInput
        v-model="config.app_id"
        label="飞书应用 App ID (app_id)"
        placeholder="例如: cli_a1b2c3d4e5f6g7h8"
        monospace
        required
        :error="errors.app_id"
        @update:model-value="onFieldChange('app_id')"
      />

      <UiInput
        v-model="config.app_secret"
        type="password"
        label="飞书应用密钥 (app_secret)"
        placeholder="请输入飞书自建应用 App Secret"
        :hint="
          isSecretMasked
            ? '已保存密钥，保持 *** 不变将保留原密钥'
            : '在飞书开放平台「凭证与基础信息」中获取'
        "
        monospace
        required
        :error="errors.app_secret"
        @update:model-value="onFieldChange('app_secret')"
      />
    </div>

    <div class="two-col-fields">
      <UiInput
        v-model="config.targets"
        label="默认接收目标 (targets)"
        placeholder="可选，ou_ / oc_ / 邮箱 / user_id"
        hint="自动识别 open_id(ou_)、群聊(oc_)、union_id(on_) 与邮箱，多个用逗号分隔"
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
        <span>飞书企业自建应用配置指引</span>
      </div>
      <ol class="guide-steps">
        <li>登录飞书开放平台（open.feishu.cn）创建企业自建应用，复制 <strong>App ID</strong> 与 <strong>App Secret</strong>。</li>
        <li>在「权限管理」中开通 <code>im:message</code>（以应用身份发消息与上传图片）权限并发布应用版本。</li>
        <li>接收目标支持群聊 <code>oc_xxx</code>、用户 <code>ou_xxx</code> 或企业邮箱，若推送至群聊请先将应用机器人拉入该群。</li>
      </ol>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { UiIcon, UiInput } from '@/components/ui'
import { isValidUrl } from '@/common/utils'
import type { FeishuConfig } from '@/common/types'

interface Props {
  modelValue: Partial<FeishuConfig>
  isEditing?: boolean
}

interface Emits {
  (e: 'update:modelValue', value: Partial<FeishuConfig>): void
}

const props = withDefaults(defineProps<Props>(), {
  isEditing: false,
})

const emit = defineEmits<Emits>()

const config = ref<Partial<FeishuConfig>>({
  app_id: '',
  app_secret: '',
  targets: '',
  proxy: '',
  ...props.modelValue,
})

const errors = reactive({
  app_id: '',
  app_secret: '',
  proxy: '',
})

const isSecretMasked = computed(() => config.value.app_secret === '***')

const resetValidation = () => {
  errors.app_id = ''
  errors.app_secret = ''
  errors.proxy = ''
}

watch(
  () => props.modelValue,
  (nextVal) => {
    config.value = {
      app_id: '',
      app_secret: '',
      targets: '',
      proxy: '',
      ...nextVal,
    }
  },
  { deep: true }
)

const emitChange = () => {
  emit('update:modelValue', {
    app_id: (config.value.app_id || '').trim(),
    app_secret: (config.value.app_secret || '').trim(),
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

  if (!(config.value.app_id || '').trim()) {
    errors.app_id = '请输入飞书应用 App ID'
    valid = false
  }
  if (!(config.value.app_secret || '').trim()) {
    errors.app_secret = '请输入飞书应用密钥 App Secret'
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
