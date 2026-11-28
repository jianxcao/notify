<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref, useId, watch } from 'vue'
import UiIcon from './UiIcon.vue'

export interface SelectOptionItem {
  title: string
  value: any
  subtitle?: string
  disabled?: boolean
}

const props = withDefaults(
  defineProps<{
    modelValue?: any
    items: Array<SelectOptionItem | string>
    label?: string
    placeholder?: string
    hint?: string
    error?: string
    multiple?: boolean
    clearable?: boolean
    disabled?: boolean
    required?: boolean
    ariaLabel?: string
  }>(),
  {
    items: () => [],
    placeholder: '请选择',
    multiple: false,
    clearable: false,
    disabled: false,
    required: false,
  }
)

const emit = defineEmits<{
  'update:modelValue': [value: any]
}>()

const selectId = useId()
const labelId = useId()
const listboxId = useId()

const isOpen = ref(false)
const activeIndex = ref(-1)
const triggerRef = ref<HTMLElement | null>(null)
const dropdownRef = ref<HTMLElement | null>(null)

const dropdownStyle = ref<Record<string, string>>({})

const normalizedItems = computed<SelectOptionItem[]>(() => {
  return (props.items || []).map((raw) => {
    if (typeof raw === 'string') {
      return { title: raw, value: raw }
    }
    return {
      title: String(raw.title ?? raw.value ?? ''),
      value: raw.value,
      subtitle: raw.subtitle,
      disabled: raw.disabled,
    }
  })
})

const selectedValues = computed<any[]>(() => {
  if (props.multiple) {
    return Array.isArray(props.modelValue) ? props.modelValue : []
  }
  if (props.modelValue === undefined || props.modelValue === null || props.modelValue === '') {
    return []
  }
  return [props.modelValue]
})

const selectedOptions = computed<SelectOptionItem[]>(() => {
  return selectedValues.value.map((val) => {
    const found = normalizedItems.value.find((item) => item.value === val)
    return found || { title: String(val), value: val }
  })
})

const hasSelection = computed(() => selectedValues.value.length > 0)

function isSelected(val: any): boolean {
  return selectedValues.value.some((v) => v === val)
}

function updateDropdownPosition() {
  if (!triggerRef.value || typeof window === 'undefined') {
    return
  }
  const rect = triggerRef.value.getBoundingClientRect()
  const viewportHeight = window.innerHeight
  const spaceBelow = viewportHeight - rect.bottom - 12
  const spaceAbove = rect.top - 12
  const openUpward = spaceBelow < 200 && spaceAbove > spaceBelow
  const maxHeight = Math.max(150, Math.min(280, openUpward ? spaceAbove : spaceBelow))

  const left = Math.max(8, Math.min(rect.left, window.innerWidth - rect.width - 8))
  const width = Math.min(rect.width, window.innerWidth - 16)

  if (openUpward) {
    dropdownStyle.value = {
      position: 'fixed',
      left: `${left}px`,
      bottom: `${viewportHeight - rect.top + 6}px`,
      width: `${width}px`,
      maxHeight: `${maxHeight}px`,
    }
  } else {
    dropdownStyle.value = {
      position: 'fixed',
      left: `${left}px`,
      top: `${rect.bottom + 6}px`,
      width: `${width}px`,
      maxHeight: `${maxHeight}px`,
    }
  }
}

function openDropdown() {
  if (props.disabled) {
    return
  }
  isOpen.value = true
  const firstSelectedIdx = normalizedItems.value.findIndex((i) => isSelected(i.value) && !i.disabled)
  activeIndex.value =
    firstSelectedIdx >= 0
      ? firstSelectedIdx
      : normalizedItems.value.findIndex((i) => !i.disabled)
  nextTick(() => {
    updateDropdownPosition()
  })
}

function closeDropdown() {
  isOpen.value = false
  activeIndex.value = -1
}

function toggleDropdown() {
  if (isOpen.value) {
    closeDropdown()
  } else {
    openDropdown()
  }
}

