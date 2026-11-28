import { defineStore } from 'pinia'
import http from '@/common/axiosConfig'
import { deepClone } from '@/common/utils'
import { useToastNotify } from '@/store/ui'

const toast = useToastNotify()

export interface UIConfig {
  component: string
  text?: string
  html?: string
  content?: any
  slots?: any
  props?: any
  events?: any
}

export interface PluginInfo {
  id: string
  name: string
  version: string
  description?: string
  author?: string
  enabled: boolean
  loadedAt: number
  ui?: UIConfig
  settings?: Record<string, any>
  test_data?: any
}

interface State {
  loading: boolean
  list: PluginInfo[]
}

export const usePluginsStore = defineStore('plugins', {
  state: (): State => ({
    loading: false,
    list: [],
  }),
  getters: {
    getById: (state) => (id: string) => state.list.find((p) => p.id === id),
  },
  actions: {
    async fetchList() {
      this.loading = true
      try {
        const res = await http.get<PluginInfo[]>('/admin/plugins')
        if (res.code === 0 && Array.isArray(res.data)) {
          this.list = res.data
        } else {
          toast.error(res.msg || '获取插件列表失败')
        }
      } catch (error: any) {
        console.error('获取插件列表失败:', error)
        toast.error(error?.response?.data?.msg || '获取插件列表失败')
      } finally {
        this.loading = false
      }
    },
    async fetchOne(id: string) {
      const res = await http.get<PluginInfo>(`/admin/plugins/${encodeURIComponent(id)}`)
      if (res.code === 0 && res.data) {
        const idx = this.list.findIndex((p) => p.id === id)
        if (idx >= 0) {
          this.list[idx] = res.data
        } else {
          this.list.push(res.data)
        }
      }
      return res.data
    },
    async setEnabled(id: string, enabled: boolean) {
      const url = enabled
        ? `/admin/plugins/${encodeURIComponent(id)}/enable`
        : `/admin/plugins/${encodeURIComponent(id)}/disable`
      let bizFailed = false
      try {
        const res = await http.request<{ message?: string }>({ method: 'PUT', url })
        if (res.code === 0) {
          toast.success(enabled ? '插件已启用' : '插件已停用')
          const target = this.list.find((p) => p.id === id)
          if (target) {
            target.enabled = enabled
          }
          return res
        }
        bizFailed = true
        const errMsg = res.msg || '插件设置失败'
        console.error('插件设置失败:', res)
        toast.error(errMsg)
        throw new Error(errMsg)
      } catch (error: any) {
        if (!bizFailed) {
          console.error('插件设置失败:', error)
          toast.error(error?.response?.data?.msg || '插件设置失败')
        }
        throw error
      }
    },
    async updateSettings(id: string, settings: Record<string, any>) {
      let bizFailed = false
      try {
        const res = await http.request<{ message?: string }>({
          method: 'PUT',
          url: `/admin/plugins/${encodeURIComponent(id)}/config`,
          data: { settings },
        })
        if (res.code === 0) {
          toast.success('插件配置更新成功')
          const target = this.list.find((p) => p.id === id)
          if (target) {
            target.settings = deepClone(settings)
          }
          return res
        }
        bizFailed = true
        const errMsg = res.msg || '插件配置更新失败'
        toast.error(errMsg)
        throw new Error(errMsg)
      } catch (error: any) {
        if (!bizFailed) {
          console.error('插件配置更新失败:', error)
          toast.error(error?.response?.data?.msg || '插件配置更新失败')
        }
        throw error
      }
    },
    async testPlugin(id: string, input: Record<string, any>) {
      const res = await http.post<any>(`/admin/plugins/${encodeURIComponent(id)}/test`, { input })
      return res
    },
  },
})
