import type { MonitorStatus } from '../types'
import { api } from '../api/client'

interface Props {
  status: MonitorStatus | null
  onRefresh: () => void
}

export function StatusBar({ status, onRefresh }: Props) {
  const handleTrigger = async () => {
    try {
      await api.monitor.trigger()
      setTimeout(onRefresh, 500)
    } catch (e) {
      console.error('trigger failed', e)
    }
  }

  return (
    <div className="bg-white rounded-lg shadow-sm border border-gray-200 p-4 mb-6">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div className="flex flex-wrap items-center gap-6">
          {/* Live indicator */}
          <div className="flex items-center gap-2">
            <span
              className={`inline-block w-2.5 h-2.5 rounded-full ${
                status?.is_running
                  ? 'bg-amber-400 animate-pulse'
                  : 'bg-emerald-400'
              }`}
            />
            <span className="text-sm font-medium text-gray-700">
              {status?.is_running ? 'Processing…' : 'Monitor Active'}
            </span>
          </div>

          {/* Cycle stats */}
          <div className="text-sm text-gray-600">
            <span className="font-semibold text-gray-900">
              {status?.certs_processed_last_cycle ?? 0}
            </span>{' '}
            certs last cycle
          </div>

          <div className="text-sm text-gray-600">
            <span className="font-semibold text-red-600">
              {status?.total_matched ?? 0}
            </span>{' '}
            total matches
          </div>

          {status?.last_run_at && (
            <div className="text-sm text-gray-400">
              Last run: {new Date(status.last_run_at).toLocaleString()}
            </div>
          )}
        </div>

        <button
          onClick={handleTrigger}
          className="shrink-0 bg-blue-600 text-white text-sm font-medium px-4 py-2 rounded-md hover:bg-blue-700 active:bg-blue-800 transition-colors"
        >
          Trigger Scan Now
        </button>
      </div>
    </div>
  )
}
