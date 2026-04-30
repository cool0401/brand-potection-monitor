import { useState, useEffect, useCallback } from 'react'
import type { Keyword, MatchedCertificate, MonitorStatus } from './types'
import { api } from './api/client'
import { StatusBar } from './components/StatusBar'
import { KeywordManager } from './components/KeywordManager'
import { CertificateTable } from './components/CertificateTable'

export function App() {
  const [keywords, setKeywords] = useState<Keyword[]>([])
  const [certificates, setCertificates] = useState<MatchedCertificate[]>([])
  const [status, setStatus] = useState<MonitorStatus | null>(null)
  const [error, setError] = useState<string | null>(null)

  const fetchAll = useCallback(async () => {
    try {
      const [kws, certs, stat] = await Promise.all([
        api.keywords.list(),
        api.certificates.list(),
        api.status.get(),
      ])
      setKeywords(kws)
      setCertificates(certs)
      setStatus(stat)
      setError(null)
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : 'Could not reach the backend')
    }
  }, [])

  // Initial load + polling every 10 s
  useEffect(() => {
    fetchAll()
    const id = setInterval(fetchAll, 10_000)
    return () => clearInterval(id)
  }, [fetchAll])

  return (
    <div className="min-h-screen bg-gray-100">
      {/* Header */}
      <header className="bg-white border-b border-gray-200 shadow-sm">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-4 flex items-center justify-between">
          <div>
            <h1 className="text-lg font-bold text-gray-900 leading-tight">
              Brand Protection Monitor
            </h1>
            <p className="text-xs text-gray-500 mt-0.5">
              Certificate Transparency Log Surveillance
            </p>
          </div>
          <div className="flex items-center gap-2 text-sm text-gray-500">
            <span className="w-2 h-2 rounded-full bg-emerald-400 animate-pulse inline-block" />
            Live
          </div>
        </div>
      </header>

      <main className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8 space-y-6">
        {error && (
          <div className="bg-red-50 border border-red-200 rounded-md px-4 py-3 text-sm text-red-700">
            {error} — is the backend running on port 8080?
          </div>
        )}

        <StatusBar status={status} onRefresh={fetchAll} />

        <div className="grid grid-cols-1 lg:grid-cols-3 gap-6 items-start">
          <div className="lg:col-span-1">
            <KeywordManager
              keywords={keywords}
              onAdd={(kw) => setKeywords((prev) => [kw, ...prev])}
              onRemove={(id) => setKeywords((prev) => prev.filter((k) => k.id !== id))}
            />
          </div>
          <div className="lg:col-span-2">
            <CertificateTable certificates={certificates} />
          </div>
        </div>
      </main>
    </div>
  )
}
