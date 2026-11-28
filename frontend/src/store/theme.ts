import { defineStore } from 'pinia'
import { computed, ref, watch } from 'vue'

export type ThemeId =
  | 'liquid-glass-light'
  | 'liquid-glass-dark'
  | 'daylight-studio'
  | 'warm-sand'
  | 'carbon-pro'
  | 'oled-midnight'

export type ThemeMode = 'system' | 'manual'

export interface ThemeMeta {
  id: ThemeId
  name: string
  shortName: string
  description: string
  group: 'glass' | 'light' | 'dark'
  groupLabel: string
  isDark: boolean
  isGlass: boolean
  themeColor: string
  swatches: {
    canvas: string
    surface: string
    accent: string
    secondary: string
    ink: string
  }
}

export const THEME_LIST: ThemeMeta[] = [
  {
    id: 'liquid-glass-light',
    name: 'Apple 液态玻璃 · 浅色',
    shortName: '液态浅色',
    description: '晴空珠光壁纸与高折射毛玻璃高光边缘',
    group: 'glass',
    groupLabel: 'Apple 液态玻璃',
    isDark: false,
    isGlass: true,
    themeColor: '#E6F1FA',
    swatches: {
      canvas: 'linear-gradient(135deg, #DCEBFA 0%, #EFF7FC 52%, #DEF4F0 100%)',
      surface: 'rgba(255, 255, 255, 0.78)',
      accent: '#0071E3',
      secondary: '#0D9488',
      ink: '#0F172A',
    },
  },
  {
    id: 'liquid-glass-dark',
    name: 'Apple 液态玻璃 · 深色',
    shortName: '液态深色',
    description: '深海黑曜石极光底幕与暗色折射内高光',
    group: 'glass',
    groupLabel: 'Apple 液态玻璃',
    isDark: true,
    isGlass: true,
    themeColor: '#060B14',
    swatches: {
      canvas: 'linear-gradient(135deg, #060B14 0%, #0A1929 52%, #071B1E 100%)',
      surface: 'rgba(18, 28, 46, 0.76)',
      accent: '#38BDF8',
      secondary: '#34D399',
      ink: '#F1F5F9',
    },
  },
  {
    id: 'daylight-studio',
    name: '极简昼白 · 浅色',
    shortName: '极简昼白',
    description: '建筑感冷灰白画布与 1px 精密线框',
    group: 'light',
    groupLabel: '浅色主题',
    isDark: false,
    isGlass: false,
    themeColor: '#F5F7FA',
    swatches: {
      canvas: '#F5F7FA',
      surface: '#FFFFFF',
      accent: '#0066CC',
      secondary: '#0284C7',
      ink: '#0F172A',
    },
  },
  {
    id: 'warm-sand',
    name: '暖砂纸感 · 浅色',
    shortName: '暖砂纸感',
    description: '温润雪花石膏纸感与深青松石点缀',
    group: 'light',
    groupLabel: '浅色主题',
    isDark: false,
    isGlass: false,
    themeColor: '#FAF7F2',
    swatches: {
      canvas: '#FAF7F2',
      surface: '#FFFDF9',
      accent: '#0F766E',
      secondary: '#B45309',
      ink: '#1C1917',
    },
  },
  {
    id: 'carbon-pro',
    name: '碳黑工程 · 深色',
    shortName: '碳黑工程',
    description: '精密工程碳黑面板与电光青焦点',
    group: 'dark',
    groupLabel: '深色主题',
    isDark: true,
    isGlass: false,
    themeColor: '#0B0E13',
    swatches: {
      canvas: '#0B0E13',
      surface: '#131820',
      accent: '#06B6D4',
      secondary: '#0EA5E9',
      ink: '#F1F5F9',
    },
  },
  {
    id: 'oled-midnight',
    name: 'OLED 纯黑 · 深色',
    shortName: 'OLED 纯黑',
    description: '零发光纯黑底幕与翡翠绿高对比度字符',
    group: 'dark',
    groupLabel: '深色主题',
    isDark: true,
    isGlass: false,
    themeColor: '#000000',
    swatches: {
      canvas: '#000000',
      surface: '#0A0E14',
      accent: '#10B981',
      secondary: '#38BDF8',
      ink: '#F8FAFC',
    },
  },
]

const STORAGE_KEY = 'notify-theme-prefs'

const THEME_MAP: Record<ThemeId, ThemeMeta> = THEME_LIST.reduce(
  (acc, item) => {
    acc[item.id] = item
    return acc
  },
  {} as Record<ThemeId, ThemeMeta>
)

function isValidThemeId(val: unknown): val is ThemeId {
  return typeof val === 'string' && val in THEME_MAP
}

interface StoredThemePrefs {
  mode: ThemeMode
  themeId: ThemeId
  preferredLight: ThemeId
  preferredDark: ThemeId
}

