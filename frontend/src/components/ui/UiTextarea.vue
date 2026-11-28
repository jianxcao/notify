<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, useId, watch } from 'vue'
import { copyToClipboard } from '@/common/utils'
import UiIcon from './UiIcon.vue'

const props = withDefaults(
  defineProps<{
    modelValue?: string | null
    label?: string
    placeholder?: string
    hint?: string
    error?: string
    icon?: string
    rows?: number
    disabled?: boolean
    readonly?: boolean
    required?: boolean
    monospace?: boolean
    copyable?: boolean
    clearable?: boolean
    autoGrow?: boolean
    maxHeight?: number
  }>(),
  {
    modelValue: '',
    rows: 4,
    disabled: false,
    readonly: false,
    required: false,
    monospace: false,
    copyable: false,
    clearable: false,
    autoGrow: false,
    maxHeight: 360,
  }
)

const emit = defineEmits<{
  'update:modelValue': [value: string]
  clear: []
}>()

const textareaId = useId()
const textareaRef = ref<HTMLTextAreaElement | null>(null)
const copied = ref(false)
let copyTimer: ReturnType<typeof setTimeout> | null = null
let visibilityObserver: IntersectionObserver | null = null

const hasContent = computed(() => Boolean(props.modelValue && props.modelValue.length > 0))
const showClear = computed(
  () => props.clearable && !props.disabled && !props.readonly && hasContent.value
)

function adjustHeight() {
  if (!props.autoGrow) {
    return
  }
  const el = textareaRef.value
  if (!el || el.offsetParent === null) {
    return
  }
  el.style.height = 'auto'
  const nextHeight = Math.min(el.scrollHeight + 2, props.maxHeight)
  if (nextHeight > 0) {
    el.style.height = `${nextHeight}px`
  }
}

async function handleCopy() {
  if (!props.modelValue) {
    return
  }
  const ok = await copyToClipboard(props.modelValue)
  if (ok) {
    copied.value = true
    if (copyTimer) {
      clearTimeout(copyTimer)
    }
    copyTimer = setTimeout(() => {
      copied.value = false
    }, 1800)
  }
}

function handleClear() {
  emit('update:modelValue', '')
  emit('clear')
  nextTick(() => {
    adjustHeight()
    textareaRef.value?.focus()
  })
}

function onInput(e: Event) {
  emit('update:modelValue', (e.target as HTMLTextAreaElement).value)
  nextTick(adjustHeight)
}

watch(
  () => [props.modelValue, props.autoGrow, props.maxHeight] as const,
  () => {
    nextTick(adjustHeight)
  },
  { flush: 'post' }
)

onMounted(() => {
  nextTick(adjustHeight)
  if (props.autoGrow && textareaRef.value && typeof IntersectionObserver !== 'undefined') {
    visibilityObserver = new IntersectionObserver((entries) => {
      if (entries.some((entry) => entry.isIntersecting)) {
        nextTick(adjustHeight)
      }
    })
    visibilityObserver.observe(textareaRef.value)
  }
})

onBeforeUnmount(() => {
  if (copyTimer) {
    clearTimeout(copyTimer)
    copyTimer = null
  }
  if (visibilityObserver) {
    visibilityObserver.disconnect()
    visibilityObserver = null
  }
})
</script>

