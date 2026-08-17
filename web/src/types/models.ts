export interface Source {
  id: string
  title: string
  author_name: string
  author_contact?: string
  license_url?: string
  collection_time: string
  authorization: {
    commercial_use: boolean
    editorial_use: boolean
    internal_use: boolean
    expires_at?: string | null
    region?: string
  }
  status: 'unconfirmed' | 'confirmed' | 'rejected'
  notes?: string
  version: number
}

export interface Asset {
  id: string
  source_id: string
  title: string
  sha256: string
  mime_type: string
  size_bytes: number
  thumbnail_key?: string
  original_key: string
  dominant_colors: string[]
  color_override?: string[]
  status: 'draft' | 'active' | 'merged' | 'deprecated'
  merged_into?: string | null
  replaces?: string | null
  version: number
}

export interface ColorCard {
  id: string
  name: string
  code: string
  hex_value: string
  rgb_value?: string
  crafts: string[]
  status: string
  version: number
}

export interface Scheme {
  id: string
  name: string
  description?: string
  status: 'draft' | 'submitted' | 'approved' | 'rejected' | 'archived'
  asset_refs: Array<{ asset_id: string; display_order: number }>
  palette_refs: Array<{ color_card_id: string }>
  favorite: boolean
  version: number
}

export interface ExportApplication {
  id: string
  scheme_id: string
  applicant_id: string
  reviewer_id?: string
  purpose: 'presentation' | 'manufacturing' | 'client' | 'archive'
  notes?: string
  watermark: {
    enabled: boolean
    text?: string
    opacity?: number
    position?: string
  }
  status: 'pending' | 'approved' | 'rejected' | 'expired' | 'revoked' | 'issued'
  valid_from: string
  valid_until: string
  issued_at?: string | null
  package_key?: string
  idempotency_key?: string
  version: number
}

export interface Risk {
  id: string
  kind: string
  severity: 'info' | 'warning' | 'critical'
  asset_id?: string
  scheme_id?: string
  source_id?: string
  message: string
  resolved: boolean
  resolved_at?: string | null
  created_at: string
}

export interface AuditEntry {
  id: string
  request_id: string
  actor_id: string
  action: string
  resource: string
  resource_id: string
  detail?: string
  occurred_at: string
}

export interface User {
  id: string
  username: string
  email: string
  role: 'admin' | 'reviewer' | 'designer' | 'visitor'
  status: string
}

export interface Paginated<T> {
  items: T[]
  total: number
  page: number
  size: number
}

export interface ApiError {
  code: string
  message: string
  field_errors?: Record<string, string>
  request_id: string
}