function toggleOption(option: SelectOptionItem) {
  if (option.disabled || props.disabled) {
    return
  }
  if (props.multiple) {
    const current = Array.isArray(props.modelValue) ? [...props.modelValue] : []
    const idx = current.findIndex((v) => v === option.value)
    if (idx >= 0) {
      current.splice(idx, 1)
    } else {
      current.push(option.value)
    }
    emit('update:modelValue', current)
    nextTick(updateDropdownPosition)
  } else {
    emit('update:modelValue', option.value)
    closeDropdown()
    triggerRef.value?.focus()
  }
}

function removeChip(val: any) {
  if (props.disabled || !props.multiple) {
    return
  }
  const current = Array.isArray(props.modelValue) ? props.modelValue.filter((v) => v !== val) : []
  emit('update:modelValue', current)
  if (isOpen.value) {
    nextTick(updateDropdownPosition)
  }
}

function clearSelection() {
  if (props.disabled) {
    return
  }
  emit('update:modelValue', props.multiple ? [] : '')
}

function onTriggerKeydown(e: KeyboardEvent) {
  if (props.disabled) {
    return
  }
  if (e.key === 'Escape') {
    if (isOpen.value) {
      e.preventDefault()
      e.stopPropagation()
      closeDropdown()
    }
    return
  }
  if (e.key === 'Enter' || e.key === ' ') {
    e.preventDefault()
    if (!isOpen.value) {
      openDropdown()
    } else if (activeIndex.value >= 0 && normalizedItems.value[activeIndex.value]) {
      toggleOption(normalizedItems.value[activeIndex.value])
    }
    return
  }
  if (e.key === 'ArrowDown') {
    e.preventDefault()
    if (!isOpen.value) {
      openDropdown()
      return
    }
    const len = normalizedItems.value.length
    if (len === 0) {
      return
    }
    for (let step = 1; step <= len; step++) {
      const idx = (activeIndex.value + step + len) % len
      if (!normalizedItems.value[idx].disabled) {
        activeIndex.value = idx
        break
      }
    }
    return
  }
  if (e.key === 'ArrowUp') {
    e.preventDefault()
    if (!isOpen.value) {
      openDropdown()
      return
    }
    const len = normalizedItems.value.length
    if (len === 0) {
      return
    }
    for (let step = 1; step <= len; step++) {
      const idx = (activeIndex.value - step + len) % len
      if (!normalizedItems.value[idx].disabled) {
        activeIndex.value = idx
        break
      }
    }
  }
}

function handleDocumentPointerDown(e: MouseEvent) {
  if (!isOpen.value) {
    return
  }
  const target = e.target as Node | null
  if (!target) {
    return
  }
  if (triggerRef.value?.contains(target) || dropdownRef.value?.contains(target)) {
    return
  }
  closeDropdown()
}

function handleWindowLayoutChange() {
  if (isOpen.value) {
    updateDropdownPosition()
  }
}

watch(isOpen, (open) => {
  if (typeof window === 'undefined') {
    return
  }
  if (open) {
    document.addEventListener('mousedown', handleDocumentPointerDown, true)
    window.addEventListener('resize', handleWindowLayoutChange)
    window.addEventListener('scroll', handleWindowLayoutChange, true)
  } else {
    document.removeEventListener('mousedown', handleDocumentPointerDown, true)
    window.removeEventListener('resize', handleWindowLayoutChange)
    window.removeEventListener('scroll', handleWindowLayoutChange, true)
  }
})

onBeforeUnmount(() => {
  if (typeof window !== 'undefined') {
    document.removeEventListener('mousedown', handleDocumentPointerDown, true)
    window.removeEventListener('resize', handleWindowLayoutChange)
    window.removeEventListener('scroll', handleWindowLayoutChange, true)
  }
})
</script>

