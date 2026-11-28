<script setup lang="ts">
import { computed } from 'vue'
import { Icon } from '@iconify/vue'

const props = withDefaults(
  defineProps<{
    name: string
    size?: number | string
  }>(),
  {
    size: 18,
  }
)

const ALIAS_MAP: Record<string, string> = {
  'mdi-view-dashboard': 'dashboard',
  'mdi-application': 'apps',
  'mdi-apps': 'apps',
  'mdi-bell': 'notifiers',
  'mdi-bell-cog': 'notifiers',
  'mdi-bell-outline': 'notifiers',
  'mdi-file-document-multiple': 'templates',
  'mdi-puzzle': 'plugins',
  'mdi-math-log': 'logs',
  'mdi-plus': 'plus',
  'mdi-pencil': 'edit',
  'mdi-delete': 'trash',
  'mdi-content-copy': 'copy',
  'mdi-check': 'check',
  'mdi-close': 'close',
  'mdi-magnify': 'search',
  'mdi-send': 'send',
  'mdi-code-tags': 'code',
  'mdi-code-json': 'code',
  'mdi-eye': 'eye',
  'mdi-eye-off': 'eye-off',
  'mdi-refresh': 'refresh',
  'mdi-download': 'download',
  'mdi-upload': 'upload',
  'mdi-share-variant': 'share',
  'mdi-play': 'play',
  'mdi-pause': 'pause',
  'mdi-filter-variant': 'filter',
  'mdi-chevron-down': 'chevron-down',
  'mdi-chevron-right': 'chevron-right',
  'mdi-chevron-left': 'chevron-left',
  'mdi-menu': 'menu',
  'mdi-logout': 'logout',
  'mdi-shield-check': 'shield',
  'mdi-shield-lock': 'shield',
  'mdi-key': 'key',
  'mdi-key-variant': 'key',
  'mdi-earth': 'globe',
  'mdi-web': 'globe',
  'mdi-link': 'link',
  'mdi-link-variant': 'link',
  'mdi-image': 'image',
  'mdi-image-outline': 'image',
  'mdi-information': 'info',
  'mdi-information-outline': 'info',
  'mdi-alert': 'warning',
  'mdi-alert-outline': 'warning',
  'mdi-alert-circle': 'error',
  'mdi-alert-circle-outline': 'error',
  'mdi-check-circle': 'success',
  'mdi-check-circle-outline': 'success',
  'mdi-console': 'terminal',
  'mdi-flash': 'bolt',
  'mdi-layers': 'layers',
  'mdi-tune': 'sliders',
  'mdi-cog': 'sliders',
  'mdi-open-in-new': 'external-link',
  'mdi-cellphone': 'smartphone',
  'mdi-monitor': 'monitor',
  'mdi-help-circle': 'help',
  'mdi-help-circle-outline': 'help',
  'mdi-lock': 'lock',
  'mdi-lock-outline': 'lock',
  'mdi-lock-open': 'unlock',
  'mdi-account': 'user',
  'mdi-wechat': 'brand-wechat',
  'mdi-robot': 'brand-wechat-webhook',
  'mdi-telegram': 'brand-telegram',
  'mdi-message-processing': 'brand-dingtalk',
  'mdi-bird': 'brand-feishu',
  'mdi-emby': 'brand-emby',
}

