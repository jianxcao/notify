<script setup lang="ts">
withDefaults(
  defineProps<{
    interactive?: boolean
    padding?: 'none' | 'sm' | 'md' | 'lg'
    glass?: boolean
  }>(),
  {
    interactive: false,
    padding: 'md',
    glass: false,
  }
)
</script>

<template>
  <div
    class="ui-card glass-surface"
    :class="[
      `ui-card--pad-${padding}`,
      {
        'ui-card--interactive': interactive,
        'force-glass': glass,
      },
    ]"
  >
    <div v-if="$slots.header" class="ui-card__header">
      <slot name="header" />
    </div>
    <div class="ui-card__body">
      <slot />
    </div>
    <div v-if="$slots.footer" class="ui-card__footer">
      <slot name="footer" />
    </div>
  </div>
</template>

<style scoped>
.ui-card {
  position: relative;
  display: flex;
  flex-direction: column;
  border-radius: var(--radius-lg);
  min-width: 0;
  transition:
    transform var(--duration-normal) var(--ease-out),
    border-color var(--duration-fast) var(--ease-standard),
    box-shadow var(--duration-normal) var(--ease-out),
    background-color var(--duration-fast) var(--ease-standard);
}

.ui-card--interactive {
  cursor: pointer;
}

.ui-card--interactive:hover {
  transform: translateY(-2px);
  border-color: var(--border-strong);
  box-shadow: var(--shadow-md);
}

html[data-glass='true'] .ui-card--interactive:hover {
  box-shadow: var(--glass-specular), var(--shadow-md);
}

.ui-card--pad-none .ui-card__body {
  padding: 0;
}

.ui-card--pad-sm .ui-card__body {
  padding: 14px;
}

.ui-card--pad-md .ui-card__body {
  padding: 20px;
}

.ui-card--pad-lg .ui-card__body {
  padding: 26px;
}

.ui-card__header {
  padding: 16px 20px;
  border-bottom: 1px solid var(--border-subtle);
}

.ui-card--pad-sm .ui-card__header {
  padding: 12px 14px;
}

.ui-card__body {
  flex: 1 1 auto;
  min-width: 0;
}

.ui-card__footer {
  padding: 14px 20px;
  border-top: 1px solid var(--border-subtle);
  background: color-mix(in srgb, var(--bg-subtle) 45%, transparent);
  border-bottom-left-radius: var(--radius-lg);
  border-bottom-right-radius: var(--radius-lg);
}

@media (max-width: 639px) {
  .ui-card--pad-md .ui-card__body {
    padding: 16px;
  }
  .ui-card--pad-lg .ui-card__body {
    padding: 18px;
  }
  .ui-card__header,
  .ui-card__footer {
    padding-left: 16px;
    padding-right: 16px;
  }
}
</style>
