import type { Keyword, MatchedCertificate, MonitorStatus } from '../types'

const BASE = 'http://localhost:8080/api'

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(`${BASE}${path}`, {
    headers: { 'Content-Type': 'application/json' },
    ...init,
  })
  if (res.status === 204) return undefined as T
  const body = await res.json().catch(() => ({ error: `HTTP ${res.status}` }))
  if (!res.ok) throw new Error(body.error ?? `HTTP ${res.status}`)
  return body as T
}

export const api = {
  keywords: {
    list: () => request<Keyword[]>('/keywords'),
    add: (keyword: string) =>
      request<Keyword>('/keywords', { method: 'POST', body: JSON.stringify({ keyword }) }),
    remove: (id: number) =>
      request<void>(`/keywords/${id}`, { method: 'DELETE' }),
  },
  certificates: {
    list: () => request<MatchedCertificate[]>('/certificates'),
  },
  status: {
    get: () => request<MonitorStatus>('/status'),
  },
  monitor: {
    trigger: () => request<{ message: string }>('/monitor/trigger', { method: 'POST' }),
  },
  export: {
    csv: () => window.open(`${BASE}/export/csv`, '_blank'),
  },
}
