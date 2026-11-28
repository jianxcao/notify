import { defineStore } from 'pinia'
import { computed, ref } from 'vue'

export type ToastType = 'success' | 'error' | 'info' | 'warning'

export interface ToastItem {
  id: number
  type: ToastType
  message: string
  title?: string
  duration: number
  createdAt: number
}

export interface ToastOptions {
  title?: string
  duration?: number
}

export interface ConfirmOptions {
  title: string
  message?: string
  content?: string
  confirmText?: string
  cancelText?: string
  variant?: 'danger' | 'primary'
}

interface ActiveConfirmState {
  open: boolean
  title: string
  message: string
  confirmText: string
  cancelText: string
  variant: 'danger' | 'primary'
  resolve: ((value: boolean) => void) | null
}

interface BeforeInstallPromptEvent extends Event {
  readonly platforms: string[]
  readonly userChoice: Promise<{ outcome: 'accepted' | 'dismissed'; platform: string }>
  prompt(): Promise<void>
}

// Module-shared reactive state so useToastNotify() and useConfirmDialog()
// work safely both at module top-level in stores and inside Vue components.
const toasts = ref<ToastItem[]>([])
const timers = new Map<number, ReturnType<typeof setTimeout>>()
let nextToastId = 1

const confirmState = ref<ActiveConfirmState>({
  open: false,
  title: '',
  message: '',
  confirmText: '确认',
  cancelText: '取消',
  variant: 'primary',
  resolve: null,
})

const isOnline = ref<boolean>(typeof navigator !== 'undefined' ? navigator.onLine : true)
const deferredInstallPrompt = ref<BeforeInstallPromptEvent | null>(null)
const isStandalone = ref<boolean>(
  typeof window !== 'undefined' &&
    (Boolean(window.matchMedia?.('(display-mode: standalone)').matches) ||
      Boolean((window.navigator as any)?.standalone))
)

const SIDEBAR_STORAGE_KEY = 'notify-sidebar-collapsed'
const sidebarCollapsed = ref<boolean>(
  typeof window !== 'undefined' ? localStorage.getItem(SIDEBAR_STORAGE_KEY) === '1' : false
)

let browserListenersInitialized = false

function initBrowserListeners() {
  if (typeof window === 'undefined' || browserListenersInitialized) {
    return
  }
  browserListenersInitialized = true

  window.addEventListener('online', () => {
    isOnline.value = true
  })
  window.addEventListener('offline', () => {
    isOnline.value = false
  })

  window.addEventListener('beforeinstallprompt', (e: Event) => {
    e.preventDefault()
    deferredInstallPrompt.value = e as BeforeInstallPromptEvent
  })

  window.addEventListener('appinstalled', () => {
    deferredInstallPrompt.value = null
    isStandalone.value = true
  })
}

initBrowserListeners()

function dismissToast(id: number) {
  const timer = timers.get(id)
  if (timer) {
    clearTimeout(timer)
    timers.delete(id)
  }
  const idx = toasts.value.findIndex((t) => t.id === id)
  if (idx >= 0) {
    toasts.value.splice(idx, 1)
  }
}

function clearToasts() {
  timers.forEach((timer) => clearTimeout(timer))
  timers.clear()
  toasts.value = []
}

function pushToast(type: ToastType, message: string, options?: ToastOptions): number {
  const text = String(message || '').trim()
  if (!text) {
    return 0
  }

  const now = Date.now()
  const duplicate = toasts.value.find(
    (t) => t.type === type && t.message === text && now - t.createdAt < 200
  )
  if (duplicate) {
    return duplicate.id
  }

  const duration = options?.duration ?? (type === 'error' ? 4800 : 3400)
  const id = nextToastId++
  const item: ToastItem = {
    id,
    type,
    message: text,
    title: options?.title,
    duration,
    createdAt: now,
  }

  toasts.value.push(item)
  if (toasts.value.length > 5) {
    const oldest = toasts.value[0]
    if (oldest) {
      dismissToast(oldest.id)
    }
  }

  if (duration > 0) {
    const timer = setTimeout(() => {
      dismissToast(id)
    }, duration)
    timers.set(id, timer)
  }

  return id
}

function pauseToast(id: number) {
  const timer = timers.get(id)
  if (timer) {
    clearTimeout(timer)
    timers.delete(id)
  }
}

function resumeToast(id: number) {
  const item = toasts.value.find((t) => t.id === id)
  if (!item || item.duration <= 0 || timers.has(id)) {
    return
  }
  const timer = setTimeout(() => {
    dismissToast(id)
  }, 2200)
  timers.set(id, timer)
}

function openConfirm(options: ConfirmOptions): Promise<boolean> {
  if (confirmState.value.resolve) {
    confirmState.value.resolve(false)
    confirmState.value.resolve = null
  }

  return new Promise<boolean>((resolve) => {
    confirmState.value = {
      open: true,
      title: options.title || '请确认操作',
      message: options.message ?? options.content ?? '',
      confirmText: options.confirmText || '确认',
      cancelText: options.cancelText || '取消',
      variant: options.variant || 'primary',
      resolve,
    }
  })
}

function settleConfirm(result: boolean) {
  const resolver = confirmState.value.resolve
  confirmState.value.open = false
  confirmState.value.resolve = null
  if (resolver) {
    resolver(result)
  }
}

export function useToastNotify() {
  return {
    success: (message: string, options?: ToastOptions) => pushToast('success', message, options),
    error: (message: string, options?: ToastOptions) => pushToast('error', message, options),
    info: (message: string, options?: ToastOptions) => pushToast('info', message, options),
    warning: (message: string, options?: ToastOptions) => pushToast('warning', message, options),
    dismiss: dismissToast,
    clear: clearToasts,
  }
}

export function useConfirmDialog() {
  return {
    confirm: openConfirm,
  }
}

export const useUiStore = defineStore('ui', () => {
  initBrowserListeners()

  const canInstallPwa = computed<boolean>(() => {
    return Boolean(deferredInstallPrompt.value) && !isStandalone.value
  })

  async function promptInstallPwa(): Promise<boolean> {
    const promptEvent = deferredInstallPrompt.value
    if (!promptEvent) {
      return false
    }
    try {
      await promptEvent.prompt()
      const choice = await promptEvent.userChoice
      if (choice.outcome === 'accepted') {
        deferredInstallPrompt.value = null
        return true
      }
      return false
    } catch {
      return false
    }
  }

  function toggleSidebar(force?: boolean) {
    sidebarCollapsed.value = typeof force === 'boolean' ? force : !sidebarCollapsed.value
    if (typeof window !== 'undefined') {
      try {
        localStorage.setItem(SIDEBAR_STORAGE_KEY, sidebarCollapsed.value ? '1' : '0')
      } catch {
        // ignore storage error
      }
    }
  }

  return {
    toasts,
    confirmState,
    isOnline,
    isStandalone,
    canInstallPwa,
    sidebarCollapsed,
    promptInstallPwa,
    toggleSidebar,
    pushToast,
    dismissToast,
    clearToasts,
    pauseToast,
    resumeToast,
    openConfirm,
    settleConfirm,
  }
})
