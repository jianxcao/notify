<script setup lang="ts">
import { useId } from 'vue'

const props = withDefaults(
  defineProps<{
    modelValue?: boolean
    label?: string
    description?: string
    disabled?: boolean
    size?: 'sm' | 'md'
    ariaLabel?: string
  }>(),
  {
    modelValue: false,
    disabled: false,
    size: 'md',
  }
)

const emit = defineEmits<{
  'update:modelValue': [value: boolean]
}>()

const labelId = useId()

function toggle() {
  if (props.disabled) {
    return
  }
  emit('update:modelValue', !props.modelValue)
}
</script>

<template>
  <div
    class="ui-switch-wrap"
    :class="{ 'ui-switch-wrap--disabled': disabled, 'ui-switch-wrap--with-text': Boolean(label || description) }"
    @click="toggle"
  >
    <button
      type="button"
      role="switch"
      :aria-checked="Boolean(modelValue)"
      :aria-labelledby="label ? labelId : undefined"
      :aria-label="!label ? ariaLabel || description || '开关' : undefined"
      :disabled="disabled"
      class="ui-switch"
      :class="[
        `ui-switch--${size}`,
        {
          'ui-switch--checked': Boolean(modelValue),
        },
      ]"
      @click.stop="toggle"
    >
      <span class="ui-switch__thumb" aria-hidden="true" />
    </button>

    <div v-if="label || description" class="ui-switch__meta">
      <span v-if="label" :id="labelId" class="ui-switch__label">{{ label }}</span>
      <span v-if="description" class="ui-switch__desc">{{ description }}</span>
    </div>
  </div>
</template>

<style scoped>
.ui-switch-wrap {
  display: inline-flex;
  align-items: center;
  gap: 10px;
  min-height: 44px;
  padding: 4px 0;
  cursor: pointer;
  user-select: none;
  min-width: 0;
}

.ui-switch-wrap--disabled {
  opacity: 0.52;
  cursor: not-allowed;
}

.ui-switch {
  position: relative;
  display: inline-flex;
  align-items: center;
  flex-shrink: 0;
  padding: 2px;
  border: 1px solid var(--border-default);
  border-radius: 999px;
  background: var(--bg-subtle);
  transition:
    background-color var(--duration-fast) var(--ease-spring),
    border-color var(--duration-fast) var(--ease-spring);
}

.ui-switch--md {
  width: 44px;
  height: 26px;
}

.ui-switch--sm {
  width: 36px;
  height: 21px;
}

.ui-switch--checked {
  background: var(--accent-primary);
  border-color: var(--accent-primary);
}

.ui-switch__thumb {
  display: block;
  border-radius: 999px;
  background: #ffffff;
  box-shadow: 0 2px 5px rgba(0, 0, 0, 0.22);
  transition: transform var(--duration-fast) var(--ease-spring);
}

.ui-switch--md .ui-switch__thumb {
  width: 20px;
  height: 20px;
}

.ui-switch--sm .ui-switch__thumb {
  width: 15px;
  height: 15px;
}

.ui-switch--md.ui-switch--checked .ui-switch__thumb {
  transform: translateX(18px);
}

.ui-switch--sm.ui-switch--checked .ui-switch__thumb {
  transform: translateX(15px);
}

.ui-switch__meta {
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
}

.ui-switch__label {
  font-size: 13.5px;
  font-weight: 550;
  color: var(--text-primary);
  line-height: 1.35;
}

.ui-switch__desc {
  font-size: 12px;
  color: var(--text-muted);
  line-height: 1.35;
}
</style>
