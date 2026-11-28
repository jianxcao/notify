<script setup lang="ts">
import { onBeforeUnmount, ref } from 'vue'
import { copyToClipboard } from '@/common/utils'
import UiIcon from './UiIcon.vue'

const props = withDefaults(
  defineProps<{
    code: string
    language?: string
    label?: string
    maxHeight?: string
  }>(),
  {
    code: '',
    language: 'bash',
    maxHeight: '320px',
  }
)

const copied = ref(false)
let copyTimer: ReturnType<typeof setTimeout> | null = null

async function handleCopy() {
  const ok = await copyToClipboard(props.code || '')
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

onBeforeUnmount(() => {
  if (copyTimer) {
    clearTimeout(copyTimer)
  }
})
</script>

<template>
  <div class="ui-codeblock">
    <div class="ui-codeblock__bar">
      <div class="ui-codeblock__meta">
        <span v-if="label" class="ui-codeblock__label">{{ label }}</span>
        <span v-if="language" class="ui-codeblock__lang">{{ language }}</span>
      </div>
      <button
        type="button"
        class="ui-codeblock__copy"
        :class="{ 'ui-codeblock__copy--done': copied }"
        :aria-label="copied ? '已复制代码' : '复制代码'"
        @click="handleCopy"
      >
        <UiIcon :name="copied ? 'check' : 'copy'" :size="14" />
        <span>{{ copied ? '已复制' : '复制' }}</span>
      </button>
    </div>

    <pre class="ui-codeblock__pre" :style="{ maxHeight }"><code>{{ code }}</code></pre>
  </div>
</template>

<style scoped>
.ui-codeblock {
  display: flex;
  flex-direction: column;
  width: 100%;
  max-width: 100%;
  min-width: 0;
  border-radius: var(--radius-md);
  border: 1px solid var(--border-default);
  background: var(--bg-subtle);
  overflow: hidden;
}

.ui-codeblock__bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding: 7px 12px;
  border-bottom: 1px solid var(--border-subtle);
  background: color-mix(in srgb, var(--bg-surface) 65%, transparent);
}

.ui-codeblock__meta {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
}

.ui-codeblock__label {
  font-size: 12.5px;
  font-weight: 600;
  color: var(--text-secondary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.ui-codeblock__lang {
  font-family: var(--font-mono);
  font-size: 11px;
  text-transform: uppercase;
  padding: 1px 6px;
  border-radius: 5px;
  background: var(--bg-hover);
  color: var(--text-muted);
}

.ui-codeblock__copy {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  min-height: 28px;
  padding: 4px 10px;
  border: 1px solid var(--border-subtle);
  border-radius: 7px;
  background: var(--bg-surface);
  color: var(--text-secondary);
  font-size: 12px;
  font-weight: 550;
  flex-shrink: 0;
  transition:
    background-color var(--duration-fast) var(--ease-standard),
    color var(--duration-fast) var(--ease-standard),
    border-color var(--duration-fast) var(--ease-standard);
}

.ui-codeblock__copy:hover {
  background: var(--bg-hover);
  color: var(--text-primary);
  border-color: var(--border-strong);
}

.ui-codeblock__copy--done {
  color: var(--color-success);
  border-color: color-mix(in srgb, var(--color-success) 35%, transparent);
  background: var(--color-success-soft);
}

.ui-codeblock__pre {
  margin: 0;
  padding: 13px 14px;
  overflow: auto;
  font-family: var(--font-mono);
  font-size: 12.5px;
  line-height: 1.58;
  color: var(--text-primary);
  white-space: pre;
  tab-size: 2;
}
</style>
