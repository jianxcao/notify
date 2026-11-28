import { systemErrCode } from '@/constants/code'
import { systemErrInfo } from '@/constants/msg'
import { navigateTo } from '@/router'
import { useAuthStore } from '@/store/auth'
import axios from 'axios'
import type { AxiosRequestConfig, CancelTokenSource } from 'axios'

export interface IResData<T = any> {
  code: number
  msg: string
  data: T
}

axios.defaults.baseURL = '/api/v1'
type IAxiosRequestConfig = AxiosRequestConfig & {
  lockUrl?: Record<string, any>
  lockKey?: string
  source?: CancelTokenSource
}
const CancelToken = axios.CancelToken
axios.defaults.timeout = 60000
window.axios = axios

const lockUrl: Record<string, Array<{ config: IAxiosRequestConfig; promise: Promise<any> }>> = {}
window.lockUrl = lockUrl

// 后到优先策略：取消前一个未完成的ajax请求，然后发送新的ajax请求
const s1 = /^@.+/

// 节约型策略：由同类型的第一个请求发送ajax，后续同类型共享返回结果
const s2 = /^!.+/

const detailLockKey = (config: IAxiosRequestConfig, promise: Promise<any>) => {
  const { lockKey } = config
  if (!lockKey) {
    return promise
  }
  lockUrl[lockKey] = lockUrl[lockKey] || []
  const cur = lockUrl[lockKey].slice(0)

  if (cur.length && s1.test(lockKey)) {
    cur.forEach((one) => {
      one.config.source?.cancel()
    })
    lockUrl[lockKey] = []
  }

  if (cur.length && s2.test(lockKey)) {
    promise.catch(() => {})
    config.source?.cancel()
    return cur[0].promise
  }

  const entry = { promise, config }
  lockUrl[lockKey].push(entry)
  promise.finally(() => {
    const list = lockUrl[lockKey]
    if (list) {
      const idx = list.indexOf(entry)
      if (idx >= 0) {
        list.splice(idx, 1)
      }
      if (list.length === 0) {
        delete lockUrl[lockKey]
      }
    }
  })

  return promise
}

let token = ''

export const setToken = (t: string) => {
  token = t
}
export const getToken = () => {
  return token
}

axios.interceptors.request.clear()
axios.interceptors.response.clear()

axios.interceptors.request.use(
  function (config) {
    const headers = config.headers || {}
    if (!headers.Authorization) {
      if (token) {
        headers.Authorization = token
      } else {
        const savedCredentials = localStorage.getItem('auth_credentials')
        if (savedCredentials) {
          headers.Authorization = `Basic ${savedCredentials}`
        }
      }
    }
    if ((config.method || 'get').toLowerCase() === 'get') {
      config.params = { ...(config.params || {}), _t: Date.now() }
    }
    config.headers = headers
    return config
  },
  function (error) {
    return Promise.reject(error)
  }
)

axios.interceptors.response.use(
  function (res) {
    return res
  },
  function (err) {
    const status = err.response?.status
    // 仅在 401（管理员认证失败/过期）时清理登录状态并跳转登录页，避免 403（如测试通知应用级鉴权失败）误踢出管理员或造成重定向死循环
    if (status === 401) {
      try {
        const authStore = useAuthStore()
        authStore.clearAuthState()
      } catch {
        localStorage.removeItem('auth_credentials')
        localStorage.removeItem('username')
        delete axios.defaults.headers.common['Authorization']
      }
      if (window.location.pathname !== '/login') {
        navigateTo('/login')
      }
    }
    return Promise.reject(err)
  }
)

axios.interceptors.response.use(function (res) {
  const data = res.data
  const status = res.status
  if (status >= 200 && status < 300) {
    if (!data || (typeof data === 'string' && data.indexOf('<!DOCTYPE') >= 0)) {
      return {
        bizCode: systemErrCode,
        message: systemErrInfo,
        response: res,
      }
    }
    return data
  } else if (data?.code !== undefined) {
    return data
  }

  return {
    bizCode: systemErrCode,
    message: systemErrInfo,
    response: res,
  }
})

const req = axios.Axios.prototype.request
axios.Axios.prototype.request = function (config: IAxiosRequestConfig) {
  if (config.lockKey) {
    const source = CancelToken.source()
    config.source = source
    config.cancelToken = source.token
  }
  const promise = req.call(this, config)
  return detailLockKey(config, promise)
}

const http = {
  request<P = any, T = any>(config: AxiosRequestConfig<T>) {
    return axios.request<IResData<P>, IResData<P>, T>(config)
  },
  get<P = any, T = any>(url: string, config?: AxiosRequestConfig<T> | undefined) {
    return axios.get<IResData<P>, IResData<P>, T>(url, config)
  },
  post<P = any, T = any>(url: string, data?: any, config?: AxiosRequestConfig<any> | undefined) {
    return axios.post<IResData<P>, IResData<P>, T>(url, data, config)
  },
  put<P = any, T = any>(url: string, data?: any, config?: AxiosRequestConfig<any> | undefined) {
    return axios.put<IResData<P>, IResData<P>, T>(url, data, config)
  },
  delete<P = any, T = any>(url: string, config?: AxiosRequestConfig<T> | undefined) {
    return axios.delete<IResData<P>, IResData<P>, T>(url, config)
  },
}

export default http
