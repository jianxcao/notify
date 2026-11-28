<template>
  <div class="login-viewport">
    <!-- 环境光晕层（严禁紫/堇色，采用主题主色与青绿语义柔光） -->
    <div class="ambient-canvas" aria-hidden="true">
      <div class="ambient-orb orb-primary"></div>
      <div class="ambient-orb orb-teal"></div>
    </div>

    <!-- 顶部工具栏：品牌标识 + 实时健康胶囊 + 主题切换器 -->
    <header class="login-topbar">
      <div class="brand-lockup">
        <span class="brand-mark">
          <UiIcon name="notify-logo" :size="26" />
        </span>
        <span class="brand-wordmark">Notify</span>
        <UiBadge v-if="authStore.version" variant="neutral" size="sm">
          {{ authStore.version }}
        </UiBadge>
      </div>

      <div class="topbar-actions">
        <button
          type="button"
          class="health-pill"
          :class="`is-${systemStatus}`"
          :disabled="checking"
          :aria-label="`服务状态：${healthLabel}，点击重新检测`"
          title="点击刷新后端健康状态"
          @click="checkSystemStatus"
        >
          <span class="health-dot" aria-hidden="true"></span>
          <span class="health-text">{{ healthLabel }}</span>
          <UiIcon
            name="refresh"
            :size="14"
            class="health-refresh-icon"
            :class="{ 'is-spinning': checking }"
          />
        </button>

        <ThemeSwitcher />
      </div>
    </header>

    <!-- 登录主舞台 -->
    <main id="main-content" class="login-stage">
      <UiCard glass padding="lg" class="login-card" data-enter>
        <!-- 品牌头部 -->
        <div class="card-brand-header">
          <div class="hero-logo-shell">
            <UiIcon name="notify-logo" :size="36" />
          </div>
          <h1 class="login-heading">登录 Notify 控制台</h1>
          <p class="login-subtitle">
            统一编排 Webhook 接入、消息模板渲染、插件转换与多渠道即时触达
          </p>

          <!-- 支持的真实全彩渠道图标条 -->
          <div class="channel-showcase" aria-label="支持的通知渠道与插件">
            <span class="channel-chip" title="企业微信应用">
              <UiIcon name="brand-wechat" :size="18" />
            </span>
            <span class="channel-chip" title="企业微信群机器人">
              <UiIcon name="brand-wechat-webhook" :size="18" />
            </span>
            <span class="channel-chip" title="Telegram">
              <UiIcon name="brand-telegram" :size="18" />
            </span>
            <span class="channel-chip" title="钉钉">
              <UiIcon name="brand-dingtalk" :size="18" />
            </span>
            <span class="channel-chip" title="飞书">
              <UiIcon name="brand-feishu" :size="18" />
            </span>
            <span class="channel-chip" title="Emby 媒体通知插件">
              <UiIcon name="brand-emby" :size="18" />
            </span>
          </div>
        </div>

        <!-- 初始化骨架态 -->
        <div v-if="pageLoading" class="loading-stack" role="status" aria-live="polite">
          <UiSkeleton height="44px" rounded="var(--radius-md)" />
          <UiSkeleton height="44px" rounded="var(--radius-md)" />
          <UiSkeleton height="46px" rounded="var(--radius-md)" />
          <p class="loading-caption">正在检查服务健康与鉴权配置...</p>
        </div>

        <template v-else>
          <!-- 后端离线告警 -->
          <div v-if="systemStatus === 'offline'" class="status-banner is-danger" role="alert">
            <UiIcon name="error" :size="18" class="banner-icon" />
            <div class="banner-body">
              <div class="banner-title">无法连接后端服务 (/api/v1/health)</div>
              <div class="banner-desc">请确认 Notify 后端进程已启动且网络代理配置正常。</div>
            </div>
            <UiButton
              variant="secondary"
              size="sm"
              icon="refresh"
              :loading="checking"
              @click="checkSystemStatus"
            >
              重试
            </UiButton>
          </div>

          <!-- 免认证开放模式 -->
          <div v-if="!authStore.isAuthRequired && systemStatus === 'online'" class="open-mode-box">
            <div class="status-banner is-info">
              <UiIcon name="unlock" :size="18" class="banner-icon" />
              <div class="banner-body">
                <div class="banner-title">当前实例处于免认证模式</div>
                <div class="banner-desc">
                  未配置管理员账号密码环境变量，可直接进入管理控制台。
                </div>
              </div>
            </div>

            <UiButton
              variant="primary"
              size="lg"
              block
              icon="dashboard"
              :loading="authStore.loading"
              @click="enterWithoutAuth"
            >
              进入管理控制台
            </UiButton>
          </div>

          <!-- 标准账号密码认证表单 -->
          <form v-else class="login-form" novalidate @submit.prevent="handleLogin">
            <UiInput
              id="login-username"
              v-model="form.username"
              label="管理员用户名"
              placeholder="请输入管理员账号"
              icon="shield"
              autocomplete="username"
              required
              :disabled="authStore.loading"
              :error="fieldErrors.username"
              @update:model-value="clearFieldError('username')"
              @enter="handleLogin"
            />

            <UiInput
              id="login-password"
              v-model="form.password"
              type="password"
              label="管理员密码"
              placeholder="请输入访问密码"
              icon="lock"
              autocomplete="current-password"
              required
              :disabled="authStore.loading"
              :error="fieldErrors.password"
              @update:model-value="clearFieldError('password')"
              @enter="handleLogin"
            />

            <!-- 登录失败内联反馈 -->
            <div v-if="formError" class="status-banner is-danger" role="alert">
              <UiIcon name="warning" :size="18" class="banner-icon" />
              <div class="banner-body">
                <div class="banner-desc">{{ formError }}</div>
              </div>
            </div>

            <UiButton
              type="submit"
              variant="primary"
              size="lg"
              block
              icon="lock"
              :loading="authStore.loading"
              class="submit-btn"
            >
              登录控制台
            </UiButton>
          </form>
        </template>

        <!-- 底部元信息 -->
        <template #footer>
          <div class="card-footer-meta">
            <span class="meta-item">
              <UiIcon :name="authStore.isAuthRequired ? 'shield' : 'globe'" :size="14" />
              <span>{{ authStore.isAuthRequired ? 'HTTP Basic 管理鉴权' : '本地开放访问' }}</span>
            </span>
            <span class="meta-sep" aria-hidden="true">·</span>
            <span class="meta-item">
              <UiIcon name="palette" :size="14" />
              <span>{{ themeStore.currentThemeMeta?.name || '多主题自适应' }}</span>
            </span>
          </div>
        </template>
      </UiCard>
    </main>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { UiBadge, UiButton, UiCard, UiIcon, UiInput, UiSkeleton } from '@/components/ui'