// Stroke-based monochrome 24x24 icon paths
const MONO_ICONS: Record<string, string[]> = {
  dashboard: [
    'M4 4h7v8H4z',
    'M13 4h7v5h-7z',
    'M13 11h7v9h-7z',
    'M4 14h7v6H4z',
  ],
  apps: [
    'M4 5.5A1.5 1.5 0 0 1 5.5 4h4A1.5 1.5 0 0 1 11 5.5v4A1.5 1.5 0 0 1 9.5 11h-4A1.5 1.5 0 0 1 4 9.5z',
    'M13 5.5A1.5 1.5 0 0 1 14.5 4h4A1.5 1.5 0 0 1 20 5.5v4a1.5 1.5 0 0 1-1.5 1.5h-4A1.5 1.5 0 0 1 13 9.5z',
    'M4 14.5A1.5 1.5 0 0 1 5.5 13h4a1.5 1.5 0 0 1 1.5 1.5v4A1.5 1.5 0 0 1 9.5 20h-4A1.5 1.5 0 0 1 4 18.5z',
    'M14.5 16.5h4M16.5 14.5v4',
  ],
  notifiers: [
    'M18 8a6 6 0 0 0-12 0c0 7-3 8.5-3 8.5h18S18 15 18 8',
    'M13.73 20a2 2 0 0 1-3.46 0',
  ],
  templates: [
    'M14 3H7a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h10a2 2 0 0 0 2-2V8z',
    'M14 3v5h5',
    'M9 13h6',
    'M9 17h4',
  ],
  plugins: [
    'M14.5 4a2 2 0 0 1 2 2v1.5h1.5a2 2 0 0 1 2 2v3.2a1.8 1.8 0 0 0-2.5 1.65 1.8 1.8 0 0 0 2.5 1.65V19a2 2 0 0 1-2 2h-3.2a1.8 1.8 0 0 1-1.65-2.5 1.8 1.8 0 0 1-1.65 2.5H8a2 2 0 0 1-2-2v-3.5H4.5a2 2 0 0 1 0-4H6V8a2 2 0 0 1 2-2h3.5V4.5a2 2 0 0 1 3-0.5z',
  ],
  logs: [
    'M4 5h16a1 1 0 0 1 1 1v12a1 1 0 0 1-1 1H4a1 1 0 0 1-1-1V6a1 1 0 0 1 1-1z',
    'M7 9l3 3-3 3',
    'M12.5 15H17',
  ],
  plus: ['M12 5v14', 'M5 12h14'],
  edit: [
    'M16.86 3.49a2.1 2.1 0 1 1 2.97 2.97L8.5 17.8 4 19l1.2-4.5z',
    'M15 5.5l3 3',
  ],
  trash: [
    'M4 7h16',
    'M9.5 7V4.5a1 1 0 0 1 1-1h3a1 1 0 0 1 1 1V7',
    'M6.5 7l.8 12a1.5 1.5 0 0 0 1.5 1.4h6.4a1.5 1.5 0 0 0 1.5-1.4L17.5 7',
    'M10 11v5',
    'M14 11v5',
  ],
  copy: [
    'M9 9h9a2 2 0 0 1 2 2v9a2 2 0 0 1-2 2H9a2 2 0 0 1-2-2v-9a2 2 0 0 1 2-2z',
    'M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1',
  ],
  check: ['M5 12.5l4.5 4.5L19 7.5'],
  close: ['M6 6l12 12', 'M18 6L6 18'],
  search: ['M11 4a7 7 0 1 0 0 14 7 7 0 0 0 0-14z', 'M20 20l-4.2-4.2'],
  send: ['M21 3L10 14', 'M21 3l-6.5 18-4.5-7-7-4.5z'],
  code: ['M8 8l-4 4 4 4', 'M16 8l4 4-4 4', 'M13.5 5l-3 14'],
  eye: [
    'M2.2 12S5.8 5.5 12 5.5 21.8 12 21.8 12 18.2 18.5 12 18.5 2.2 12 2.2 12z',
    'M12 9.5a2.5 2.5 0 1 0 0 5 2.5 2.5 0 0 0 0-5z',
  ],
  'eye-off': [
    'M3 3l18 18',
    'M10.6 10.6a2 2 0 0 0 2.8 2.8',
    'M9.4 5.8A10.2 10.2 0 0 1 12 5.5c6.2 0 9.8 6.5 9.8 6.5a15.8 15.8 0 0 1-3.1 3.9',
    'M6.2 6.3C3.9 8 2.2 12 2.2 12s3.6 6.5 9.8 6.5a10.4 10.4 0 0 0 4.6-1.1',
  ],
  sun: [
    'M12 8a4 4 0 1 0 0 8 4 4 0 0 0 0-8z',
    'M12 2v2',
    'M12 20v2',
    'M4.93 4.93l1.41 1.41',
    'M17.66 17.66l1.41 1.41',
    'M2 12h2',
    'M20 12h2',
    'M4.93 19.07l1.41-1.41',
    'M17.66 6.34l1.41-1.41',
  ],
  moon: ['M20.5 14.5A8.5 8.5 0 0 1 9.5 3.5a8.5 8.5 0 1 0 11 11z'],
  sparkles: [
    'M12 3l1.8 5.2L19 10l-5.2 1.8L12 17l-1.8-5.2L5 10l5.2-1.8z',
    'M19 16l.8 2.2L22 19l-2.2.8L19 22l-.8-2.2L16 19l2.2-.8z',
  ],
  palette: [
    'M12 3a9 9 0 0 0 0 18h1.5a2 2 0 0 0 2-2c0-.5-.2-1-.5-1.3-.3-.4-.5-.8-.5-1.3a2 2 0 0 1 2-2H18a3 3 0 0 0 3-3c0-4.6-4-8.4-9-8.4z',
    'M7.5 11.5h.01',
    'M10.5 7.5h.01',
    'M15 8h.01',
  ],
  refresh: [
    'M20 11A8 8 0 0 0 5.6 6.3L4 8',
    'M4 4v4h4',
    'M4 13a8 8 0 0 0 14.4 4.7L20 16',
    'M20 20v-4h-4',
  ],
  download: ['M12 4v11', 'M7.5 11.5L12 16l4.5-4.5', 'M4 19h16'],
  upload: ['M12 16V5', 'M7.5 9.5L12 5l4.5 4.5', 'M4 19h16'],
  share: [
    'M18 5a2.5 2.5 0 1 0 0 5 2.5 2.5 0 0 0 0-5z',
    'M6 9.5a2.5 2.5 0 1 0 0 5 2.5 2.5 0 0 0 0-5z',
    'M18 14a2.5 2.5 0 1 0 0 5 2.5 2.5 0 0 0 0-5z',
    'M8.3 10.8l7.4-2.6',
    'M8.3 13.2l7.4 2.6',
  ],
  play: ['M7 5l12 7-12 7z'],
  pause: ['M8 5h3v14H8z', 'M13 5h3v14h-3z'],
  filter: ['M4 6h16', 'M7 12h10', 'M10 18h4'],
  'chevron-down': ['M6 9l6 6 6-6'],
  'chevron-up': ['M6 15l6-6 6 6'],
  'chevron-right': ['M9 6l6 6-6 6'],
  'chevron-left': ['M15 6l-6 6 6 6'],
  menu: ['M4 7h16', 'M4 12h16', 'M4 17h16'],
  sidebar: ['M4 4h16a1 1 0 0 1 1 1v14a1 1 0 0 1-1 1H4a1 1 0 0 1-1-1V5a1 1 0 0 1 1-1z', 'M9 4v16'],
  more: [
    'M6 12a1.2 1.2 0 1 0 0 .01',
    'M12 12a1.2 1.2 0 1 0 0 .01',
    'M18 12a1.2 1.2 0 1 0 0 .01',
  ],
  logout: ['M10 4H5a1 1 0 0 0-1 1v14a1 1 0 0 0 1 1h5', 'M16 17l5-5-5-5', 'M21 12H9'],
  shield: ['M12 3l7 3v5.5c0 4.8-3 8.5-7 9.5-4-1-7-4.7-7-9.5V6z', 'M9.5 12l2 2 3.5-3.5'],
  key: [
    'M15.5 7.5a4.5 4.5 0 1 0-3.2 7.7L15 18h2v2h2v2h2v-3.5l-4.2-4.2a4.5 4.5 0 0 0-1.3-6.8z',
    'M13.5 9.5h.01',
  ],
  globe: [
    'M12 3a9 9 0 1 0 0 18 9 9 0 0 0 0-18z',
    'M3 12h18',
    'M12 3c2.4 2.4 3.8 5.6 3.8 9s-1.4 6.6-3.8 9c-2.4-2.4-3.8-5.6-3.8-9S9.6 5.4 12 3z',
  ],
  link: [
    'M10 13a4.5 4.5 0 0 0 6.4.4l2.3-2.3a4.5 4.5 0 0 0-6.4-6.4L11 6',
    'M14 11a4.5 4.5 0 0 0-6.4-.4L5.3 13a4.5 4.5 0 0 0 6.4 6.4L13 18',
  ],
  image: [
    'M4 5h16a1 1 0 0 1 1 1v12a1 1 0 0 1-1 1H4a1 1 0 0 1-1-1V6a1 1 0 0 1 1-1z',
    'M8.5 9a1.5 1.5 0 1 0 0 3 1.5 1.5 0 0 0 0-3z',
    'M21 15l-5-5-9 9',
  ],
  info: ['M12 3a9 9 0 1 0 0 18 9 9 0 0 0 0-18z', 'M12 11v5', 'M12 8h.01'],
  warning: [
    'M10.3 4.2L2.8 17.5A2 2 0 0 0 4.5 20.5h15a2 2 0 0 0 1.7-3L13.7 4.2a2 2 0 0 0-3.4 0z',
    'M12 9.5v4.5',
    'M12 17h.01',
  ],
  error: ['M12 3a9 9 0 1 0 0 18 9 9 0 0 0 0-18z', 'M15 9l-6 6', 'M9 9l6 6'],
  success: ['M12 3a9 9 0 1 0 0 18 9 9 0 0 0 0-18z', 'M8.5 12.5l2.3 2.3L15.8 9.8'],
  terminal: ['M4 6l6 6-6 6', 'M12 18h8'],
  bolt: ['M13 2L4 14h7l-1 8 9-12h-7z'],
  layers: ['M12 3l9 5-9 5-9-5z', 'M3 12l9 5 9-5', 'M3 16.5l9 5 9-5'],
  sliders: [
    'M4 7h10',
    'M18 7h2',
    'M14 5v4',
    'M4 12h4',
    'M12 12h8',
    'M8 10v4',
    'M4 17h12',
    'M20 17h0',
    'M16 15v4',
  ],
  'external-link': ['M14 4h6v6', 'M20 4l-9 9', 'M18 13v5a2 2 0 0 1-2 2H6a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h5'],
  smartphone: ['M7 2h10a2 2 0 0 1 2 2v16a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2z', 'M12 18h.01'],
  monitor: ['M3 4h18a1 1 0 0 1 1 1v11a1 1 0 0 1-1 1H3a1 1 0 0 1-1-1V5a1 1 0 0 1 1-1z', 'M8 20h8', 'M12 17v3'],
  help: [
    'M12 3a9 9 0 1 0 0 18 9 9 0 0 0 0-18z',
    'M9.5 9.2a2.5 2.5 0 0 1 4.8.8c0 1.6-2.3 2.2-2.3 3.5',
    'M12 17h.01',
  ],
  lock: ['M6 11h12a1 1 0 0 1 1 1v7a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2v-7a1 1 0 0 1 1-1z', 'M8 11V7a4 4 0 0 1 8 0v4'],
  unlock: ['M6 11h12a1 1 0 0 1 1 1v7a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2v-7a1 1 0 0 1 1-1z', 'M8 11V7a4 4 0 0 1 7.6-1.8'],
  user: ['M12 4a4 4 0 1 0 0 8 4 4 0 0 0 0-8z', 'M5 20a7 7 0 0 1 14 0'],
  github: [
    'M9 19c-4.3 1.4-4.3-2.5-6-3m12 5v-3.5c0-1 .1-1.4-.5-2 2.8-.3 5.5-1.4 5.5-6a4.6 4.6 0 0 0-1.3-3.2 4.2 4.2 0 0 0-.1-3.2s-1.1-.3-3.5 1.3a12.3 12.3 0 0 0-6.2 0C6.5 2.8 5.4 3.1 5.4 3.1a4.2 4.2 0 0 0-.1 3.2A4.6 4.6 0 0 0 4 9.5c0 4.6 2.7 5.7 5.5 6-.6.6-.6 1.2-.5 2V21',
  ],
  'arrow-right': ['M5 12h14', 'M13 6l6 6-6 6'],
  'wifi-off': ['M2 2l20 20', 'M8.5 16.5a5 5 0 0 1 7 0', 'M5 12.8a10 10 0 0 1 5.2-2.7', 'M12 20h.01'],
}

