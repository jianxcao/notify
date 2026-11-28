import { defineStore } from 'pinia'
import http from '@/common/axiosConfig'
import { ref } from 'vue'
import { useToastNotify } from '@/store/ui'
import { NotifierTypeMap } from '@/common/types'

const toast = useToastNotify()

export interface INotifierInstance {
  type: string
  enabled: boolean
  config: Record<string, any>
}

export const useNotifiersStore = defineStore('notifiers', () => {
  const notifiers = ref<Record<string, INotifierInstance>>({})
  const loading = ref(false)

  // 获取所有通知服务
  const fetchNotifiers = async () => {
    loading.value = true
    try {
      const response = await http.get('/admin/notifiers')
      notifiers.value = response.data || {}
    } catch (error: any) {
      console.error('获取通知服务列表失败:', error)
      toast.error(error?.response?.data?.msg || '获取通知服务列表失败')
      throw error
    } finally {
      loading.value = false
    }
  }

  // 获取单个通知服务配置
  const getNotifier = async (notifierName: string) => {
    try {
      const response = await http.get(`/admin/notifiers/${encodeURIComponent(notifierName)}`)
      return response.data
    } catch (error: any) {
      console.error('获取通知服务配置失败:', error)
      toast.error(error?.response?.data?.msg || '获取通知服务配置失败')
      throw error
    }
  }

  // 更新通知服务配置
  const updateNotifier = async (notifierName: string, config: INotifierInstance) => {
    loading.value = true
    let bizFailed = false
    try {
      const response = await http.request({
        method: 'PUT',
        url: `/admin/notifiers/${encodeURIComponent(notifierName)}`,
        data: config,
      })

      if (response.code === 0) {
        await fetchNotifiers()
        toast.success(`通知服务 ${notifierName} 配置更新成功`)
        return response.data
      }
      bizFailed = true
      const errMsg = response.msg || '更新通知服务配置失败'
      toast.error(errMsg)
      throw new Error(errMsg)
    } catch (error: any) {
      if (!bizFailed) {
        console.error('更新通知服务配置失败:', error)
        toast.error(error?.response?.data?.msg || '更新通知服务配置失败')
      }
      throw error
    } finally {
      loading.value = false
    }
  }

  // 删除通知服务
  const deleteNotifier = async (notifierName: string) => {
    loading.value = true
    let bizFailed = false
    try {
      const response = await http.delete(`/admin/notifiers/${encodeURIComponent(notifierName)}`)

      if (response.code === 0) {
        delete notifiers.value[notifierName]
        await fetchNotifiers()
        toast.success(`通知服务 ${notifierName} 删除成功`)
        return response.data
      }
      bizFailed = true
      const errMsg = response.msg || '删除通知服务失败'
      toast.error(errMsg)
      throw new Error(errMsg)
    } catch (error: any) {
      if (!bizFailed) {
        console.error('删除通知服务失败:', error)
        toast.error(error?.response?.data?.msg || '删除通知服务失败')
      }
      throw error
    } finally {
      loading.value = false
    }
  }

  // 获取通知服务类型列表
  const getNotifierTypes = () => {
    return [
      {
        type: NotifierTypeMap.wechatWorkAPPBot,
        name: '企业微信应用',
        fields: ['agent_id', 'corp_id', 'secret'],
      },
      {
        type: NotifierTypeMap.wechatWorkWebhookBot,
        name: '企业微信群机器人',
        fields: ['key'],
      },
      {
        type: NotifierTypeMap.telegramAppBot,
        name: 'Telegram',
        fields: ['bot_token', 'chat_id'],
      },
      {
        type: NotifierTypeMap.dingTalkAppBot,
        name: '钉钉',
        fields: ['access_token', 'secret'],
      },
      {
        type: NotifierTypeMap.feishuAppBot,
        name: '飞书',
        fields: ['app_id', 'app_secret'],
      },
    ]
  }

  return {
    notifiers,
    loading,
    fetchNotifiers,
    getNotifier,
    updateNotifier,
    deleteNotifier,
    getNotifierTypes,
  }
})
