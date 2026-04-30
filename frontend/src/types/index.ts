export interface Keyword {
  id: number
  keyword: string
  created_at: string
}

export interface MatchedCertificate {
  id: number
  domain: string
  issuer: string
  not_before: string
  not_after: string
  matched_keyword: string
  san_domains: string[]
  log_index: number
  created_at: string
}

export interface MonitorStatus {
  is_running: boolean
  last_run_at: string | null
  certs_processed_last_cycle: number
  total_matched: number
}
