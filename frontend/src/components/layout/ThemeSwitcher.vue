<script setup lang="ts">
import { computed, ref } from 'vue'
import { useThemeStore, type ThemeId, type ThemeMeta } from '@/store/theme'
import { UiBadge, UiIcon, UiModal, UiSwitch } from '@/components/ui'

withDefaults(
  defineProps<{
    compact?: boolean
  }>(),
  {
    compact: false,
  }
)

const themeStore = useThemeStore()
const studioOpen = ref(false)

const groups = computed(() => {
  const glass = themeStore.themes.filter((t) => t.group === 'glass')
  const light = themeStore.themes.filter((t) => t.group === 'light')
  const dark = themeStore.themes.filter((t) => t.group === 'dark')
  return [
    { key: 'glass', title: 'Apple 液态玻璃', badge: 'iOS 26 折射', items: glass },
    { key: 'light', title: '浅色主题', badge: '高对比日间', items: light },
    { key: 'dark', title: '深色主题', badge: '工程暗色', items: dark },
  ]
})

const triggerIcon = computed(() => {
  if (themeStore.isGlass) {
    return 'sparkles'
  }
  return themeStore.isDark ? 'moon' : 'sun'
})

function onFollowSystemChange(enabled: boolean) {
  if (enabled) {
    themeStore.setSystemMode()
  } else {
    themeStore.setTheme(themeStore.resolvedTheme)
  }
}

function selectTheme(item: ThemeMeta) {
  themeStore.setTheme(item.id as ThemeId)
}

function open() {
  studioOpen.value = true
}

defineExpose({ open })
</script>

<template>
  <button
    type="button"
    class="theme-trigger"
    :class="{ 'theme-trigger--compact': compact }"
    aria-label="打开主题与外观工作室"
    title="切换主题与外观"
    @click="studioOpen = true"
  >
    <span
      class="theme-trigger__swatch"
      :style="{ background: themeStore.currentThemeMeta.swatches.accent }"
      aria-hidden="true"
    />
    <UiIcon :name="triggerIcon" :size="16" />
    <span v-if="!compact" class="theme-trigger__name">
      {{
        themeStore.mode === 'system'
          ? `跟随系统 · ${themeStore.currentThemeMeta.shortName}`
          : themeStore.currentThemeMeta.shortName
      }}
    </span>
  </button>

  <UiModal
    v-model="studioOpen"
    title="外观与液态玻璃主题"
    subtitle="6 款精密调校主题，支持跟随系统自动切换浅色与深色模式"
    size="md"
    hide-footer
  >
    <div class="theme-studio">
      <!-- Follow System Banner -->
      <div class="theme-studio__system">
        <UiSwitch
          :model-value="themeStore.mode === 'system'"
          label="跟随系统深浅色"
          description="根据操作系统外观自动切换偏好的浅色或深色主题"
          @update:model-value="onFollowSystemChange"
        />

        <button
          type="button"
          class="theme-studio__quick-flip"
          :aria-label="themeStore.isDark ? '切换为浅色外观' : '切换为深色外观'"
          @click="themeStore.toggleDark()"
        >
          <UiIcon :name="themeStore.isDark ? 'sun' : 'moon'" :size="15" />
          <span>{{ themeStore.isDark ? '切换浅色' : '切换深色' }}</span>
        </button>
      </div>

      <!-- Theme Groups -->
      <section v-for="group in groups" :key="group.key" class="theme-group">
        <div class="theme-group__head">
          <h3 class="theme-group__title">{{ group.title }}</h3>
          <UiBadge size="sm" :variant="group.key === 'glass' ? 'primary' : 'neutral'">
            {{ group.badge }}
          </UiBadge>
        </div>

        <div class="theme-grid">
          <button
            v-for="item in group.items"
            :key="item.id"
            type="button"
            class="theme-card"
            :class="{
              'theme-card--active': themeStore.resolvedTheme === item.id,
            }"
            :aria-pressed="themeStore.resolvedTheme === item.id"
            @click="selectTheme(item)"
          >
            <!-- Miniature Live Visual Preview -->
            <div class="theme-card__preview" :style="{ background: item.swatches.canvas }">
              <div
                class="theme-card__window"
                :class="{ 'theme-card__window--glass': item.isGlass }"
                :style="{
                  background: item.swatches.surface,
                  borderColor: item.isDark
                    ? 'rgba(255, 255, 255, 0.18)'
                    : 'rgba(15, 23, 42, 0.12)',
                }"
              >
                <div class="theme-card__dots">
                  <span :style="{ background: item.swatches.accent }" />
                  <span :style="{ background: item.swatches.secondary }" />
                </div>
                <div class="theme-card__lines">
                  <span
                    class="theme-card__line-primary"
                    :style="{ background: item.swatches.ink }"
                  />
                  <span
                    class="theme-card__line-sub"
                    :style="{ background: item.swatches.ink, opacity: 0.42 }"
                  />
                </div>
                <div
                  class="theme-card__pill"
                  :style="{ background: item.swatches.accent }"
                />
              </div>

              <span
                v-if="themeStore.resolvedTheme === item.id"
                class="theme-card__check"
                aria-hidden="true"
              >
                <UiIcon name="check" :size="13" />
              </span>
            </div>

            <div class="theme-card__info">
              <div class="theme-card__name-row">
                <span class="theme-card__name">{{ item.name }}</span>
              </div>
              <p class="theme-card__desc">{{ item.description }}</p>
            </div>
          </button>
        </div>
      </section>
    </div>
  </UiModal>
