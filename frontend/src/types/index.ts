export interface DeclarationPackage {
  id: number
  code: string
  name: string
  status: string
  owner: string
  tax_period: string
  created_at: string
  updated_at: string
  remark: string
}

export interface InvoiceSummary {
  id: number
  code: string
  name: string
  status: string
  owner: string
  output_summary: number
  created_at: string
  updated_at: string
  remark: string
  package_id: number | null
}

export interface TaxPeriod {
  id: number
  code: string
  name: string
  status: string
  owner: string
  input_list: string
  created_at: string
  updated_at: string
  remark: string
}

export interface CaliberDescription {
  id: number
  code: string
  name: string
  status: string
  owner: string
  description: string
  created_at: string
  updated_at: string
  remark: string
}

export interface DiscrepancyList {
  id: number
  code: string
  name: string
  status: string
  owner: string
  attachment_package: string
  risk_score: number | null
  risk_explanation: string
  created_at: string
  updated_at: string
  remark: string
  package_id: number | null
}

export interface Attachment {
  id: number
  code: string
  name: string
  status: string
  owner: string
  tax_period: string
  file_path: string
  file_size: number | null
  is_missing: boolean
  missing_days: number
  created_at: string
  updated_at: string
  remark: string
  package_id: number | null
}

export interface SubmissionRecord {
  id: number
  code: string
  name: string
  status: string
  owner: string
  output_summary: string
  submitted_at: string | null
  created_at: string
  updated_at: string
  remark: string
  package_id: number | null
}

export interface ProcessRecord {
  id: number
  code: string
  name: string
  status: string
  owner: string
  input_list: string
  created_at: string
  updated_at: string
  remark: string
  package_id: number | null
}

export interface ExceptionEvent {
  id: number
  code: string
  name: string
  status: string
  owner: string
  exception_type: string
  priority: string
  caliber_description: string
  assigned_to: string
  closed_at: string | null
  close_reason: string
  created_at: string
  updated_at: string
  remark: string
  package_id: number | null
  attachment_id: number | null
}

export interface Config {
  id: number
  key: string
  value: string
  description: string
  created_at: string
  updated_at: string
}

export interface TimelineEvent {
  id: number
  entity_type: string
  entity_id: number
  event_type: string
  event_description: string
  old_status: string
  new_status: string
  operator: string
  created_at: string
}

export interface DashboardStats {
  completeness_rate: number
  discrepancy_close_rate: number
  advance_days: number
  pending_items: number
  total_packages: number
  total_exceptions: number
  open_exceptions: number
  high_priority_exceptions: number
}

export interface RiskScoreResult {
  risk_score: number
  risk_level: string
  risk_explanation: string
  recommendations: string[]
}

export interface DiscrepancyCloseRateBreakdown {
  normal: number
  exception: number
  overtime: number
  manual_adjust: number
  total: number
  normal_rate: number
  exception_rate: number
  overtime_rate: number
  manual_adjust_rate: number
}

export interface CreateDeclarationPackageRequest {
  code: string
  name: string
  status?: string
  owner: string
  tax_period: string
  remark?: string
}

export interface UpdateDeclarationPackageRequest {
  name?: string
  status?: string
  owner?: string
  tax_period?: string
  remark?: string
}

export interface UpdatePackageStatusRequest {
  status: string
  operator?: string
}

export interface CreateInvoiceSummaryRequest {
  code: string
  name: string
  status?: string
  owner: string
  output_summary?: number
  remark?: string
  package_id?: number
}

export interface CreateAttachmentRequest {
  code: string
  name: string
  status?: string
  owner: string
  tax_period: string
  file_path?: string
  file_size?: number
  is_missing?: boolean
  remark?: string
  package_id?: number
}

export interface CreateExceptionEventRequest {
  code: string
  name: string
  status?: string
  owner: string
  exception_type: string
  priority?: string
  caliber_description?: string
  assigned_to?: string
  remark?: string
  package_id?: number
  attachment_id?: number
}

export interface CloseExceptionRequest {
  close_reason: string
  closed_by?: string
}

export interface ExportReportRequest {
  format: 'csv' | 'json'
  start_date?: string
  end_date?: string
  types?: string[]
}

export interface BatchRecalculateRequest {
  entity_types: string[]
}