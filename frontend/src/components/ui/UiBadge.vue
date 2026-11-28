<script setup lang="ts">
withDefaults(
  defineProps<{
    variant?: 'primary' | 'success' | 'warning' | 'danger' | 'info' | 'neutral'
    dot?: boolean
    size?: 'sm' | 'md'
  }>(),
  {
    variant: 'neutral',
    dot: false,
    size: 'md',
  }
)
</script>

<template>
  <span class="ui-badge" :class="[`ui-badge--${variant}`, `ui-badge--${size}`]">
    <span v-if="dot" class="ui-badge__dot" aria-hidden="true" />
    <span class="ui-badge__label"><slot /></span>
  </span>
</template>

<style scoped>
.ui-badge {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  border-radius: 999px;
  font-weight: 600;
  line-height: 1.2;
  white-space: nowrap;
  border: 1px solid transparent;
  vertical-align: middle;
}

.ui-badge--sm {
  padding: 2px 8px;
  font-size: 11.5px;
}

.ui-badge--md {
  padding: 4px 10px;
  font-size: 12px;
}

.ui-badge__dot {
  width: 6px;
  height: 6px;
  border-radius: 999px;
  background: currentColor;
  flex-shrink: 0;
}

.ui-badge--primary {
  background: var(--accent-primary-soft);
  color: var(--accent-primary);
  border-color: color-mix(in srgb, var(--accent-primary) 22%, transparent);
}

.ui-badge--success {
  background: var(--color-success-soft);
  color: var(--color-success);
  border-color: color-mix(in srgb, var(--color-success) 24%, transparent);
}

.ui-badge--warning {
  background: var(--color-warning-soft);
  color: var(--color-warning);
  border-color: color-mix(in srgb, var(--color-warning) 24%, transparent);
}

.ui-badge--danger {
  background: var(--color-danger-soft);
  color: var(--color-danger);
  border-color: color-mix(in srgb, var(--color-danger) 24%, transparent);
}

.ui-badge--info {
  background: var(--color-info-soft);
  color: var(--color-info);
  border-color: color-mix(in srgb, var(--color-info) 24%, transparent);
}

.ui-badge--neutral {
  background: var(--bg-subtle);
  color: var(--text-secondary);
  border-color: var(--border-subtle);
}
</style>
