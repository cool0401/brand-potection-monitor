import { useState } from 'react'
import type { Keyword } from '../types'
import { api } from '../api/client'

interface Props {
  keywords: Keyword[]
  onAdd: (kw: Keyword) => void
  onRemove: (id: number) => void
}

export function KeywordManager({ keywords, onAdd, onRemove }: Props) {
  const [input, setInput] = useState('')
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)

  const handleAdd = async (e: React.FormEvent) => {
    e.preventDefault()
    const value = input.trim()
    if (!value) return

    setBusy(true)
    setError('')
    try {
      const kw = await api.keywords.add(value)
      onAdd(kw)
      setInput('')
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : 'Failed to add keyword')
    } finally {
      setBusy(false)
    }
  }

  const handleRemove = async (id: number) => {
    try {
      await api.keywords.remove(id)
      onRemove(id)
    } catch (err) {
      console.error('remove keyword failed', err)
    }
  }

  return (
    <div className="bg-white rounded-lg shadow-sm border border-gray-200 p-6 h-fit">
      <h2 className="text-base font-semibold text-gray-900 mb-4">Monitored Keywords</h2>

      <form onSubmit={handleAdd} className="flex gap-2 mb-4">
        <input
          type="text"
          value={input}
          onChange={(e) => setInput(e.target.value)}
          placeholder="e.g. mycompany"
          className="flex-1 min-w-0 border border-gray-300 rounded-md px-3 py-2 text-sm
                     focus:outline-none focus:ring-2 focus:ring-blue-500 focus:border-blue-500"
        />
        <button
          type="submit"
          disabled={busy || !input.trim()}
          className="shrink-0 bg-blue-600 text-white text-sm font-medium px-4 py-2 rounded-md
                     hover:bg-blue-700 disabled:opacity-40 transition-colors"
        >
          Add
        </button>
      </form>

      {error && <p className="text-red-600 text-sm mb-3">{error}</p>}

      {keywords.length === 0 ? (
        <p className="text-sm text-gray-400 text-center py-6">
          No keywords yet — add one above to start monitoring.
        </p>
      ) : (
        <ul className="space-y-2">
          {keywords.map((kw) => (
            <li
              key={kw.id}
              className="flex items-center justify-between bg-gray-50 border border-gray-100 rounded-md px-3 py-2"
            >
              <span className="text-sm font-mono text-gray-800 truncate">{kw.keyword}</span>
              <button
                onClick={() => handleRemove(kw.id)}
                className="ml-2 shrink-0 text-red-500 hover:text-red-700 text-xs font-medium transition-colors"
              >
                Remove
              </button>
            </li>
          ))}
        </ul>
      )}
    </div>
  )
}
