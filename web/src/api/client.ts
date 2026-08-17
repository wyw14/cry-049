import axios, { AxiosInstance } from 'axios'
import type { ApiError, Paginated } from '@/types/models'

const baseURL = '/api/v1'

function safeGetUserId(): string {
  try {
    if (typeof localStorage !== 'undefined' && localStorage.getItem) {
      return localStorage.getItem('pattern-user-id') || 'user-admin'
    }
  } catch {
    // ignore
  }
  return 'user-admin'
}

export const apiClient: AxiosInstance = axios.create({
  baseURL,
  timeout: 15000,
  headers: {
    'X-User-ID': safeGetUserId()
  }
})

apiClient.interceptors.request.use((cfg) => {
  const uid = localStorage.getItem('pattern-user-id')
  if (uid) {
    cfg.headers['X-User-ID'] = uid
  }
  return cfg
})

apiClient.interceptors.response.use(
  (resp) => resp,
  (err) => {
    if (err.response?.data) {
      const apiErr = err.response.data as ApiError
      err.apiError = apiErr
    }
    return Promise.reject(err)
  }
)

export async function listAssets(params: Record<string, any>): Promise<Paginated<any>> {
  const { data } = await apiClient.get('/assets', { params })
  return data
}

export async function getAsset(id: string): Promise<any> {
  const { data } = await apiClient.get(`/assets/${id}`)
  return data
}

export async function searchSimilarAssets(colors: string[]): Promise<any[]> {
  const { data } = await apiClient.get('/assets/search', { params: { color: colors } })
  return data
}

export async function listSources(params: Record<string, any>): Promise<Paginated<any>> {
  const { data } = await apiClient.get('/sources', { params })
  return data
}

export async function listColorCards(params: Record<string, any>): Promise<Paginated<any>> {
  const { data } = await apiClient.get('/color-cards', { params })
  return data
}

export async function createColorCard(payload: any): Promise<any> {
  const { data } = await apiClient.post('/color-cards', payload)
  return data
}

export async function updateColorCard(id: string, payload: any): Promise<any> {
  const { data } = await apiClient.patch(`/color-cards/${id}`, payload)
  return data
}

export async function deleteColorCard(id: string): Promise<void> {
  await apiClient.delete(`/color-cards/${id}`)
}

export async function listSchemes(params: Record<string, any>): Promise<Paginated<any>> {
  const { data } = await apiClient.get('/schemes', { params })
  return data
}

export async function getScheme(id: string): Promise<any> {
  const { data } = await apiClient.get(`/schemes/${id}`)
  return data
}

export async function createScheme(payload: any): Promise<any> {
  const { data } = await apiClient.post('/schemes', payload)
  return data
}

export async function submitScheme(id: string): Promise<any> {
  const { data } = await apiClient.post(`/schemes/${id}/submit`)
  return data
}

export async function approveScheme(id: string): Promise<any> {
  const { data } = await apiClient.post(`/schemes/${id}/approve`)
  return data
}

export async function rejectScheme(id: string): Promise<any> {
  const { data } = await apiClient.post(`/schemes/${id}/reject`)
  return data
}

export async function archiveScheme(id: string): Promise<any> {
  const { data } = await apiClient.post(`/schemes/${id}/archive`)
  return data
}

export async function toggleFavorite(id: string): Promise<any> {
  const { data } = await apiClient.post(`/schemes/${id}/favorite`)
  return data
}

export async function listExports(params: Record<string, any>): Promise<Paginated<any>> {
  const { data } = await apiClient.get('/exports', { params })
  return data
}

export async function createExport(payload: any): Promise<any> {
  const { data } = await apiClient.post('/exports', payload)
  return data
}

export async function approveExport(id: string): Promise<any> {
  const { data } = await apiClient.post(`/exports/${id}/approve`)
  return data
}

export async function rejectExport(id: string): Promise<any> {
  const { data } = await apiClient.post(`/exports/${id}/reject`)
  return data
}

export async function issueExport(id: string): Promise<any> {
  const { data } = await apiClient.post(`/exports/${id}/issue`)
  return data
}

export async function revokeExport(id: string): Promise<any> {
  const { data } = await apiClient.post(`/exports/${id}/revoke`)
  return data
}

export async function listRisks(params: Record<string, any>): Promise<Paginated<any>> {
  const { data } = await apiClient.get('/risks', { params })
  return data
}

export async function resolveRisk(id: string): Promise<void> {
  await apiClient.post(`/risks/${id}/resolve`)
}

export async function listAudit(params: Record<string, any>): Promise<Paginated<any>> {
  const { data } = await apiClient.get('/audit', { params })
  return data
}

export async function getAssetHistory(id: string): Promise<{ items: any[] }> {
  const { data } = await apiClient.get(`/assets/${id}/history`)
  return data
}
