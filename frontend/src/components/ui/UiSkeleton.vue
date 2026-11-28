<script setup lang="ts">
withDefaults(
  defineProps<{
    height?: string
    width?: string
    count?: number
    rounded?: string
  }>(),
  {
    height: '18px',
    width: '100%',
    count: 1,
    rounded: 'var(--radius-sm)',
  }
)
</script>

<template>
  <div class="ui-skeleton-list" aria-hidden="true">
    <div
      v-for="idx in count"
      :key="idx"
      class="ui-skeleton"
      :style="{
        height,
        width,
        borderRadius: rounded,
      }"
    />
  </div>
</template>

<style scoped>
.ui-skeleton-list {
  display: flex;
  flex-direction: column;
  gap: 10px;
  width: 100%;
}

.ui-skeleton {
  background: linear-gradient(
    90deg,
    var(--bg-subtle) 25%,
    var(--bg-hover) 50%,
    var(--bg-subtle) 75%
  );
  background-size: 200% 100%;
  animation: ui-shimmer 1.6s ease-in-out infinite;
}

@keyframes ui-shimmer {
  0% {
    background-position: 200% 0;
  }
  100% {
    background-position: -200% 0;
  }
}
</style>
