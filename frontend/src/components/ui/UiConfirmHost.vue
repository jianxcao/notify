<script setup lang="ts">
import { useUiStore } from '@/store/ui'
import UiButton from './UiButton.vue'
import UiIcon from './UiIcon.vue'
import UiModal from './UiModal.vue'

const uiStore = useUiStore()

function onModelChange(open: boolean) {
  if (!open && uiStore.confirmState.open) {
    uiStore.settleConfirm(false)
  }
}
</script>

<template>
  <UiModal
    :model-value="uiStore.confirmState.open"
    size="sm"
    @update:model-value="onModelChange"
  >
    <template #header>
      <div class="ui-confirm__header">
        <span
          class="ui-confirm__badge"
          :class="[`ui-confirm__badge--${uiStore.confirmState.variant}`]"
          aria-hidden="true"
        >
          <UiIcon
            :name="uiStore.confirmState.variant === 'danger' ? 'warning' : 'info'"
            :size="20"
          />
        </span>
        <h2 class="ui-confirm__title">{{ uiStore.confirmState.title }}</h2>
      </div>
    </template>

    <p class="ui-confirm__message">{{ uiStore.confirmState.message }}</p>

    <template #footer>
      <UiButton variant="secondary" @click="uiStore.settleConfirm(false)">
        {{ uiStore.confirmState.cancelText }}
      </UiButton>
      <UiButton
        :variant="uiStore.confirmState.variant === 'danger' ? 'danger' : 'primary'"
        @click="uiStore.settleConfirm(true)"
      >
        {{ uiStore.confirmState.confirmText }}
      </UiButton>
    </template>
  </UiModal>
</template>

<style scoped>
.ui-confirm__header {
  display: flex;
  align-items: center;
  gap: 11px;
  min-width: 0;
}

.ui-confirm__badge {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 36px;
  height: 36px;
  border-radius: 10px;
  flex-shrink: 0;
}

.ui-confirm__badge--danger {
  background: var(--color-danger-soft);
  color: var(--color-danger);
}

.ui-confirm__badge--primary {
  background: var(--accent-primary-soft);
  color: var(--accent-primary);
}

.ui-confirm__title {
  font-size: 16.5px;
  font-weight: 650;
  color: var(--text-primary);
}

.ui-confirm__message {
  font-size: 14px;
  line-height: 1.6;
  color: var(--text-secondary);
}
</style>
