<template>
  <UiModal
    v-model="dialogVisible"
    title="Webhook 与 HTTP API 接入指南"
    subtitle="复制即用的多协议调用示例，已自动带入当前域名、应用 ID 与鉴权参数"
    size="xl"
  >
    <div class="help-dialog-body">
      <!-- 顶部应用上下文切换器与端点预览栏 -->
      <div class="context-bar">
        <div v-if="appOptions.length > 0" class="app-selector-col">
          <UiSelect
            v-model="selectedAppId"
            :items="appOptions"
            label="预览目标应用"
            placeholder="选择应用以生成专属调用代码"
          />
        </div>

        <div class="endpoint-summary-box">
          <div class="endpoint-meta-top">
            <span class="endpoint-label">完整请求地址</span>
            <div class="endpoint-badges">
              <UiBadge :variant="isAuthEnabled ? 'warning' : 'success'" size="sm">
                <UiIcon :name="isAuthEnabled ? 'lock' : 'unlock'" :size="12" />
                <span>{{ isAuthEnabled ? '已启用 Token 鉴权' : '免鉴权公开调用' }}</span>
              </UiBadge>
              <UiBadge v-if="activeApp?.pluginId" variant="info" size="sm">
                插件: {{ activeApp.pluginId }}
              </UiBadge>
            </div>
          </div>
          <UiCodeBlock :code="endpointUrl" language="text" />
        </div>
      </div>

      <!-- 4 个开发集成标签页 -->
      <div class="protocol-tabs" role="tablist" aria-label="API 调用方式切换">
        <button
          v-for="tab in tabs"
          :key="tab.id"
          type="button"
          role="tab"
          class="protocol-tab-btn"
          :class="{ 'is-active': activeTab === tab.id }"
          :aria-selected="activeTab === tab.id"
          @click="activeTab = tab.id"
        >
          <UiIcon :name="tab.icon" :size="15" />
          <span>{{ tab.label }}</span>
        </button>
      </div>

      <!-- Tab 1: cURL JSON (POST) -->
      <div v-if="activeTab === 'curl-json'" class="tab-panel" role="tabpanel">
        <p class="panel-desc">
          推荐在服务端脚本、CI/CD 流水线或告警平台中使用标准 <code>POST application/json</code> 调用，支持传递任意自定义模板变量。
        </p>
        <UiCodeBlock
          :code="curlJsonSnippet"
          language="bash"
          label="POST · application/json (cURL)"
        />
        <UiCodeBlock
          :code="fetchJsonSnippet"
          language="javascript"
          label="JavaScript / Node.js fetch 示例"
        />
      </div>

      <!-- Tab 2: GET Query -->
      <div v-else-if="activeTab === 'get-query'" class="tab-panel" role="tabpanel">
        <p class="panel-desc">
          适用于极简脚本、浏览器探活或仅支持 GET Webhook 的监控系统。启用鉴权时可通过
          <code>?token=...</code> 查询参数或 <code>Authorization</code> 请求头完成认证。
        </p>
        <UiCodeBlock
          :code="directGetUrlSnippet"
          language="text"
          label="GET · 单行直链调用地址"
        />
        <UiCodeBlock
          :code="curlGetSnippet"
          language="bash"
          label="GET · cURL --data-urlencode 示例"
        />
      </div>

      <!-- Tab 3: Form-Data / Emby Webhook -->
      <div v-else-if="activeTab === 'form-emby'" class="tab-panel" role="tabpanel">
        <p class="panel-desc">
          原生支持 <code>multipart/form-data</code> 与 <code>application/x-www-form-urlencoded</code>，并自动解包
          <code>data</code> 表单字段中的 JSON 载荷——可直接粘贴至 <strong>Emby Server → Webhooks</strong> 配置中。
        </p>
        <UiCodeBlock
          :code="embyWebhookUrlSnippet"
          language="text"
          label="Emby Server Webhook 填写地址"
        />
        <UiCodeBlock
          :code="formDataCurlSnippet"
          language="bash"
          label="Multipart Form-Data / Emby 模拟请求"
        />
      </div>

      <!-- Tab 4: PUT -->
      <div v-else-if="activeTab === 'put-json'" class="tab-panel" role="tabpanel">
        <p class="panel-desc">
          部分自动化运维系统与对象存储事件网关使用 <code>PUT</code> 方法推送通知，Notify 路由引擎与
          <code>POST</code> 完全一致地解析 JSON / 表单及 URL 补充参数。
        </p>
        <UiCodeBlock
          :code="curlPutSnippet"
          language="bash"
          label="PUT · application/json (cURL)"
        />
      </div>

      <!-- 标准字段速查表 -->
      <div class="param-reference">
        <div class="param-ref-title">标准请求字段说明（支持在模板中通过 <code>&#123;&#123;.字段名&#125;&#125;</code> 引用）</div>
        <div class="param-grid">
          <div v-for="param in standardParams" :key="param.name" class="param-item">
            <div class="param-item-head">
              <code class="param-key">{{ param.name }}</code>
              <span class="param-type">{{ param.type }}</span>
            </div>
            <div class="param-desc">{{ param.desc }}</div>
          </div>
        </div>
      </div>
    </div>

    <template #footer>
      <div class="help-footer">
        <UiButton variant="primary" size="md" @click="dialogVisible = false">
          完成查阅
        </UiButton>
      </div>
    </template>
  </UiModal>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { UiBadge, UiButton, UiCodeBlock, UiIcon, UiModal, UiSelect } from '@/components/ui'
