import { defineStore } from 'pinia'
import http from '@/common/axiosConfig'
import axios from 'axios'
import { ref } from 'vue'
import { useToastNotify } from '@/store/ui'

const toast = useToastNotify()

function encodeBasicCredentials(usernameInput: string, password: string): string {
  const bytes = new TextEncoder().encode(`${usernameInput}:${password}`)
  let binary = ''
  for (let i = 0; i < bytes.length; i++) {
    binary += String.fromCharCode(bytes[i])
  }
  return btoa(binary)
}

export const useAuthStore = defineStore('auth', () => {
  const isAuthenticated = ref(false)
  const username = ref('')
  const isAuthRequired = ref(true)
  const systemStatusChecked = ref(false)
  const systemHealthy = ref(true)
  const loading = ref(false)
  const apiBaseUrl = axios.defaults.baseURL
  const version = ref('')

  // 获取系统状态
  const checkSystemStatus = async () => {
    try {
      const response = await http.get('/health')
      const healthData = response.data
      isAuthRequired.value = Boolean(healthData?.adminAuthRequired)
      version.value = healthData?.version || ''
      systemHealthy.value = healthData?.status ? healthData.status === 'healthy' : true
      systemStatusChecked.value = true
      return healthData
    } catch (error) {
      systemHealthy.value = false
      systemStatusChecked.value = true
      console.error('检查系统状态失败:', error)
      throw error
    }
  }

  // 登录
  const login = async (usernameInput: string, password: string) => {
    loading.value = true
    try {
      const credentials = encodeBasicCredentials(usernameInput, password)

      await axios.get('admin/apps', {
        headers: {
          Authorization: `Basic ${credentials}`,
        },
      })

      username.value = usernameInput
      isAuthenticated.value = true
      axios.defaults.headers.common['Authorization'] = `Basic ${credentials}`

      localStorage.setItem('auth_credentials', credentials)
      localStorage.setItem('username', usernameInput)

      toast.success('登录成功')
      return true
    } catch (error: any) {
      console.error('登录失败:', error)
      if (error.response?.status === 401) {
        toast.error('用户名或密码错误')
      } else {
        toast.error(error?.response?.data?.msg || '登录失败，请检查网络连接')
      }
      throw error
    } finally {
      loading.value = false
    }
  }

  // 清除认证状态（供被动401失效与主动退出复用）
  const clearAuthState = () => {
    isAuthenticated.value = false
    username.value = ''
    delete axios.defaults.headers.common['Authorization']
    localStorage.removeItem('auth_credentials')
    localStorage.removeItem('username')
  }

  // 退出登录
  const logout = () => {
    clearAuthState()
    toast.info('已退出登录')
  }

  // 从localStorage恢复认证状态
  const restoreAuth = () => {
    const credentials = localStorage.getItem('auth_credentials')
    const savedUsername = localStorage.getItem('username')

    if (credentials && savedUsername) {
      username.value = savedUsername
      isAuthenticated.value = true
      axios.defaults.headers.common['Authorization'] = `Basic ${credentials}`
    }
  }

  return {
    isAuthenticated,
    username,
    isAuthRequired,
    systemStatusChecked,
    systemHealthy,
    loading,
    login,
    logout,
    clearAuthState,
    restoreAuth,
    checkSystemStatus,
    apiBaseUrl,
    version,
  }
})
