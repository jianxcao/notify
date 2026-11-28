<script setup lang="ts">
import UiIcon from './UiIcon.vue'

withDefaults(
  defineProps<{
    icon?: string
    title: string
    description?: string
  }>(),
  {
    icon: 'layers',
  }
)
</script>

<template>
  <div class="ui-empty">
    <div class="ui-empty__icon-ring" aria-hidden="true">
      <UiIcon :name="icon" :size="26" />
    </div>
    <h3 class="ui-empty__title">{{ title }}</h3>
    <p v-if="description" class="ui-empty__desc">{{ description }}</p>
    <div v-if="$slots.action || $slots.default" class="ui-empty__actions">
      <slot name="action" />
      <slot />
    </div>
  </div>
</template>

<style scoped>
.ui-empty {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  text-align: center;
  padding: 40px 20px;
  gap: 10px;
}

.ui-empty__icon-ring {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 56px;
  height: 56px;
  border-radius: 16px;
  background: var(--accent-primary-soft);
  color: var(--accent-primary);
  border: 1px solid color-mix(in srgb, var(--accent-primary) 20%, transparent);
  margin-bottom: 4px;
}

.ui-empty__title {
  font-size: 16px;
  font-weight: 600;
  color: var(--text-primary);
}

.ui-empty__desc {
  max-width: 420px;
  font-size: 13.5px;
  color: var(--text-muted);
  line-height: 1.55;
}

.ui-empty__actions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: center;
  gap: 10px;
  margin-top: 8px;
}
</style>