import { useAppsStore } from '@/store/apps'
import { getCurrentBaseUrl } from '@/common/utils'
import type { NotificationApp } from '@/common/types'

type HelpTabId = 'curl-json' | 'get-query' | 'form-emby' | 'put-json'

interface Props {
  modelValue: boolean
  app?: NotificationApp | null
}

interface Emits {
  (e: 'update:modelValue', value: boolean): void
}

const props = withDefaults(defineProps<Props>(), {
  app: null,
})

const emit = defineEmits<Emits>()
const appsStore = useAppsStore()

const dialogVisible = computed({
  get: () => props.modelValue,
  set: (val: boolean) => emit('update:modelValue', val),
})

const activeTab = ref<HelpTabId>('curl-json')
const selectedAppId = ref('')

const tabs: Array<{ id: HelpTabId; label: string; icon: string }> = [
  { id: 'curl-json', label: 'cURL JSON', icon: 'terminal' },
  { id: 'get-query', label: 'GET Query', icon: 'link' },
  { id: 'form-emby', label: 'Form-Data / Emby Webhook', icon: 'brand-emby' },
  { id: 'put-json', label: 'PUT', icon: 'code' },
]

const standardParams = [
  { name: 'title', type: 'string', desc: '通知标题，例如 "生产集群告警"' },
  { name: 'content', type: 'string', desc: '通知正文内容，支持多行文本与 Markdown' },
  { name: 'level', type: 'string', desc: '通知等级：info / success / warning / error' },
  { name: 'url', type: 'string', desc: '可选，点击消息卡片跳转的详情链接' },
  { name: 'image', type: 'string', desc: '可选，图文消息封面图 HTTP/HTTPS 地址' },
  { name: 'targets', type: 'string | string[]', desc: '可选，覆盖渠道默认接收人（逗号分隔）' },
]

const appOptions = computed(() => {
  return Object.values(appsStore.apps).map((item) => ({
    value: item.appId,
    title: `${item.name} (${item.appId})`,
    subtitle: item.auth?.enabled ? '已启用 Bearer 鉴权' : '公开调用',
  }))
})

watch(
  [() => props.modelValue, () => props.app],
  ([visible, propApp]) => {
    if (!visible) {
      return
    }
    if (propApp?.appId) {
      selectedAppId.value = propApp.appId
      if (propApp.pluginId === 'emby') {
        activeTab.value = 'form-emby'
      } else {
        activeTab.value = 'curl-json'
      }
    } else {
      const firstApp = Object.values(appsStore.apps)[0]
      selectedAppId.value = firstApp ? firstApp.appId : ''
      activeTab.value = 'curl-json'
    }
  },
  { immediate: true }
)