<template>
  <div class="ui-field" :class="{ 'ui-field--error': Boolean(error), 'ui-field--disabled': disabled }">
    <div v-if="label || copyable || showClear" class="ui-field__top">
      <label v-if="label" :for="textareaId" class="ui-field__label">
        <UiIcon v-if="icon" :name="icon" :size="14" class="ui-field__label-icon" />
        <span>{{ label }}</span>
        <span v-if="required" class="ui-field__required" aria-hidden="true">*</span>
      </label>
      <span v-else />

      <div v-if="(copyable && hasContent) || showClear" class="ui-textarea__actions">
        <button
          v-if="showClear"
          type="button"
          class="ui-textarea__action-btn"
          aria-label="清空内容"
          title="清空内容"
          @click="handleClear"
        >
          <UiIcon name="close" :size="13" />
          <span>清空</span>
        </button>
        <button
          v-if="copyable && hasContent"
          type="button"
          class="ui-textarea__action-btn"
          :aria-label="copied ? '已复制内容' : '复制内容'"
          @click="handleCopy"
        >
          <UiIcon :name="copied ? 'check' : 'copy'" :size="13" />
          <span>{{ copied ? '已复制' : '复制' }}</span>
        </button>
      </div>
    </div>

    <textarea
      :id="textareaId"
      ref="textareaRef"
      :value="modelValue ?? ''"
      :rows="rows"
      :placeholder="placeholder"
      :disabled="disabled"
      :readonly="readonly"
      :required="required"
      :aria-invalid="Boolean(error) || undefined"
      class="ui-textarea"
      :class="{
        'ui-textarea--mono': monospace,
        'ui-textarea--autogrow': autoGrow,
      }"
      @input="onInput"
    />

    <p v-if="error" class="ui-field__error" role="alert">{{ error }}</p>
    <p v-else-if="hint" class="ui-field__hint">{{ hint }}</p>
  </div>
</template>

<style scoped>
.ui-field {
  display: flex;
  flex-direction: column;
  gap: 6px;
  min-width: 0;
  width: 100%;
}

.ui-field__top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.ui-field__label {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  font-size: 13px;
  font-weight: 600;
  color: var(--text-secondary);
}

.ui-field__label-icon {
  color: var(--text-muted);
  flex-shrink: 0;
}

.ui-field__required {
  color: var(--color-danger);
}

.ui-textarea {
  width: 100%;
  padding: 10px 12px;
  font-size: 14px;
  line-height: 1.55;
  color: var(--text-primary);
  background: var(--bg-input);
  border: 1px solid var(--border-default);
  border-radius: var(--radius-sm);
  resize: vertical;
  overflow-y: auto;
  overflow-wrap: anywhere;
  outline: none;
  transition:
    border-color var(--duration-fast) var(--ease-standard),
    box-shadow var(--duration-fast) var(--ease-standard);
}

.ui-textarea--autogrow {
  min-height: 58px;
}

.ui-textarea::placeholder {
  color: var(--text-muted);
  opacity: 0.78;
}

.ui-textarea:hover:not(:disabled):not(:focus) {
  border-color: var(--border-strong);
}

.ui-textarea:focus {
  border-color: var(--border-focus);
  box-shadow: 0 0 0 3px var(--accent-primary-soft);
}

.ui-textarea:disabled {
  opacity: 0.58;
  cursor: not-allowed;
  background: var(--bg-subtle);
}

.ui-textarea--mono {
  font-family: var(--font-mono);
  font-size: 13px;
  line-height: 1.55;
}

.ui-textarea__actions {
  display: inline-flex;
  align-items: center;
  gap: 6px;
}

.ui-textarea__action-btn {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 3px 8px;
  font-size: 12px;
  font-weight: 500;
  color: var(--text-secondary);
  background: var(--bg-subtle);
  border: 1px solid var(--border-subtle);
  border-radius: 6px;
  cursor: pointer;
}

.ui-textarea__action-btn:hover {
  color: var(--text-primary);
  background: var(--bg-hover);
}

.ui-field--error .ui-textarea {
  border-color: var(--color-danger);
}

.ui-field--error .ui-textarea:focus {
  box-shadow: 0 0 0 3px var(--color-danger-soft);
}

.ui-field__hint {
  font-size: 12px;
  color: var(--text-muted);
}

.ui-field__error {
  font-size: 12px;
  font-weight: 500;
  color: var(--color-danger);
}

@media (max-width: 767px) {
  .ui-textarea {
    font-size: 16px;
  }
  .ui-textarea--mono {
    font-size: 14px;
  }
}
</style>
