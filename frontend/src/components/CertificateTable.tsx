import type { MatchedCertificate } from '../types'
import { api } from '../api/client'

interface Props {
  certificates: MatchedCertificate[]
}

export function CertificateTable({ certificates }: Props) {
  return (
    <div className="bg-white rounded-lg shadow-sm border border-gray-200">
      {/* Header */}
      <div className="flex items-center justify-between px-6 py-4 border-b border-gray-200">
        <h2 className="text-base font-semibold text-gray-900">
          Matched Certificates
          {certificates.length > 0 && (
            <span className="ml-2 text-sm font-normal text-gray-500">
              ({certificates.length})
            </span>
          )}
        </h2>
        <button
          onClick={() => api.export.csv()}
          disabled={certificates.length === 0}
          className="bg-emerald-600 text-white text-sm font-medium px-4 py-2 rounded-md
                     hover:bg-emerald-700 disabled:opacity-40 transition-colors"
        >
          Export CSV
        </button>
      </div>

      {certificates.length === 0 ? (
        <div className="px-6 py-12 text-center text-sm text-gray-400">
          No matches yet. Add keywords and wait for the next scan cycle.
        </div>
      ) : (
        <div className="overflow-x-auto">
          <table className="w-full text-sm">
            <thead>
              <tr className="bg-gray-50 text-left text-xs font-semibold text-gray-500 uppercase tracking-wide">
                <th className="px-4 py-3">Domain / SANs</th>
                <th className="px-4 py-3">Keyword Hit</th>
                <th className="px-4 py-3">Issuer</th>
                <th className="px-4 py-3">Expiry</th>
                <th className="px-4 py-3">Detected</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-gray-100">
              {certificates.map((cert) => (
                <tr
                  key={cert.id}
                  className="bg-red-50 hover:bg-red-100 transition-colors"
                >
                  <td className="px-4 py-3">
                    <div className="font-medium text-gray-900 truncate max-w-xs">
                      {cert.domain || <span className="text-gray-400">—</span>}
                    </div>
                    {cert.san_domains && cert.san_domains.length > 0 && (
                      <div className="text-xs text-gray-500 mt-0.5 truncate max-w-xs">
                        {cert.san_domains.slice(0, 3).join(', ')}
                        {cert.san_domains.length > 3 && ` +${cert.san_domains.length - 3} more`}
                      </div>
                    )}
                  </td>
                  <td className="px-4 py-3">
                    <span className="inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-semibold bg-red-100 text-red-800 border border-red-200">
                      {cert.matched_keyword}
                    </span>
                  </td>
                  <td className="px-4 py-3 text-gray-600 truncate max-w-[160px]">
                    {cert.issuer || <span className="text-gray-400">—</span>}
                  </td>
                  <td className="px-4 py-3 text-gray-600 whitespace-nowrap">
                    {cert.not_after
                      ? new Date(cert.not_after).toLocaleDateString()
                      : '—'}
                  </td>
                  <td className="px-4 py-3 text-gray-400 whitespace-nowrap">
                    {new Date(cert.created_at).toLocaleString()}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </div>
  )
}