const activeApp = computed<NotificationApp | null>(() => {
  if (selectedAppId.value && appsStore.apps[selectedAppId.value]) {
    return appsStore.apps[selectedAppId.value]
  }
  return props.app || null
})

const originUrl = computed(() => getCurrentBaseUrl())
const effectiveAppId = computed(() => activeApp.value?.appId || 'your-app-id')
const isAuthEnabled = computed(() => Boolean(activeApp.value?.auth?.enabled))
const effectiveToken = computed(() => {
  if (activeApp.value?.auth?.enabled && activeApp.value?.auth?.token) {
    return activeApp.value.auth.token
  }
  return 'your-access-token'
})

const endpointUrl = computed(
  () => `${originUrl.value}/api/v1/notify/${effectiveAppId.value}`
)

const curlJsonSnippet = computed(() => {
  const lines = [
    `curl -X POST "${endpointUrl.value}" \\`,
    `  -H "Content-Type: application/json" \\`,
  ]
  if (isAuthEnabled.value) {
    lines.push(`  -H "Authorization: Bearer ${effectiveToken.value}" \\`)
  }
  lines.push(
    `  -d '{`,
    `    "title": "系统部署通知",`,
    `    "content": "服务 notify-api 已成功发布至生产环境",`,
    `    "level": "info",`,
    `    "url": "https://example.com/releases"`,
    `  }'`
  )
  return lines.join('\n')
})

const fetchJsonSnippet = computed(() => {
  const headersObj: Record<string, string> = {
    'Content-Type': 'application/json',
  }
  if (isAuthEnabled.value) {
    headersObj.Authorization = `Bearer ${effectiveToken.value}`
  }
  return `await fetch('${endpointUrl.value}', {
  method: 'POST',
  headers: ${JSON.stringify(headersObj, null, 2).replace(/\n/g, '\n  ')},
  body: JSON.stringify({
    title: '系统部署通知',
    content: '服务 notify-api 已成功发布至生产环境',
    level: 'info'
  })
})`
})

const directGetUrlSnippet = computed(() => {
  const tokenPart = isAuthEnabled.value
    ? `&token=${encodeURIComponent(effectiveToken.value)}`
    : ''
  return `${endpointUrl.value}?title=服务巡检正常&content=节点响应耗时12ms&level=info${tokenPart}`
})

const curlGetSnippet = computed(() => {
  const lines = [`curl -G "${endpointUrl.value}" \\`]
  if (isAuthEnabled.value) {
    lines.push(`  -H "Authorization: Bearer ${effectiveToken.value}" \\`)
  }
  lines.push(
    `  --data-urlencode "title=服务巡检正常" \\`,
    `  --data-urlencode "content=节点响应耗时 12ms" \\`,
    `  --data-urlencode "level=info"`
  )
  return lines.join('\n')
})

const embyWebhookUrlSnippet = computed(() => {
  if (isAuthEnabled.value) {
    return `${endpointUrl.value}?token=${encodeURIComponent(effectiveToken.value)}`
  }
  return endpointUrl.value
})

const formDataCurlSnippet = computed(() => {
  const lines = [`curl -X POST "${endpointUrl.value}" \\`]
  if (isAuthEnabled.value) {
    lines.push(`  -H "Authorization: Bearer ${effectiveToken.value}" \\`)
  }
  lines.push(
    `  -F 'data={"Event":"playback.start","Title":"开始播放示例媒体","User":{"Name":"admin"},"Item":{"Name":"第 1 集","SeriesName":"示例剧集","Type":"Episode"}}'`
  )
  return lines.join('\n')
})