import ThemeSwitcher from '@/components/layout/ThemeSwitcher.vue'
import { useAuthStore } from '@/store/auth'
import { useThemeStore } from '@/store/theme'

const router = useRouter()
const route = useRoute()
const authStore = useAuthStore()
const themeStore = useThemeStore()

const pageLoading = ref(true)
const checking = ref(false)
const systemStatus = ref<'checking' | 'online' | 'offline'>('checking')

const form = reactive({
  username: '',
  password: '',
})

const fieldErrors = reactive({
  username: '',
  password: '',
})

const formError = ref('')

const healthLabel = computed(() => {
  if (checking.value || systemStatus.value === 'checking') {
    return '检测连接中'
  }
  return systemStatus.value === 'online' ? '服务在线' : '服务离线'
})

const resolveTargetRoute = (): string => {
  const redirect = route.query.redirect
  if (typeof redirect === 'string' && redirect.startsWith('/') && !redirect.startsWith('//') && redirect !== '/login') {
    return redirect
  }
  return '/dashboard'
}

const clearFieldError = (field: 'username' | 'password') => {
  fieldErrors[field] = ''
  if (formError.value) {
    formError.value = ''
  }
}

const checkSystemStatus = async (): Promise<boolean> => {
  checking.value = true
  try {
    await authStore.checkSystemStatus()
    systemStatus.value = 'online'
    return true
  } catch {
    systemStatus.value = 'offline'
    return false
  } finally {
    checking.value = false
  }
}