function readStoredPrefs(): StoredThemePrefs {
  const prefersDark =
    typeof window !== 'undefined' &&
    Boolean(window.matchMedia?.('(prefers-color-scheme: dark)').matches)

  const fallback: StoredThemePrefs = {
    mode: 'system',
    themeId: prefersDark ? 'liquid-glass-dark' : 'liquid-glass-light',
    preferredLight: 'liquid-glass-light',
    preferredDark: 'liquid-glass-dark',
  }

  if (typeof window === 'undefined') {
    return fallback
  }

  try {
    const raw = localStorage.getItem(STORAGE_KEY)
    if (!raw) {
      return fallback
    }
    const parsed = JSON.parse(raw)
    const rawThemeId = parsed?.themeId
    const rawLight = parsed?.preferredLight
    const rawDark = parsed?.preferredDark
    return {
      mode: parsed?.mode === 'manual' || parsed?.mode === 'system' ? parsed.mode : 'system',
      themeId: isValidThemeId(rawThemeId) ? rawThemeId : fallback.themeId,
      preferredLight:
        isValidThemeId(rawLight) && !THEME_MAP[rawLight].isDark ? rawLight : 'liquid-glass-light',
      preferredDark:
        isValidThemeId(rawDark) && THEME_MAP[rawDark].isDark ? rawDark : 'liquid-glass-dark',
    }
  } catch {
    return fallback
  }
}

export function applyThemeToDom(meta: ThemeMeta) {
  if (typeof document === 'undefined') {
    return
  }
  const root = document.documentElement
  root.setAttribute('data-theme', meta.id)
  root.setAttribute('data-color-scheme', meta.isDark ? 'dark' : 'light')
  root.setAttribute('data-glass', meta.isGlass ? 'true' : 'false')
  root.style.colorScheme = meta.isDark ? 'dark' : 'light'

  let metaTag = document.querySelector('meta[name="theme-color"]')
  if (!metaTag) {
    metaTag = document.createElement('meta')
    metaTag.setAttribute('name', 'theme-color')
    document.head.appendChild(metaTag)
  }
  metaTag.setAttribute('content', meta.themeColor)
}

let mediaListenerAttached = false

export const useThemeStore = defineStore('theme', () => {
  const initial = readStoredPrefs()
  const systemPrefersDark = ref<boolean>(
    typeof window !== 'undefined' &&
      Boolean(window.matchMedia?.('(prefers-color-scheme: dark)').matches)
  )

  const mode = ref<ThemeMode>(initial.mode)
  const themeId = ref<ThemeId>(initial.themeId)
  const preferredLight = ref<ThemeId>(initial.preferredLight)
  const preferredDark = ref<ThemeId>(initial.preferredDark)
  const themes = ref<ThemeMeta[]>(THEME_LIST)

  const resolvedTheme = computed<ThemeId>(() => {
    if (mode.value === 'system') {
      return systemPrefersDark.value ? preferredDark.value : preferredLight.value
    }
    return themeId.value
  })

  const currentThemeMeta = computed<ThemeMeta>(() => {
    return THEME_MAP[resolvedTheme.value] || THEME_MAP['liquid-glass-light']
  })

  const isDark = computed<boolean>(() => currentThemeMeta.value.isDark)
  const isGlass = computed<boolean>(() => currentThemeMeta.value.isGlass)

  function persistPrefs() {
    if (typeof window === 'undefined') {
      return
    }
    const payload: StoredThemePrefs = {
      mode: mode.value,
      themeId: themeId.value,
      preferredLight: preferredLight.value,
      preferredDark: preferredDark.value,
    }
    try {
      localStorage.setItem(STORAGE_KEY, JSON.stringify(payload))
    } catch {
      // ignore storage quota errors
    }
  }

  function setTheme(id: ThemeId) {
    if (!isValidThemeId(id)) {
      return
    }
    const meta = THEME_MAP[id]
    mode.value = 'manual'
    themeId.value = id
    if (meta.isDark) {
      preferredDark.value = id
    } else {
      preferredLight.value = id
    }
    persistPrefs()
    applyThemeToDom(currentThemeMeta.value)
  }

  function setSystemMode() {
    mode.value = 'system'
    themeId.value = systemPrefersDark.value ? preferredDark.value : preferredLight.value
    persistPrefs()
    applyThemeToDom(currentThemeMeta.value)
  }

  function toggleDark() {
    const nextId = isDark.value ? preferredLight.value : preferredDark.value
    setTheme(nextId)
  }

  if (typeof window !== 'undefined' && !mediaListenerAttached && window.matchMedia) {
    mediaListenerAttached = true
    const mql = window.matchMedia('(prefers-color-scheme: dark)')
    const onChange = (e: MediaQueryListEvent) => {
      systemPrefersDark.value = e.matches
    }
    if (typeof mql.addEventListener === 'function') {
      mql.addEventListener('change', onChange)
    } else if (typeof mql.addListener === 'function') {
      mql.addListener(onChange)
    }
  }

  watch(
    currentThemeMeta,
    (meta) => {
      applyThemeToDom(meta)
    },
    { immediate: true }
  )

  return {
    mode,
    themeId,
    preferredLight,
    preferredDark,
    resolvedTheme,
    currentThemeMeta,
    isDark,
    isGlass,
    themes,
    setTheme,
    setSystemMode,
    toggleDark,
  }
})
