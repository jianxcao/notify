<script setup lang="ts">
import { useUiStore, type ToastType } from '@/store/ui'
import UiIcon from './UiIcon.vue'

const uiStore = useUiStore()

const ICON_MAP: Record<ToastType, string> = {
  success: 'success',
  error: 'error',
  warning: 'warning',
  info: 'info',
}
</script>

<template>
  <Teleport to="body">
    <div class="ui-toast-host" aria-live="polite" aria-atomic="false">
      <TransitionGroup name="ui-toast">
        <div
          v-for="item in uiStore.toasts"
          :key="item.id"
          class="ui-toast glass-elevated"
          :class="[`ui-toast--${item.type}`]"
          :role="item.type === 'error' ? 'alert' : 'status'"
          @mouseenter="uiStore.pauseToast(item.id)"
          @mouseleave="uiStore.resumeToast(item.id)"
        >
          <span class="ui-toast__icon">
            <UiIcon :name="ICON_MAP[item.type]" :size="19" />
          </span>

          <div class="ui-toast__body">
            <div v-if="item.title" class="ui-toast__title">{{ item.title }}</div>
            <div class="ui-toast__msg">{{ item.message }}</div>
          </div>

          <button
            type="button"
            class="ui-toast__close"
            aria-label="关闭通知"
            @click="uiStore.dismissToast(item.id)"
          >
            <UiIcon name="close" :size="15" />
          </button>
        </div>
      </TransitionGroup>
    </div>
  </Teleport>
</template>

<style scoped>
.ui-toast-host {
  position: fixed;
  top: calc(14px + var(--safe-top));
  left: 50%;
  right: auto;
  transform: translateX(-50%);
  z-index: var(--z-toast);
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 10px;
  width: min(380px, calc(100vw - 24px));
  pointer-events: none;
}

.ui-toast {
  pointer-events: auto;
  display: flex;
  align-items: flex-start;
  gap: 11px;
  width: 100%;
  padding: 12px 14px;
  border-radius: var(--radius-md);
}

.ui-toast__icon {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  margin-top: 1px;
  flex-shrink: 0;
}

.ui-toast--success .ui-toast__icon {
  color: var(--color-success);
}

.ui-toast--error .ui-toast__icon {
  color: var(--color-danger);
}

.ui-toast--warning .ui-toast__icon {
  color: var(--color-warning);
}

.ui-toast--info .ui-toast__icon {
  color: var(--color-info);
}

.ui-toast__body {
  flex: 1 1 auto;
  min-width: 0;
}

.ui-toast__title {
  font-size: 13.5px;
  font-weight: 650;
  color: var(--text-primary);
  margin-bottom: 2px;
}

.ui-toast__msg {
  font-size: 13.5px;
  font-weight: 500;
  color: var(--text-primary);
  line-height: 1.45;
  word-break: break-word;
}

.ui-toast__close {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 26px;
  height: 26px;
  margin: -2px -4px -2px 0;
  border: none;
  border-radius: 7px;
  background: transparent;
  color: var(--text-muted);
  flex-shrink: 0;
}

.ui-toast__close:hover {
  background: var(--bg-hover);
  color: var(--text-primary);
}

.ui-toast-enter-active,
.ui-toast-leave-active {
  transition:
    transform var(--duration-normal) var(--ease-spring),
    opacity var(--duration-normal) var(--ease-out);
}

.ui-toast-enter-from {
  opacity: 0;
  transform: translateY(-12px) scale(0.96);
}

.ui-toast-leave-to {
  opacity: 0;
  transform: translateY(-10px) scale(0.96);
}
</style>
