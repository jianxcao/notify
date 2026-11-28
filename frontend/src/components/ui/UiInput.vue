<script setup lang="ts">
import { computed, ref, useId } from 'vue'
import UiIcon from './UiIcon.vue'

const props = withDefaults(
  defineProps<{
    modelValue?: string | number | null
    label?: string
    placeholder?: string
    hint?: string
    error?: string
    type?: string
    icon?: string
    clearable?: boolean
    disabled?: boolean
    readonly?: boolean
    required?: boolean
    monospace?: boolean
    autocomplete?: string
    id?: string
  }>(),
  {
    modelValue: '',
    type: 'text',
    clearable: false,
    disabled: false,
    readonly: false,
    required: false,
    monospace: false,
  }
)

const emit = defineEmits<{
  'update:modelValue': [value: any]
  enter: [event: KeyboardEvent]
  blur: [event: FocusEvent]
  clear: []
}>()

const generatedId = useId()
const resolvedId = computed(() => props.id || generatedId)
const passwordRevealed = ref(false)

const isPassword = computed(() => props.type === 'password')
const effectiveType = computed(() => {
  if (isPassword.value) {
    return passwordRevealed.value ? 'text' : 'password'
  }
  return props.type || 'text'
})

const hasValue = computed(() => {
  return props.modelValue !== null && props.modelValue !== undefined && String(props.modelValue) !== ''
})

function onInput(e: Event) {
  const target = e.target as HTMLInputElement
  if (props.type === 'number') {
    const raw = target.value
    if (raw === '') {
      emit('update:modelValue', '')
      return
    }
    const parsed = Number(raw)
    emit('update:modelValue', Number.isNaN(parsed) ? raw : parsed)
    return
  }
  emit('update:modelValue', target.value)
}

function onClear() {
  emit('update:modelValue', '')
  emit('clear')
}
</script>

<template>
  <div class="ui-field" :class="{ 'ui-field--error': Boolean(error), 'ui-field--disabled': disabled }">
    <label v-if="label" :for="resolvedId" class="ui-field__label">
      <span>{{ label }}</span>
      <span v-if="required" class="ui-field__required" aria-hidden="true">*</span>
    </label>

    <div class="ui-input-wrap">
      <span v-if="icon" class="ui-input__prefix" aria-hidden="true">
        <UiIcon :name="icon" :size="17" />
      </span>

      <input
        :id="resolvedId"
        :type="effectiveType"
        :value="modelValue ?? ''"
        :placeholder="placeholder"
        :disabled="disabled"
        :readonly="readonly"
        :required="required"
        :autocomplete="autocomplete"
        :aria-invalid="Boolean(error) || undefined"
        class="ui-input"
        :class="{
          'ui-input--with-prefix': Boolean(icon),
          'ui-input--with-suffix': isPassword || (clearable && hasValue && !disabled && !readonly),
          'ui-input--mono': monospace,
        }"
        @input="onInput"
        @keydown.enter="emit('enter', $event)"
        @blur="emit('blur', $event)"
      />

      <div
        v-if="(clearable && hasValue && !disabled && !readonly) || isPassword"
        class="ui-input__suffix"
      >
        <button
          v-if="clearable && hasValue && !disabled && !readonly"
          type="button"
          class="ui-input__action"
          aria-label="清空输入"
          @click="onClear"
        >
          <UiIcon name="close" :size="15" />
        </button>

        <button
          v-if="isPassword"
          type="button"
          class="ui-input__action"
          :aria-label="passwordRevealed ? '隐藏密码' : '显示密码'"
          @click="passwordRevealed = !passwordRevealed"
        >
          <UiIcon :name="passwordRevealed ? 'eye-off' : 'eye'" :size="16" />
        </button>
      </div>
    </div>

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

.ui-field__label {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  font-size: 13px;
  font-weight: 600;
  color: var(--text-secondary);
  line-height: 1.35;
}

.ui-field__required {
  color: var(--color-danger);
}

.ui-input-wrap {
  position: relative;
  display: flex;
  align-items: center;
  width: 100%;
}

.ui-input {
  width: 100%;
  min-height: 40px;
  padding: 8px 12px;
  font-size: 14px;
  line-height: 1.45;
  color: var(--text-primary);
  background: var(--bg-input);
  border: 1px solid var(--border-default);
  border-radius: var(--radius-sm);
  outline: none;
  transition:
    border-color var(--duration-fast) var(--ease-standard),
    box-shadow var(--duration-fast) var(--ease-standard),
    background-color var(--duration-fast) var(--ease-standard);
}

.ui-input::placeholder {
  color: var(--text-muted);
  opacity: 0.78;
}

.ui-input:hover:not(:disabled):not(:focus) {
  border-color: var(--border-strong);
}

.ui-input:focus {
  border-color: var(--border-focus);
  box-shadow: 0 0 0 3px var(--accent-primary-soft);
}

.ui-input:disabled {
  opacity: 0.58;
  cursor: not-allowed;
  background: var(--bg-subtle);
}

.ui-input:read-only:not(:disabled) {
  background: var(--bg-subtle);
}

.ui-input--mono {
  font-family: var(--font-mono);
  font-size: 13px;
}

.ui-input--with-prefix {
  padding-left: 36px;
}

.ui-input--with-suffix {
  padding-right: 40px;
}

.ui-input__prefix {
  position: absolute;
  left: 11px;
  display: inline-flex;
  align-items: center;
  color: var(--text-muted);
  pointer-events: none;
}

.ui-input__suffix {
  position: absolute;
  right: 6px;
  display: inline-flex;
  align-items: center;
  gap: 2px;
}

.ui-input__action {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 30px;
  height: 30px;
  border: none;
  border-radius: 7px;
  background: transparent;
  color: var(--text-muted);
  transition:
    background-color var(--duration-fast) var(--ease-standard),
    color var(--duration-fast) var(--ease-standard);
}

.ui-input__action:hover {
  background: var(--bg-hover);
  color: var(--text-primary);
}

.ui-field--error .ui-input {
  border-color: var(--color-danger);
}

.ui-field--error .ui-input:focus {
  box-shadow: 0 0 0 3px var(--color-danger-soft);
}

.ui-field__hint {
  font-size: 12px;
  color: var(--text-muted);
  line-height: 1.4;
}

.ui-field__error {
  font-size: 12px;
  font-weight: 500;
  color: var(--color-danger);
  line-height: 1.4;
}

@media (max-width: 767px) {
  .ui-input {
    min-height: 44px;
    font-size: 16px;
  }
  .ui-input--mono {
    font-size: 14px;
  }
  .ui-input__action {
    width: 36px;
    height: 36px;
  }
}
</style>
