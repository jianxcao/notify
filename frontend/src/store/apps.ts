import { defineStore } from 'pinia'
import http from '@/common/axiosConfig'
import { ref } from 'vue'
import { useToastNotify } from '@/store/ui'
import type { NotificationApp } from '@/common/types'

const toast = useToastNotify()

export const useAppsStore = defineStore('apps', () => {
  const apps = ref<Record<string, NotificationApp>>({})
  const loading = ref(false)

  // 获取所有应用
  const fetchApps = async () => {
    loading.value = true
    try {
      const response = await http.get('/admin/apps')
      apps.value = response.data || {}
    } catch (error: any) {
      console.error('获取应用列表失败:', error)
      toast.error(error?.response?.data?.msg || '获取应用列表失败')
      throw error
    } finally {
      loading.value = false
    }
  }

  // 获取单个应用配置
  const getApp = async (appId: string) => {
    try {
      const response = await http.get(`/admin/apps/${encodeURIComponent(appId)}`)
      return response.data
    } catch (error: any) {
      console.error('获取应用配置失败:', error)
      toast.error(error?.response?.data?.msg || '获取应用配置失败')
      throw error
    }
  }

  // 创建应用
  const createApp = async (appConfig: NotificationApp) => {
    loading.value = true
    let bizFailed = false
    try {
      const response = await http.post('/admin/apps', appConfig)

      if (response.code === 0) {
        apps.value[appConfig.appId] = appConfig
        await fetchApps()
        toast.success(`应用 ${appConfig.name} 创建成功`)
        return response.data
      }
      bizFailed = true
      const errMsg = response.msg || '创建应用失败'
      toast.error(errMsg)
      throw new Error(errMsg)
    } catch (error: any) {
      if (!bizFailed) {
        console.error('创建应用失败:', error)
        if (error.response?.status === 409) {
          toast.error(error?.response?.data?.msg || '应用ID已存在')
        } else {
          toast.error(error?.response?.data?.msg || '创建应用失败')
        }
      }
      throw error
    } finally {
      loading.value = false
    }
  }

  // 更新应用配置
  const updateApp = async (appId: string, appConfig: NotificationApp) => {
    loading.value = true
    let bizFailed = false
    try {
      const response = await http.request({
        method: 'PUT',
        url: `/admin/apps/${encodeURIComponent(appId)}`,
        data: appConfig,
      })

      if (response.code === 0) {
        apps.value[appId] = appConfig
        await fetchApps()
        toast.success(`应用 ${appConfig.name} 配置更新成功`)
        return response.data
      }
      bizFailed = true
      const errMsg = response.msg || '更新应用配置失败'
      toast.error(errMsg)
      throw new Error(errMsg)
    } catch (error: any) {
      if (!bizFailed) {
        console.error('更新应用配置失败:', error)
        toast.error(error?.response?.data?.msg || '更新应用配置失败')
      }
      throw error
    } finally {
      loading.value = false
    }
  }

  // 删除应用
  const deleteApp = async (appId: string) => {
    loading.value = true
    let bizFailed = false
    try {
      const response = await http.delete(`/admin/apps/${encodeURIComponent(appId)}`)

      if (response.code === 0) {
        delete apps.value[appId]
        await fetchApps()
        toast.success(`应用 ${appId} 删除成功`)
        return response.data
      }
      bizFailed = true
      const errMsg = response.msg || '删除应用失败'
      toast.error(errMsg)
      throw new Error(errMsg)
    } catch (error: any) {
      if (!bizFailed) {
        console.error('删除应用失败:', error)
        toast.error(error?.response?.data?.msg || '删除应用失败')
      }
      throw error
    } finally {
      loading.value = false
    }
  }

  // 发送测试通知（若应用开启了 Token 认证，自动附带应用 Bearer Token）
  const sendTestNotification = async (appId: string, testData: any) => {
    loading.value = true
    let bizFailed = false
    try {
      const appConfig = apps.value[appId]
      const headers: Record<string, string> = {}
      if (appConfig?.auth?.enabled && appConfig?.auth?.token) {
        headers.Authorization = `Bearer ${appConfig.auth.token}`
      }
      const response = await http.post(`/notify/${encodeURIComponent(appId)}`, testData, {
        headers,
      })
      if (response.code === 0) {
        toast.success('测试通知发送成功')
        return response.data
      }
      bizFailed = true
      const errMsg = response.msg || '发送测试通知失败'
      if (response.code === 5001) {
        errMsg
          .split('\n')
          .filter(Boolean)
          .forEach((m) => toast.error(m))
      } else {
        toast.error(errMsg)
      }
      throw new Error(errMsg)
    } catch (error: any) {
      if (!bizFailed) {
        console.error('发送测试通知失败:', error)
        const errMsg = error?.response?.data?.msg || '发送测试通知失败'
        toast.error(errMsg)
      }
      throw error
    } finally {
      loading.value = false
    }
  }

  // 获取应用列表（仅name和enabled状态）
  const getAppsList = () => {
    return Object.entries(apps.value).map(([appId, app]) => ({
      appId,
      name: app.name,
      enabled: app.enabled,
      description: app.description,
    }))
  }

  return {
    apps,
    loading,
    fetchApps,
    getApp,
    createApp,
    updateApp,
    deleteApp,
    sendTestNotification,
    getAppsList,
  }
})