</template>

<style scoped>
.theme-trigger {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  min-height: 38px;
  padding: 6px 12px;
  border-radius: 999px;
  border: 1px solid var(--border-default);
  background: var(--bg-surface);
  color: var(--text-primary);
  font-size: 13px;
  font-weight: 550;
  transition:
    background-color var(--duration-fast) var(--ease-standard),
    border-color var(--duration-fast) var(--ease-standard),
    transform var(--duration-fast) var(--ease-out);
}

.theme-trigger:hover {
  background: var(--bg-hover);
  border-color: var(--border-strong);
  transform: translateY(-1px);
}

.theme-trigger--compact {
  padding: 6px 10px;
  min-width: 44px;
  min-height: 44px;
  justify-content: center;
}

.theme-trigger__swatch {
  width: 9px;
  height: 9px;
  border-radius: 999px;
  flex-shrink: 0;
}

.theme-trigger__name {
  max-width: 150px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

@media (max-width: 767px) {
  .theme-trigger {
    min-height: 44px;
    min-width: 44px;
  }
}

.theme-studio {
  display: flex;
  flex-direction: column;
  gap: 18px;
}

.theme-studio__system {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 12px;
  padding: 12px 14px;
  border-radius: var(--radius-md);
  background: var(--bg-subtle);
  border: 1px solid var(--border-subtle);
}

.theme-studio__quick-flip {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  min-height: 36px;
  padding: 6px 12px;
  border-radius: var(--radius-sm);
  border: 1px solid var(--border-default);
  background: var(--bg-surface);
  color: var(--text-primary);
  font-size: 12.5px;
  font-weight: 600;
}

.theme-studio__quick-flip:hover {
  background: var(--bg-hover);
}

.theme-group {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.theme-group__head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.theme-group__title {
  font-size: 13px;
  font-weight: 650;
  color: var(--text-secondary);
}

.theme-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 10px;
}

@media (max-width: 520px) {
  .theme-grid {
    grid-template-columns: minmax(0, 1fr);
  }
}

.theme-card {
  display: flex;
  flex-direction: column;
  gap: 9px;
  padding: 9px;
  text-align: left;
  border-radius: var(--radius-md);
  border: 1.5px solid var(--border-subtle);
  background: var(--bg-surface);
  transition:
    border-color var(--duration-fast) var(--ease-standard),
    transform var(--duration-fast) var(--ease-out),
    box-shadow var(--duration-fast) var(--ease-standard);
}

.theme-card:hover {
  border-color: var(--border-strong);
  transform: translateY(-1px);
}

.theme-card--active {
  border-color: var(--accent-primary);
  box-shadow: 0 0 0 3px var(--accent-primary-soft);
}

.theme-card__preview {
  position: relative;
  height: 68px;
  border-radius: 10px;
  padding: 9px 11px;
  display: flex;
  align-items: center;
  overflow: hidden;
  border: 1px solid var(--border-subtle);
}

.theme-card__window {
  width: 100%;
  height: 100%;
  border-radius: 8px;
  border: 1px solid;
  padding: 7px 9px;
  display: flex;
  flex-direction: column;
  justify-content: space-between;
  position: relative;
}

.theme-card__window--glass {
  -webkit-backdrop-filter: blur(10px) saturate(160%);
  backdrop-filter: blur(10px) saturate(160%);
  box-shadow: inset 0 1px 0 rgba(255, 255, 255, 0.55);
}

.theme-card__dots {
  display: flex;
  gap: 4px;
}

.theme-card__dots span {
  width: 6px;
  height: 6px;
  border-radius: 999px;
}

.theme-card__lines {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.theme-card__line-primary {
  width: 58%;
  height: 4px;
  border-radius: 999px;
}

.theme-card__line-sub {
  width: 38%;
  height: 3px;
  border-radius: 999px;
}

.theme-card__pill {
  position: absolute;
  right: 8px;
  bottom: 7px;
  width: 22px;
  height: 8px;
  border-radius: 999px;
}

.theme-card__check {
  position: absolute;
  top: 6px;
  right: 6px;
  width: 22px;
  height: 22px;
  border-radius: 999px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  background: var(--accent-primary);
  color: var(--accent-on-primary);
  box-shadow: 0 2px 6px rgba(0, 0, 0, 0.25);
}

.theme-card__info {
  display: flex;
  flex-direction: column;
  gap: 2px;
  padding: 0 2px;
}

.theme-card__name {
  font-size: 13px;
  font-weight: 650;
  color: var(--text-primary);
}

.theme-card__desc {
  font-size: 11.5px;
  color: var(--text-muted);
  line-height: 1.38;
}
</style>