const enterWithoutAuth = async () => {
  authStore.isAuthenticated = true
  authStore.username = authStore.username || '免密访问'
  await router.replace(resolveTargetRoute())
}

const validateForm = (): boolean => {
  let valid = true
  fieldErrors.username = ''
  fieldErrors.password = ''
  formError.value = ''

  if (!form.username.trim()) {
    fieldErrors.username = '请输入管理员用户名'
    valid = false
  }
  if (!form.password) {
    fieldErrors.password = '请输入管理员密码'
    valid = false
  }
  return valid
}

const handleLogin = async () => {
  if (authStore.loading) {
    return
  }

  if (!authStore.isAuthRequired) {
    await enterWithoutAuth()
    return
  }

  if (!validateForm()) {
    return
  }

  try {
    await authStore.login(form.username.trim(), form.password)
    await router.replace(resolveTargetRoute())
  } catch (error: any) {
    const status = error?.response?.status
    if (status === 401) {
      formError.value = '用户名或密码不正确，请核对后重试。'
    } else {
      formError.value = '登录请求失败，请检查后端服务状态与网络连接。'
    }
  }
}

onMounted(async () => {
  try {
    authStore.restoreAuth()
    const online = await checkSystemStatus()

    if (online && (!authStore.isAuthRequired || authStore.isAuthenticated)) {
      if (!authStore.isAuthRequired && !authStore.isAuthenticated) {
        authStore.isAuthenticated = true
        authStore.username = authStore.username || '免密访问'
      }
      await router.replace(resolveTargetRoute())
      return
    }
  } finally {
    pageLoading.value = false
  }
})
</script>

<style scoped>
.login-viewport {
  position: relative;
  min-height: 100dvh;
  width: 100%;
  display: flex;
  flex-direction: column;
  background: var(--bg-canvas);
  color: var(--text-primary);
  overflow-x: clip;
  padding-top: env(safe-area-inset-top, 0px);
  padding-bottom: env(safe-area-inset-bottom, 0px);
}

.ambient-canvas {
  position: fixed;
  inset: 0;
  pointer-events: none;
  z-index: 0;
  overflow: hidden;
}

.ambient-orb {
  position: absolute;
  border-radius: 9999px;
  filter: blur(88px);
  opacity: 0.65;
}

.orb-primary {
  width: min(520px, 75vw);
  height: min(520px, 75vw);
  top: -12%;
  left: -8%;
  background: var(--accent-primary-soft);
}

.orb-teal {
  width: min(460px, 70vw);
  height: min(460px, 70vw);
  bottom: -14%;
  right: -6%;
  background: var(--color-success-soft);
}

.login-topbar {
  position: relative;
  z-index: 2;
  width: 100%;
  max-width: 1200px;
  margin: 0 auto;
  padding: 16px 20px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
}

.brand-lockup {
  display: inline-flex;
  align-items: center;
  gap: 10px;
  min-width: 0;
}

.brand-mark {
  width: 38px;
  height: 38px;
  border-radius: var(--radius-md);
  background: var(--bg-surface);
  border: 1px solid var(--border-subtle);
  box-shadow: var(--glass-specular, none);
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
}

.brand-wordmark {
  font-size: 1.0625rem;
  font-weight: 700;
  letter-spacing: -0.02em;
  color: var(--text-primary);
}

.topbar-actions {
  display: inline-flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
}

.health-pill {
  min-height: 44px;
  padding: 0 14px;
  border-radius: 9999px;
  border: 1px solid var(--border-default);
  background: var(--bg-surface);
  color: var(--text-secondary);
  font-size: 0.8125rem;
  font-weight: 500;
  display: inline-flex;
  align-items: center;
  gap: 8px;
  cursor: pointer;
  transition:
    background-color 0.18s ease,
    border-color 0.18s ease,
    transform 0.18s ease;
}

.health-pill:hover:not(:disabled) {
  background: var(--bg-hover);
  border-color: var(--border-strong);
  transform: translateY(-1px);
}

.health-pill:focus-visible {
  outline: 2px solid var(--border-focus);
  outline-offset: 2px;
}