const curlPutSnippet = computed(() => {
  const lines = [
    `curl -X PUT "${endpointUrl.value}" \\`,
    `  -H "Content-Type: application/json" \\`,
  ]
  if (isAuthEnabled.value) {
    lines.push(`  -H "Authorization: Bearer ${effectiveToken.value}" \\`)
  }
  lines.push(
    `  -d '{`,
    `    "title": "备份任务完成",`,
    `    "content": "每日增量快照已归档完成",`,
    `    "level": "success"`,
    `  }'`
  )
  return lines.join('\n')
})
</script>

<style scoped>
.help-dialog-body {
  display: flex;
  flex-direction: column;
  gap: 18px;
}

.context-bar {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(min(100%, 260px), 1fr));
  gap: 14px;
  align-items: end;
  padding: 14px;
  border-radius: var(--radius-md);
  background: var(--bg-subtle);
  border: 1px solid var(--border-subtle);
}

.endpoint-summary-box {
  display: flex;
  flex-direction: column;
  gap: 6px;
  min-width: 0;
}

.endpoint-meta-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  flex-wrap: wrap;
}

.endpoint-label {
  font-size: 0.8125rem;
  font-weight: 600;
  color: var(--text-secondary);
}

.endpoint-badges {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
}

.protocol-tabs {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
  border-bottom: 1px solid var(--border-subtle);
  padding-bottom: 10px;
}

.protocol-tab-btn {
  min-height: 40px;
  padding: 6px 14px;
  border-radius: var(--radius-md);
  border: 1px solid var(--border-subtle);
  background: var(--bg-subtle);
  color: var(--text-secondary);
  font-size: 0.8125rem;
  font-weight: 600;
  display: inline-flex;
  align-items: center;
  gap: 7px;
  cursor: pointer;
  transition: all 0.16s ease;
}

.protocol-tab-btn:hover {
  background: var(--bg-hover);
  color: var(--text-primary);
}

.protocol-tab-btn.is-active {
  background: var(--accent-primary-soft);
  border-color: var(--accent-primary);
  color: var(--accent-primary);
}

.protocol-tab-btn:focus-visible {
  outline: 2px solid var(--border-focus);
  outline-offset: 2px;
}

.tab-panel {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.panel-desc {
  margin: 0;
  font-size: 0.8125rem;
  line-height: 1.6;
  color: var(--text-secondary);
}

.panel-desc code {
  font-family: var(--font-mono);
  font-size: 0.75rem;
  padding: 1px 5px;
  border-radius: var(--radius-sm);
  background: var(--bg-subtle);
  border: 1px solid var(--border-subtle);
}

.param-reference {
  padding: 14px;
  border-radius: var(--radius-md);
  background: var(--bg-subtle);
  border: 1px solid var(--border-subtle);
}

.param-ref-title {
  font-size: 0.8125rem;
  font-weight: 600;
  color: var(--text-primary);
  margin-bottom: 10px;
}

.param-ref-title code {
  font-family: var(--font-mono);
  font-size: 0.75rem;
  color: var(--accent-primary);
}

.param-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(min(100%, 210px), 1fr));
  gap: 8px;
}

.param-item {
  padding: 8px 10px;
  border-radius: var(--radius-sm);
  background: var(--bg-surface);
  border: 1px solid var(--border-subtle);
}

.param-item-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 6px;
  margin-bottom: 4px;
}

.param-key {
  font-family: var(--font-mono);
  font-size: 0.78125rem;
  font-weight: 600;
  color: var(--accent-primary);
}

.param-type {
  font-family: var(--font-mono);
  font-size: 0.6875rem;
  color: var(--text-muted);
}

.param-desc {
  font-size: 0.75rem;
  line-height: 1.45;
  color: var(--text-secondary);
}

.help-footer {
  display: flex;
  justify-content: flex-end;
  width: 100%;
}

@media (max-width: 540px) {
  .protocol-tab-btn {
    min-height: 44px;
    flex: 1 1 auto;
    justify-content: center;
  }

  .help-footer > * {
    width: 100%;
  }
}
</style>
