import axios from 'axios'
import { ElMessage } from 'element-plus'
import type { ApiResponse } from '@/types'
import router from '@/router'

// 局域网打开时沿用 VITE_API_BASE（例如 Kong 上的绝对地址）。
// 页面从其他域名或 HTTPS 隧道打开时，该地址是内网 HTTP，手机会直接失败。
// 这时改走当前站点的 /api/v1，由前端 Nginx 转发到后端。
function resolveApiBase(): string {
  const configured = String(import.meta.env.VITE_API_BASE || '')
    .trim()
    .replace(/\/$/, '')
  if (!configured || typeof window === 'undefined') return configured
  try {
    const target = new URL(configured, window.location.origin)
    const sameHost = target.hostname === window.location.hostname
    const mixedContent = window.location.protocol === 'https:' && target.protocol === 'http:'
    if (!sameHost || mixedContent) return ''
    return configured
  } catch {
    return ''
  }
}

const apiBase = resolveApiBase()
const http = axios.create({
  baseURL: apiBase ? `${apiBase}/api/v1` : '/api/v1',
  timeout: 20000,
})

http.interceptors.request.use((config) => {
  const token = localStorage.getItem('token')
  if (token) {
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})

http.interceptors.response.use(
  (res) => {
    const body = res.data as ApiResponse
    if (body.code !== 0) {
      ElMessage.error(body.message || '请求失败')
      return Promise.reject(new Error(body.message))
    }
    return res
  },
  (err) => {
    const status = err.response?.status
    const msg = err.response?.data?.message || err.message || '网络错误'
    if (status === 401) {
      localStorage.removeItem('token')
      localStorage.removeItem('user')
      if (router.currentRoute.value.path !== '/login') {
        router.push({ path: '/login', query: { redirect: router.currentRoute.value.fullPath } })
      }
    }
    ElMessage.error(msg)
    return Promise.reject(err)
  },
)

export async function request<T>(fn: () => Promise<{ data: ApiResponse<T> }>): Promise<T> {
  const res = await fn()
  return res.data.data
}

export default http