<template>
  <div class="ui-field" :class="{ 'ui-field--error': Boolean(error), 'ui-field--disabled': disabled }">
    <label v-if="label" :id="labelId" class="ui-field__label" @click="toggleDropdown">
      <span>{{ label }}</span>
      <span v-if="required" class="ui-field__required" aria-hidden="true">*</span>
    </label>

    <div
      :id="selectId"
      ref="triggerRef"
      role="combobox"
      :tabindex="disabled ? -1 : 0"
      :aria-expanded="isOpen"
      aria-haspopup="listbox"
      :aria-controls="listboxId"
      :aria-labelledby="label ? labelId : undefined"
      :aria-label="!label ? ariaLabel || placeholder : undefined"
      :aria-disabled="disabled || undefined"
      :aria-invalid="Boolean(error) || undefined"
      class="ui-select"
      :class="{
        'ui-select--open': isOpen,
        'ui-select--multiple': multiple,
      }"
      @click="toggleDropdown"
      @keydown="onTriggerKeydown"
    >
      <div class="ui-select__content">
        <template v-if="multiple && hasSelection">
          <div class="ui-select__chips">
            <span
              v-for="chip in selectedOptions"
              :key="String(chip.value)"
              class="ui-select__chip"
            >
              <span class="ui-select__chip-text">{{ chip.title }}</span>
              <button
                v-if="!disabled"
                type="button"
                class="ui-select__chip-remove"
                :aria-label="`移除 ${chip.title}`"
                @click.stop="removeChip(chip.value)"
              >
                <UiIcon name="close" :size="12" />
              </button>
            </span>
          </div>
        </template>

        <template v-else-if="!multiple && hasSelection">
          <span class="ui-select__single">{{ selectedOptions[0]?.title }}</span>
        </template>

        <span v-else class="ui-select__placeholder">{{ placeholder }}</span>
      </div>

      <div class="ui-select__indicators">
        <button
          v-if="clearable && hasSelection && !disabled"
          type="button"
          class="ui-select__clear"
          aria-label="清空已选项"
          @click.stop="clearSelection"
        >
          <UiIcon name="close" :size="14" />
        </button>
        <UiIcon
          name="chevron-down"
          :size="16"
          class="ui-select__arrow"
          :class="{ 'ui-select__arrow--open': isOpen }"
        />
      </div>
    </div>

    <Teleport to="body">
      <div
        v-if="isOpen"
        :id="listboxId"
        ref="dropdownRef"
        role="listbox"
        :aria-multiselectable="multiple || undefined"
        class="ui-select-dropdown glass-elevated"
        :style="dropdownStyle"
      >
        <div v-if="normalizedItems.length === 0" class="ui-select-dropdown__empty">
          暂无可选项
        </div>

        <div
          v-for="(item, idx) in normalizedItems"
          :key="`${idx}-${String(item.value)}`"
          role="option"
          :aria-selected="isSelected(item.value)"
          :aria-disabled="item.disabled || undefined"
          class="ui-select-option"
          :class="{
            'ui-select-option--selected': isSelected(item.value),
            'ui-select-option--active': idx === activeIndex,
            'ui-select-option--disabled': item.disabled,
          }"
          @mouseenter="activeIndex = idx"
          @click.stop="toggleOption(item)"
        >
          <div class="ui-select-option__text">
            <span class="ui-select-option__title">{{ item.title }}</span>
            <span v-if="item.subtitle" class="ui-select-option__subtitle">{{ item.subtitle }}</span>
          </div>
          <span v-if="isSelected(item.value)" class="ui-select-option__check">
            <UiIcon name="check" :size="15" />
          </span>
        </div>
      </div>
    </Teleport>

    <p v-if="error" class="ui-field__error" role="alert">{{ error }}</p>
    <p v-else-if="hint" class="ui-field__hint">{{ hint }}</p>
  </div>
</template>

<style scoped>
.ui-field {
  display: flex;
  flex-direction: column;
  gap: 6px;
  min-width: 0;
  width: 100%;
}

.ui-field__label {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  font-size: 13px;
  font-weight: 600;
  color: var(--text-secondary);
  cursor: pointer;
}

.ui-field__required {
  color: var(--color-danger);
}

