<script setup lang="ts">
import { computed, useSlots } from 'vue'
import UiIcon from './UiIcon.vue'

const props = withDefaults(
  defineProps<{
    variant?: 'primary' | 'secondary' | 'ghost' | 'danger' | 'tonal'
    size?: 'sm' | 'md' | 'lg'
    loading?: boolean
    disabled?: boolean
    icon?: string
    iconRight?: string
    block?: boolean
    type?: 'button' | 'submit' | 'reset'
    title?: string
    ariaLabel?: string
  }>(),
  {
    variant: 'primary',
    size: 'md',
    loading: false,
    disabled: false,
    block: false,
    type: 'button',
  }
)

const emit = defineEmits<{
  click: [event: MouseEvent]
}>()

const slots = useSlots()

const isDisabled = computed(() => props.disabled || props.loading)
const isIconOnly = computed(() => !slots.default && Boolean(props.icon || props.iconRight))

const iconSize = computed(() => {
  if (props.size === 'sm') {
    return 15
  }
  if (props.size === 'lg') {
    return 19
  }
  return 17
})

function handleClick(event: MouseEvent) {
  if (isDisabled.value) {
    event.preventDefault()
    return
  }
  emit('click', event)
}
</script>

<template>
  <button
    :type="type"
    :disabled="isDisabled"
    :title="title"
    :aria-label="ariaLabel || title || undefined"
    :aria-busy="loading || undefined"
    class="ui-btn"
    :class="[
      `ui-btn--${variant}`,
      `ui-btn--${size}`,
      {
        'ui-btn--block': block,
        'ui-btn--icon-only': isIconOnly,
        'ui-btn--loading': loading,
      },
    ]"
    @click="handleClick"
  >
    <svg
      v-if="loading"
      class="ui-btn__spinner"
      :width="iconSize"
      :height="iconSize"
      viewBox="0 0 24 24"
      fill="none"
      aria-hidden="true"
    >
      <circle cx="12" cy="12" r="9" stroke="currentColor" stroke-opacity="0.28" stroke-width="2.5" />
      <path
        d="M21 12a9 9 0 0 0-9-9"
        stroke="currentColor"
        stroke-width="2.5"
        stroke-linecap="round"
      />
    </svg>
    <UiIcon v-else-if="icon" :name="icon" :size="iconSize" />

    <span v-if="$slots.default" class="ui-btn__label">
      <slot />
    </span>

    <UiIcon v-if="!loading && iconRight" :name="iconRight" :size="iconSize" />
  </button>
</template>

<style scoped>
.ui-btn {
  position: relative;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 7px;
  border-radius: var(--radius-sm);
  font-weight: 600;
  line-height: 1.2;
  white-space: nowrap;
  text-decoration: none;
  user-select: none;
  border: 1px solid transparent;
  transition:
    background-color var(--duration-fast) var(--ease-standard),
    border-color var(--duration-fast) var(--ease-standard),
    color var(--duration-fast) var(--ease-standard),
    box-shadow var(--duration-fast) var(--ease-standard),
    transform var(--duration-fast) var(--ease-out);
}

.ui-btn:not(:disabled):hover {
  transform: translateY(-1px);
}

.ui-btn:not(:disabled):active {
  transform: translateY(0) scale(0.98);
}

.ui-btn:disabled {
  opacity: 0.52;
  cursor: not-allowed;
}

/* Sizes */
.ui-btn--sm {
  min-height: 34px;
  padding: 6px 12px;
  font-size: 13px;
  border-radius: 9px;
}

.ui-btn--md {
  min-height: 40px;
  padding: 8px 16px;
  font-size: 14px;
}

.ui-btn--lg {
  min-height: 46px;
  padding: 11px 22px;
  font-size: 15px;
  border-radius: var(--radius-md);
}

.ui-btn--block {
  width: 100%;
  display: flex;
}

.ui-btn--icon-only.ui-btn--sm {
  padding: 6px;
  min-width: 34px;
}

.ui-btn--icon-only.ui-btn--md {
  padding: 8px;
  min-width: 40px;
}

.ui-btn--icon-only.ui-btn--lg {
  padding: 10px;
  min-width: 46px;
}

@media (max-width: 767px) {
  .ui-btn--md,
  .ui-btn--lg {
    min-height: 44px;
  }
  .ui-btn--icon-only.ui-btn--sm,
  .ui-btn--icon-only.ui-btn--md {
    min-width: 44px;
    min-height: 44px;
  }
}

/* Variants */
.ui-btn--primary {
  background: var(--accent-primary);
  color: var(--accent-on-primary);
  box-shadow: 0 2px 8px color-mix(in srgb, var(--accent-primary) 28%, transparent);
}

.ui-btn--primary:not(:disabled):hover {
  background: var(--accent-primary-hover);
  box-shadow: 0 6px 16px color-mix(in srgb, var(--accent-primary) 34%, transparent);
}

.ui-btn--secondary {
  background: var(--bg-surface);
  color: var(--text-primary);
  border-color: var(--border-default);
  box-shadow: var(--shadow-sm);
}

.ui-btn--secondary:not(:disabled):hover {
  background: var(--bg-hover);
  border-color: var(--border-strong);
}

.ui-btn--tonal {
  background: var(--accent-primary-soft);
  color: var(--accent-primary);
  border-color: color-mix(in srgb, var(--accent-primary) 20%, transparent);
}

.ui-btn--tonal:not(:disabled):hover {
  background: color-mix(in srgb, var(--accent-primary) 20%, transparent);
}

.ui-btn--ghost {
  background: transparent;
  color: var(--text-secondary);
}

.ui-btn--ghost:not(:disabled):hover {
  background: var(--bg-hover);
  color: var(--text-primary);
}

.ui-btn--danger {
  background: var(--color-danger);
  color: #ffffff;
  box-shadow: 0 2px 8px color-mix(in srgb, var(--color-danger) 28%, transparent);
}

html[data-color-scheme='dark'] .ui-btn--danger {
  background: #dc2626;
  color: #ffffff;
}

.ui-btn--danger:not(:disabled):hover {
  filter: brightness(1.06);
}

.ui-btn__label {
  display: inline-flex;
  align-items: center;
  gap: 6px;
}

.ui-btn__spinner {
  animation: ui-spin 0.75s linear infinite;
}

@keyframes ui-spin {
  to {
    transform: rotate(360deg);
  }
}
</style>
