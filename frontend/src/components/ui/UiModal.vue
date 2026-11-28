<script lang="ts">
let openModalCount = 0

function lockBodyScroll() {
  if (typeof document === 'undefined') {
    return
  }
  openModalCount++
  if (openModalCount === 1) {
    document.body.style.overflow = 'hidden'
  }
}

function unlockBodyScroll() {
  if (typeof document === 'undefined') {
    return
  }
  openModalCount = Math.max(0, openModalCount - 1)
  if (openModalCount === 0) {
    document.body.style.overflow = ''
  }
}
</script>

<script setup lang="ts">
import { onBeforeUnmount, useId, watch } from 'vue'
import UiIcon from './UiIcon.vue'

const props = withDefaults(
  defineProps<{
    modelValue: boolean
    title?: string
    subtitle?: string
    size?: 'sm' | 'md' | 'lg' | 'xl' | 'full'
    persistent?: boolean
    hideFooter?: boolean
  }>(),
  {
    size: 'md',
    persistent: false,
    hideFooter: false,
  }
)

const emit = defineEmits<{
  'update:modelValue': [value: boolean]
  close: []
}>()

const titleId = useId()
let hasLockedScroll = false

function requestClose() {
  emit('update:modelValue', false)
  emit('close')
}

function handleBackdropClick() {
  if (!props.persistent) {
    requestClose()
  }
}

function handleKeydown(e: KeyboardEvent) {
  if (e.key === 'Escape' && props.modelValue && !props.persistent) {
    e.stopPropagation()
    requestClose()
  }
}

watch(
  () => props.modelValue,
  (isOpen) => {
    if (typeof window === 'undefined') {
      return
    }
    if (isOpen && !hasLockedScroll) {
      lockBodyScroll()
      hasLockedScroll = true
      window.addEventListener('keydown', handleKeydown)
    } else if (!isOpen && hasLockedScroll) {
      unlockBodyScroll()
      hasLockedScroll = false
      window.removeEventListener('keydown', handleKeydown)
    }
  },
  { immediate: true }
)

onBeforeUnmount(() => {
  if (hasLockedScroll) {
    unlockBodyScroll()
    hasLockedScroll = false
  }
  if (typeof window !== 'undefined') {
    window.removeEventListener('keydown', handleKeydown)
  }
})
</script>

<template>
  <Teleport to="body">
    <Transition name="ui-modal-fade">
      <div
        v-if="modelValue"
        class="ui-modal-backdrop"
        @mousedown.self="handleBackdropClick"
      >
        <div
          class="ui-modal glass-elevated"
          :class="[`ui-modal--${size}`]"
          role="dialog"
          aria-modal="true"
          :aria-labelledby="title ? titleId : undefined"
          :aria-label="!title ? '对话框' : undefined"
        >
          <div class="ui-modal__sheet-grabber" aria-hidden="true" />

          <div v-if="title || subtitle || $slots.header" class="ui-modal__header">
            <slot name="header">
              <div class="ui-modal__titles">
                <h2 v-if="title" :id="titleId" class="ui-modal__title">{{ title }}</h2>
                <p v-if="subtitle" class="ui-modal__subtitle">{{ subtitle }}</p>
              </div>
            </slot>

            <button
              type="button"
              class="ui-modal__close"
              aria-label="关闭弹窗"
              @click="requestClose"
            >
              <UiIcon name="close" :size="18" />
            </button>
          </div>

          <div class="ui-modal__body">
            <slot />
          </div>

          <div v-if="!hideFooter && $slots.footer" class="ui-modal__footer">
            <slot name="footer" />
          </div>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<style scoped>
.ui-modal-backdrop {
  position: fixed;
  inset: 0;
  z-index: var(--z-modal);
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 20px;
  background: var(--bg-overlay);
  -webkit-backdrop-filter: blur(6px);
  backdrop-filter: blur(6px);
}

