<template>
  <div class="channel-config-fields">
    <UiInput
      v-model="config.bot_token"
      type="password"
      label="Telegram Bot Token (bot_token)"
      placeholder="例如: 1234567890:AAHdqTcvCH1vGWJxfSeofSAs0K5PALDsaw"
      :hint="
        isTokenMasked
          ? '已保存密钥，保持 *** 不变将保留原密钥'
          : '通过 Telegram 官方 @BotFather 创建机器人获取'
      "
      monospace
      required
      :error="errors.bot_token"
      @update:model-value="onFieldChange('bot_token')"
    />

    <div class="two-col-fields">
      <UiInput
        v-model="config.chat_id"
        label="默认会话 Chat ID (chat_id)"
        placeholder="例如: -1001234567890 或 987654321"
        hint="支持个人、群组或频道负数 ID，多个用英文逗号分隔"
        monospace
        required
        :error="errors.chat_id"
        @update:model-value="onFieldChange('chat_id')"
      />

      <UiInput
        v-model="config.proxy"
        label="代理服务器 (proxy)"
        placeholder="可选，例如: http://127.0.0.1:7890"
        hint="可选，国内服务器连接 api.telegram.org 建议配置 HTTP/SOCKS5 代理"
        clearable
        :error="errors.proxy"
        @update:model-value="onFieldChange('proxy')"
      />
    </div>

    <div class="guide-callout">
      <div class="guide-title">
        <UiIcon name="info" :size="15" class="guide-icon" />
        <span>Telegram Bot 配置指引</span>
      </div>
      <ol class="guide-steps">
        <li>在 Telegram 中向 <strong>@BotFather</strong> 发送 <code>/newbot</code> 创建机器人并获取 <strong>Bot Token</strong>。</li>
        <li>先向机器人发送任意消息（或将其拉入目标群组/频道并授予发言权限）。</li>
        <li>访问 <code>https://api.telegram.org/bot&lt;TOKEN&gt;/getUpdates</code> 即可在返回 JSON 中查看 <code>chat.id</code>。</li>
      </ol>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { UiIcon, UiInput } from '@/components/ui'
import { isValidUrl } from '@/common/utils'
import type { TelegramConfig } from '@/common/types'

interface Props {
  modelValue: Partial<TelegramConfig>
  isEditing?: boolean
}

interface Emits {
  (e: 'update:modelValue', value: Partial<TelegramConfig>): void
}

const props = withDefaults(defineProps<Props>(), {
  isEditing: false,
})

const emit = defineEmits<Emits>()

const config = ref<Partial<TelegramConfig>>({
  bot_token: '',
  chat_id: '',
  proxy: '',
  ...props.modelValue,
})

const errors = reactive({
  bot_token: '',
  chat_id: '',
  proxy: '',
})

const isTokenMasked = computed(() => config.value.bot_token === '***')

const resetValidation = () => {
  errors.bot_token = ''
  errors.chat_id = ''
  errors.proxy = ''
}

watch(
  () => props.modelValue,
  (nextVal) => {
    config.value = {
      bot_token: '',
      chat_id: '',
      proxy: '',
      ...nextVal,
    }
  },
  { deep: true }
)

const emitChange = () => {
  emit('update:modelValue', {
    bot_token: (config.value.bot_token || '').trim(),
    chat_id: String(config.value.chat_id ?? '').trim(),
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

  if (!(config.value.bot_token || '').trim()) {
    errors.bot_token = '请输入 Telegram Bot Token'
    valid = false
  }
  if (!String(config.value.chat_id ?? '').trim()) {
    errors.chat_id = '请输入默认接收会话 Chat ID'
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
  word-break: break-all;
}

@media (max-width: 600px) {
  .two-col-fields {
    grid-template-columns: 1fr;
  }
}
</style>