.health-dot {
  width: 8px;
  height: 8px;
  border-radius: 9999px;
  background: var(--text-muted);
  flex-shrink: 0;
}

.health-pill.is-online .health-dot {
  background: var(--color-success);
  box-shadow: 0 0 0 4px var(--color-success-soft);
}

.health-pill.is-online .health-text {
  color: var(--text-primary);
}

.health-pill.is-offline .health-dot {
  background: var(--color-danger);
  box-shadow: 0 0 0 4px var(--color-danger-soft);
}

.health-pill.is-offline .health-text {
  color: var(--color-danger);
}

.health-refresh-icon {
  color: var(--text-muted);
}

@media (prefers-reduced-motion: no-preference) {
  .health-refresh-icon.is-spinning {
    animation: spin 0.9s linear infinite;
  }
}

@keyframes spin {
  to {
    transform: rotate(360deg);
  }
}

.login-stage {
  position: relative;
  z-index: 1;
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 16px 16px 36px;
  width: 100%;
}

.login-card {
  width: 100%;
  max-width: 448px;
}

.card-brand-header {
  text-align: center;
  margin-bottom: 24px;
}

.hero-logo-shell {
  width: 60px;
  height: 60px;
  margin: 0 auto 16px;
  border-radius: var(--radius-lg);
  background: var(--accent-primary-soft);
  border: 1px solid var(--border-subtle);
  box-shadow: var(--glass-specular, none);
  display: flex;
  align-items: center;
  justify-content: center;
}

.login-heading {
  margin: 0;
  font-size: 1.5rem;
  line-height: 1.25;
  font-weight: 700;
  letter-spacing: -0.025em;
  color: var(--text-primary);
}

.login-subtitle {
  margin: 8px 0 0;
  font-size: 0.875rem;
  line-height: 1.55;
  color: var(--text-secondary);
}

.channel-showcase {
  margin-top: 16px;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  flex-wrap: wrap;
}

.channel-chip {
  width: 34px;
  height: 34px;
  border-radius: var(--radius-sm);
  background: var(--bg-subtle);
  border: 1px solid var(--border-subtle);
  display: inline-flex;
  align-items: center;
  justify-content: center;
}

.loading-stack {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.loading-caption {
  margin: 4px 0 0;
  text-align: center;
  font-size: 0.8125rem;
  color: var(--text-muted);
}

.login-form {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.open-mode-box {
  display: flex;
  flex-direction: column;
  gap: 18px;
}

.status-banner {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  padding: 12px 14px;
  border-radius: var(--radius-md);
  border: 1px solid var(--border-default);
  background: var(--bg-subtle);
  margin-bottom: 4px;
}

.status-banner.is-danger {
  background: var(--color-danger-soft);
  border-color: var(--color-danger);
  color: var(--text-primary);
}

.status-banner.is-danger .banner-icon {
  color: var(--color-danger);
}

.status-banner.is-info {
  background: var(--color-info-soft);
  border-color: var(--border-default);
}

.status-banner.is-info .banner-icon {
  color: var(--accent-primary);
}

.banner-icon {
  flex-shrink: 0;
  margin-top: 2px;
}

.banner-body {
  flex: 1;
  min-width: 0;
}

.banner-title {
  font-size: 0.875rem;
  font-weight: 600;
  line-height: 1.4;
  color: var(--text-primary);
}

.banner-desc {
  font-size: 0.8125rem;
  line-height: 1.5;
  color: var(--text-secondary);
  word-break: break-word;
}

.submit-btn {
  margin-top: 4px;
}

.card-footer-meta {
  display: flex;
  align-items: center;
  justify-content: center;
  flex-wrap: wrap;
  gap: 8px;
  font-size: 0.75rem;
  color: var(--text-muted);
}

.meta-item {
  display: inline-flex;
  align-items: center;
  gap: 5px;
}

.meta-sep {
  opacity: 0.5;
}

@media (max-width: 420px) {
  .login-topbar {
    padding: 12px 12px;
  }

  .login-stage {
    padding: 8px 12px 24px;
  }

  .login-heading {
    font-size: 1.3125rem;
  }

  .health-text {
    font-size: 0.75rem;
  }
}
</style>