.ui-modal {
  position: relative;
  display: flex;
  flex-direction: column;
  width: 100%;
  max-height: calc(100dvh - 40px);
  border-radius: var(--radius-xl);
  overflow: hidden;
  color: var(--text-primary);
}

.ui-modal--sm {
  max-width: 420px;
}

.ui-modal--md {
  max-width: 560px;
}

.ui-modal--lg {
  max-width: 760px;
}

.ui-modal--xl {
  max-width: 1060px;
}

.ui-modal--full {
  max-width: calc(100vw - 32px);
  height: calc(100dvh - 32px);
}

.ui-modal__sheet-grabber {
  display: none;
}

.ui-modal__header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  padding: 18px 22px 14px;
  border-bottom: 1px solid var(--border-subtle);
  flex-shrink: 0;
}

.ui-modal__titles {
  min-width: 0;
}

.ui-modal__title {
  font-size: 17px;
  font-weight: 650;
  color: var(--text-primary);
  line-height: 1.35;
}

.ui-modal__subtitle {
  margin-top: 3px;
  font-size: 13px;
  color: var(--text-muted);
  line-height: 1.45;
}

.ui-modal__close {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 36px;
  height: 36px;
  margin: -4px -6px -4px 0;
  border: none;
  border-radius: var(--radius-sm);
  background: transparent;
  color: var(--text-muted);
  flex-shrink: 0;
  transition:
    background-color var(--duration-fast) var(--ease-standard),
    color var(--duration-fast) var(--ease-standard);
}

.ui-modal__close:hover {
  background: var(--bg-hover);
  color: var(--text-primary);
}

.ui-modal__body {
  flex: 1 1 auto;
  overflow-y: auto;
  overflow-x: hidden;
  padding: 20px 22px;
  min-height: 0;
}

.ui-modal__footer {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  flex-wrap: wrap;
  gap: 10px;
  padding: 14px 22px;
  border-top: 1px solid var(--border-subtle);
  background: color-mix(in srgb, var(--bg-subtle) 48%, transparent);
  flex-shrink: 0;
}

/* Mobile Bottom-Sheet Presentation (< 640px) */
@media (max-width: 639px) {
  .ui-modal-backdrop {
    align-items: flex-end;
    padding: 0;
  }

  .ui-modal,
  .ui-modal--sm,
  .ui-modal--md,
  .ui-modal--lg,
  .ui-modal--xl,
  .ui-modal--full {
    max-width: 100%;
    width: 100%;
    max-height: 92dvh;
    border-radius: 22px 22px 0 0;
    border-bottom: none;
  }

  .ui-modal__sheet-grabber {
    display: block;
    width: 38px;
    height: 4px;
    border-radius: 999px;
    background: var(--border-strong);
    margin: 9px auto 2px;
    flex-shrink: 0;
  }

  .ui-modal__header {
    padding: 12px 16px 12px;
  }

  .ui-modal__close {
    width: 44px;
    height: 44px;
  }

  .ui-modal__body {
    padding: 16px;
  }

  .ui-modal__footer {
    padding: 12px 16px calc(12px + var(--safe-bottom));
  }
}

/* Transitions */
.ui-modal-fade-enter-active,
.ui-modal-fade-leave-active {
  transition: opacity var(--duration-normal) var(--ease-out);
}

.ui-modal-fade-enter-active .ui-modal,
.ui-modal-fade-leave-active .ui-modal {
  transition:
    transform var(--duration-normal) var(--ease-spring),
    opacity var(--duration-normal) var(--ease-out);
}

.ui-modal-fade-enter-from,
.ui-modal-fade-leave-to {
  opacity: 0;
}

.ui-modal-fade-enter-from .ui-modal,
.ui-modal-fade-leave-to .ui-modal {
  transform: scale(0.96) translateY(10px);
}

@media (max-width: 639px) {
  .ui-modal-fade-enter-from .ui-modal,
  .ui-modal-fade-leave-to .ui-modal {
    transform: translateY(100%);
  }
}
</style>