.ui-select {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  width: 100%;
  min-height: 40px;
  padding: 6px 10px 6px 12px;
  background: var(--bg-input);
  border: 1px solid var(--border-default);
  border-radius: var(--radius-sm);
  cursor: pointer;
  user-select: none;
  transition:
    border-color var(--duration-fast) var(--ease-standard),
    box-shadow var(--duration-fast) var(--ease-standard);
}

.ui-select:hover:not([aria-disabled='true']):not(.ui-select--open) {
  border-color: var(--border-strong);
}

.ui-select--open,
.ui-select:focus-visible {
  border-color: var(--border-focus);
  box-shadow: 0 0 0 3px var(--accent-primary-soft);
  outline: none;
}

.ui-field--disabled .ui-select {
  opacity: 0.58;
  cursor: not-allowed;
  background: var(--bg-subtle);
}

.ui-field--error .ui-select {
  border-color: var(--color-danger);
}

.ui-select__content {
  flex: 1 1 auto;
  min-width: 0;
  display: flex;
  align-items: center;
}

.ui-select__single {
  font-size: 14px;
  color: var(--text-primary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.ui-select__placeholder {
  font-size: 14px;
  color: var(--text-muted);
  opacity: 0.78;
}

.ui-select__chips {
  display: flex;
  flex-wrap: wrap;
  gap: 5px;
}

.ui-select__chip {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  max-width: 100%;
  padding: 3px 6px 3px 9px;
  font-size: 12.5px;
  font-weight: 500;
  color: var(--accent-primary);
  background: var(--accent-primary-soft);
  border: 1px solid color-mix(in srgb, var(--accent-primary) 24%, transparent);
  border-radius: 999px;
}

.ui-select__chip-text {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.ui-select__chip-remove {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 18px;
  height: 18px;
  padding: 0;
  border: none;
  border-radius: 999px;
  background: transparent;
  color: currentColor;
}

.ui-select__chip-remove:hover {
  background: color-mix(in srgb, var(--accent-primary) 22%, transparent);
}

.ui-select__indicators {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  color: var(--text-muted);
  flex-shrink: 0;
}

.ui-select__clear {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 24px;
  height: 24px;
  border: none;
  border-radius: 6px;
  background: transparent;
  color: var(--text-muted);
}

.ui-select__clear:hover {
  background: var(--bg-hover);
  color: var(--text-primary);
}

.ui-select__arrow {
  transition: transform var(--duration-fast) var(--ease-out);
}

.ui-select__arrow--open {
  transform: rotate(180deg);
}

.ui-select-dropdown {
  z-index: 120;
  overflow-y: auto;
  padding: 5px;
  border-radius: var(--radius-md);
}

.ui-select-dropdown__empty {
  padding: 14px 12px;
  text-align: center;
  font-size: 13px;
  color: var(--text-muted);
}

.ui-select-option {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  min-height: 38px;
  padding: 7px 10px;
  border-radius: 9px;
  cursor: pointer;
  transition: background-color var(--duration-fast) var(--ease-standard);
}

.ui-select-option--active,
.ui-select-option:hover:not(.ui-select-option--disabled) {
  background: var(--bg-hover);
}

.ui-select-option--selected {
  background: var(--bg-active);
}

.ui-select-option--disabled {
  opacity: 0.45;
  cursor: not-allowed;
}

.ui-select-option__text {
  display: flex;
  flex-direction: column;
  min-width: 0;
}

.ui-select-option__title {
  font-size: 13.5px;
  font-weight: 500;
  color: var(--text-primary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.ui-select-option__subtitle {
  font-size: 11.5px;
  color: var(--text-muted);
}

.ui-select-option__check {
  color: var(--accent-primary);
  flex-shrink: 0;
}

.ui-field__hint {
  font-size: 12px;
  color: var(--text-muted);
}

.ui-field__error {
  font-size: 12px;
  font-weight: 500;
  color: var(--color-danger);
}

@media (max-width: 767px) {
  .ui-select {
    min-height: 44px;
  }
  .ui-select-option {
    min-height: 44px;
  }
}
</style>