const resolvedKey = computed(() => {
  const raw = (props.name || '').trim()
  return ALIAS_MAP[raw] || raw
})

const isBrandIcon = computed(() => {
  return (
    resolvedKey.value === 'brand-wechat' ||
    resolvedKey.value === 'brand-wechat-webhook' ||
    resolvedKey.value === 'brand-telegram' ||
    resolvedKey.value === 'brand-dingtalk' ||
    resolvedKey.value === 'brand-feishu' ||
    resolvedKey.value === 'brand-emby' ||
    resolvedKey.value === 'notify-logo'
  )
})

const monoPaths = computed(() => MONO_ICONS[resolvedKey.value] || null)

const iconifyName = computed(() => {
  const raw = (props.name || '').trim()
  if (raw.startsWith('mdi-')) {
    return `mdi:${raw.slice(4)}`
  }
  if (raw.includes(':')) {
    return raw
  }
  return `mdi:${raw}`
})

const dimensionStyle = computed(() => {
  const s = typeof props.size === 'number' ? `${props.size}px` : props.size
  return {
    width: s,
    height: s,
    flexShrink: 0,
  }
})
</script>

<template>
  <!-- Full-Color Official Brand SVGs -->
  <svg
    v-if="resolvedKey === 'notify-logo'"
    :style="dimensionStyle"
    class="ui-icon ui-icon--brand"
    viewBox="0 0 64 64"
    fill="none"
    aria-hidden="true"
  >
    <rect x="4" y="4" width="56" height="56" rx="16" fill="#0071E3" />
    <path
      d="M4 32C4 16.536 16.536 4 32 4H44C52.837 4 60 11.163 60 20V44C60 52.837 52.837 60 44 60H20C11.163 60 4 52.837 4 44V32Z"
      fill="url(#ui-notify-grad)"
    />
    <path
      d="M19 43V21.5C19 20.12 20.12 19 21.5 19C22.29 19 23.03 19.37 23.5 20L38.5 40.1C38.97 40.73 39.71 41.1 40.5 41.1C41.88 41.1 43 39.98 43 38.6V25"
      stroke="#FFFFFF"
      stroke-width="5.2"
      stroke-linecap="round"
      stroke-linejoin="round"
    />
    <circle cx="43" cy="18.5" r="4.5" fill="#5EEAD4" />
    <defs>
      <linearGradient id="ui-notify-grad" x1="6" y1="4" x2="58" y2="60" gradientUnits="userSpaceOnUse">
        <stop offset="0%" stop-color="#0071E3" />
        <stop offset="55%" stop-color="#0284C7" />
        <stop offset="100%" stop-color="#0D9488" />
      </linearGradient>
    </defs>
  </svg>

  <!-- 企业微信应用 (WeChat Work App) -->
  <svg
    v-else-if="resolvedKey === 'brand-wechat'"
    :style="dimensionStyle"
    class="ui-icon ui-icon--brand"
    viewBox="0 0 32 32"
    fill="none"
    aria-hidden="true"
  >
    <rect x="2" y="2" width="28" height="28" rx="8" fill="#1D6FE9" />
    <ellipse cx="13.2" cy="13.5" rx="7.2" ry="5.8" fill="#FFFFFF" />
    <path d="M8.8 17.8L7.4 20.4L10.8 18.8" fill="#FFFFFF" />
    <circle cx="10.8" cy="13" r="1" fill="#1D6FE9" />
    <circle cx="15.6" cy="13" r="1" fill="#1D6FE9" />
    <ellipse cx="19.8" cy="18.2" rx="5.8" ry="4.7" fill="#2AD181" />
    <path d="M22.8 21.8L24.2 24L20.8 22.6" fill="#2AD181" />
    <circle cx="17.8" cy="18" r="0.85" fill="#FFFFFF" />
    <circle cx="21.6" cy="18" r="0.85" fill="#FFFFFF" />
  </svg>

  <!-- 企业微信群机器人 (WeChat Work Webhook Bot) -->
  <svg
    v-else-if="resolvedKey === 'brand-wechat-webhook'"
    :style="dimensionStyle"
    class="ui-icon ui-icon--brand"
    viewBox="0 0 32 32"
    fill="none"
    aria-hidden="true"
  >
    <rect x="2" y="2" width="28" height="28" rx="8" fill="#07C160" />
    <line x1="16" y1="6.5" x2="16" y2="10" stroke="#FFFFFF" stroke-width="2" stroke-linecap="round" />
    <circle cx="16" cy="6.2" r="1.6" fill="#A7F3D0" />
    <rect x="7.5" y="10" width="17" height="13.5" rx="5" fill="#FFFFFF" />
    <circle cx="12.5" cy="16.2" r="1.7" fill="#07C160" />
    <circle cx="19.5" cy="16.2" r="1.7" fill="#07C160" />
    <path d="M13 20H19" stroke="#07C160" stroke-width="1.8" stroke-linecap="round" />
  </svg>

  <!-- Telegram -->
  <svg
    v-else-if="resolvedKey === 'brand-telegram'"
    :style="dimensionStyle"
    class="ui-icon ui-icon--brand"
    viewBox="0 0 32 32"
    fill="none"
    aria-hidden="true"
  >
    <rect x="2" y="2" width="28" height="28" rx="8" fill="#24A1DE" />
    <path
      d="M23.4 9.3L7.8 15.3C6.8 15.7 6.8 16.3 7.6 16.6L11.6 17.8L20.8 12C21.2 11.7 21.6 11.9 21.3 12.2L13.8 19L13.5 23.1C13.9 23.1 14.1 22.9 14.4 22.6L16.4 20.7L20.5 23.7C21.3 24.1 21.8 23.9 22 23L24.6 10.6C24.9 9.5 24.2 9 23.4 9.3Z"
      fill="#FFFFFF"
    />
  </svg>

  <!-- 钉钉 (DingTalk) -->
  <svg
    v-else-if="resolvedKey === 'brand-dingtalk'"
    :style="dimensionStyle"
    class="ui-icon ui-icon--brand"
    viewBox="0 0 32 32"
    fill="none"
    aria-hidden="true"
  >
    <rect x="2" y="2" width="28" height="28" rx="8" fill="#0089FF" />
    <path
      d="M9.5 8.5C13.8 10.3 19.8 12.7 22.6 14C23.4 14.4 23.3 15.4 22.5 15.8L17.4 18L19.4 22.2L13.8 19.2L11.8 23.5L12.6 17.2L8.8 15.5C8.1 15.2 8.2 14.2 9 14L15.6 13.2L9.2 9.8C8.6 9.4 8.9 8.3 9.5 8.5Z"
      fill="#FFFFFF"
    />
  </svg>

  <!-- 飞书 (Feishu / Lark) -->
  <svg
    v-else-if="resolvedKey === 'brand-feishu'"
    :style="dimensionStyle"
    class="ui-icon ui-icon--brand"
    viewBox="0 0 32 32"
    fill="none"
    aria-hidden="true"
  >
    <rect x="2" y="2" width="28" height="28" rx="8" fill="#F0F7FF" />
    <path d="M8 9.2L18.2 14.5L13.4 20.6L7.4 15.6C6.9 15.2 6.8 14.5 7.1 13.9L8 9.2Z" fill="#00D6B9" />
    <path d="M12.5 7.5L24.6 13.2L17.2 22.6L11.8 17.8L12.5 7.5Z" fill="#3370FF" />
    <path d="M13.4 20.6L18.2 14.5L24.6 13.2L17.2 24.2L13.4 20.6Z" fill="#1355EC" />
  </svg>

  <!-- Emby Media Server -->
  <svg
    v-else-if="resolvedKey === 'brand-emby'"
    :style="dimensionStyle"
    class="ui-icon ui-icon--brand"
    viewBox="0 0 32 32"
    fill="none"
    aria-hidden="true"
  >
    <rect x="2" y="2" width="28" height="28" rx="8" fill="#52B54B" />
    <polygon points="16,5.5 26.5,16 16,26.5 5.5,16" fill="#3B9A36" />
    <polygon points="13.2,10.8 21.8,16 13.2,21.2" fill="#FFFFFF" />
  </svg>

  <!-- Crisp Built-in Monochrome SVG -->
  <svg
    v-else-if="!isBrandIcon && monoPaths"
    :style="dimensionStyle"
    class="ui-icon"
    viewBox="0 0 24 24"
    fill="none"
    stroke="currentColor"
    stroke-width="1.85"
    stroke-linecap="round"
    stroke-linejoin="round"
    aria-hidden="true"
  >
    <path v-for="(d, idx) in monoPaths" :key="idx" :d="d" />
  </svg>

  <!-- Fallback to @iconify/vue -->
  <Icon
    v-else
    :icon="iconifyName"
    :style="dimensionStyle"
    class="ui-icon"
    aria-hidden="true"
  />
</template>

<style scoped>
.ui-icon {
  display: inline-block;
  vertical-align: middle;
  flex-shrink: 0;
  user-select: none;
}
</style>
