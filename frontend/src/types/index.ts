export type AssetStatus = 'available' | 'assigned' | 'maintenance' | 'retired'
export type AssetCondition = 'new' | 'good' | 'fair' | 'poor'

export interface Employee {
  id: number
  name: string
  email: string
  department: string
  created_at: string
}

export interface Asset {
  id: number
  asset_type: string
  model: string
  serial_number: string
  asset_tag: string
  status: AssetStatus
  condition: AssetCondition
  notes?: string
  created_at: string
  updated_at: string
  assignee?: Employee
}

export interface AuditLog {
  id: number
  entity_type: string
  entity_id: number
  action: string
  actor: string
  before_state?: string
  after_state?: string
  created_at: string
}

export interface ReportSummary {
  total_assets: number
  available_count: number
  assigned_count: number
  maintenance_count: number
  retired_count: number
  overdue_count: number
  by_type: Record<string, number>
}

export interface CreateAssetInput {
  asset_type: string
  model: string
  serial_number: string
  asset_tag: string
  condition: AssetCondition
  notes?: string
  actor?: string
}

export interface AssignAssetInput {
  employee_id: number
  notes?: string
  actor?: string
}

export interface ReturnAssetInput {
  condition: AssetCondition
  notes?: string
  actor?: string
}
