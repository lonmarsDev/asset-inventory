import type {
  Asset,
  AssignAssetInput,
  AuditLog,
  CreateAssetInput,
  Employee,
  ReportSummary,
  ReturnAssetInput,
} from '../types'

const API_URL = import.meta.env.VITE_API_URL ?? 'http://localhost:8080'

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const response = await fetch(`${API_URL}${path}`, {
    headers: { 'Content-Type': 'application/json', ...(init?.headers ?? {}) },
    ...init,
  })

  if (!response.ok) {
    const body = await response.json().catch(() => ({}))
    throw new Error(body.error ?? `Request failed (${response.status})`)
  }

  return response.json()
}

export const api = {
  health: () => request<{ status: string }>('/api/health'),
  listEmployees: () => request<Employee[]>('/api/employees'),
  searchAssets: (params: Record<string, string>) => {
    const query = new URLSearchParams(params).toString()
    return request<Asset[]>(`/api/assets${query ? `?${query}` : ''}`)
  },
  createAsset: (payload: CreateAssetInput) =>
    request<Asset>('/api/assets', { method: 'POST', body: JSON.stringify(payload) }),
  assignAsset: (id: number, payload: AssignAssetInput) =>
    request<Asset>(`/api/assets/${id}/assign`, { method: 'POST', body: JSON.stringify(payload) }),
  returnAsset: (id: number, payload: ReturnAssetInput) =>
    request<Asset>(`/api/assets/${id}/return`, { method: 'POST', body: JSON.stringify(payload) }),
  listAudit: (params: Record<string, string> = {}) => {
    const query = new URLSearchParams(params).toString()
    return request<AuditLog[]>(`/api/audit${query ? `?${query}` : ''}`)
  },
  reportSummary: () => request<ReportSummary>('/api/reports/summary'),
}
