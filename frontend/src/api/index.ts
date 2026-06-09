import axios from 'axios'
import type {
  DeclarationPackage,
  InvoiceSummary,
  TaxPeriod,
  CaliberDescription,
  DiscrepancyList,
  Attachment,
  SubmissionRecord,
  ProcessRecord,
  ExceptionEvent,
  Config,
  TimelineEvent,
  DashboardStats,
  RiskScoreResult,
  DiscrepancyCloseRateBreakdown,
  CreateDeclarationPackageRequest,
  UpdateDeclarationPackageRequest,
  UpdatePackageStatusRequest,
  CreateInvoiceSummaryRequest,
  CreateAttachmentRequest,
  CreateExceptionEventRequest,
  CloseExceptionRequest,
  ExportReportRequest,
  BatchRecalculateRequest
} from '@/types'

const api = axios.create({
  baseURL: '/api/v1',
  timeout: 10000,
  headers: {
    'Content-Type': 'application/json'
  }
})

export const declarationPackageApi = {
  getAll: (limit = 20, offset = 0) => 
    api.get<DeclarationPackage[]>(`/packages?limit=${limit}&offset=${offset}`),
  
  getById: (id: number) => 
    api.get<DeclarationPackage>(`/packages/${id}`),
  
  create: (data: CreateDeclarationPackageRequest) => 
    api.post<DeclarationPackage>('/packages', data),
  
  update: (id: number, data: UpdateDeclarationPackageRequest) => 
    api.put<DeclarationPackage>(`/packages/${id}`, data),
  
  delete: (id: number) => 
    api.delete(`/packages/${id}`),
  
  updateStatus: (id: number, data: UpdatePackageStatusRequest) => 
    api.post(`/packages/${id}/status`, data),
  
  getCompletenessRate: (id: number) => 
    api.get<{ completeness_rate: number }>(`/packages/${id}/completeness`)
}

export const invoiceSummaryApi = {
  getAll: (limit = 20, offset = 0) => 
    api.get<InvoiceSummary[]>(`/invoices?limit=${limit}&offset=${offset}`),
  
  getById: (id: number) => 
    api.get<InvoiceSummary>(`/invoices/${id}`),
  
  getByPackageId: (packageId: number) => 
    api.get<InvoiceSummary[]>(`/invoices/package/${packageId}`),
  
  create: (data: CreateInvoiceSummaryRequest) => 
    api.post<InvoiceSummary>('/invoices', data),
  
  update: (id: number, data: Partial<InvoiceSummary>) => 
    api.put<InvoiceSummary>(`/invoices/${id}`, data),
  
  delete: (id: number) => 
    api.delete(`/invoices/${id}`)
}

export const taxPeriodApi = {
  getAll: (limit = 20, offset = 0) => 
    api.get<TaxPeriod[]>(`/tax-periods?limit=${limit}&offset=${offset}`),
  
  getById: (id: number) => 
    api.get<TaxPeriod>(`/tax-periods/${id}`),
  
  create: (data: Partial<TaxPeriod>) => 
    api.post<TaxPeriod>('/tax-periods', data),
  
  update: (id: number, data: Partial<TaxPeriod>) => 
    api.put<TaxPeriod>(`/tax-periods/${id}`, data),
  
  delete: (id: number) => 
    api.delete(`/tax-periods/${id}`)
}

export const caliberDescriptionApi = {
  getAll: (limit = 20, offset = 0) => 
    api.get<CaliberDescription[]>(`/calibers?limit=${limit}&offset=${offset}`),
  
  getById: (id: number) => 
    api.get<CaliberDescription>(`/calibers/${id}`),
  
  create: (data: Partial<CaliberDescription>) => 
    api.post<CaliberDescription>('/calibers', data),
  
  update: (id: number, data: Partial<CaliberDescription>) => 
    api.put<CaliberDescription>(`/calibers/${id}`, data),
  
  delete: (id: number) => 
    api.delete(`/calibers/${id}`)
}

export const discrepancyListApi = {
  getAll: (limit = 20, offset = 0) => 
    api.get<DiscrepancyList[]>(`/discrepancies?limit=${limit}&offset=${offset}`),
  
  getById: (id: number) => 
    api.get<DiscrepancyList>(`/discrepancies/${id}`),
  
  create: (data: Partial<DiscrepancyList>) => 
    api.post<DiscrepancyList>('/discrepancies', data),
  
  update: (id: number, data: Partial<DiscrepancyList>) => 
    api.put<DiscrepancyList>(`/discrepancies/${id}`, data),
  
  delete: (id: number) => 
    api.delete(`/discrepancies/${id}`),
  
  review: (id: number, reviewer: string) => 
    api.post<RiskScoreResult>(`/discrepancies/${id}/review`, { reviewer }),
  
  getCloseRateBreakdown: () => 
    api.get<DiscrepancyCloseRateBreakdown>('/discrepancies/close-rate')
}

export const attachmentApi = {
  getAll: (limit = 20, offset = 0) => 
    api.get<Attachment[]>(`/attachments?limit=${limit}&offset=${offset}`),
  
  getById: (id: number) => 
    api.get<Attachment>(`/attachments/${id}`),
  
  getByPackageId: (packageId: number) => 
    api.get<Attachment[]>(`/attachments/package/${packageId}`),
  
  create: (data: CreateAttachmentRequest) => 
    api.post<Attachment>('/attachments', data),
  
  update: (id: number, data: Partial<Attachment>) => 
    api.put<Attachment>(`/attachments/${id}`, data),
  
  delete: (id: number) => 
    api.delete(`/attachments/${id}`)
}

export const submissionRecordApi = {
  getAll: (limit = 20, offset = 0) => 
    api.get<SubmissionRecord[]>(`/submissions?limit=${limit}&offset=${offset}`),
  
  getById: (id: number) => 
    api.get<SubmissionRecord>(`/submissions/${id}`),
  
  getByPackageId: (packageId: number) => 
    api.get<SubmissionRecord[]>(`/submissions/package/${packageId}`),
  
  create: (data: Partial<SubmissionRecord>) => 
    api.post<SubmissionRecord>('/submissions', data),
  
  update: (id: number, data: Partial<SubmissionRecord>) => 
    api.put<SubmissionRecord>(`/submissions/${id}`, data),
  
  delete: (id: number) => 
    api.delete(`/submissions/${id}`)
}

export const processRecordApi = {
  getAll: (limit = 20, offset = 0) => 
    api.get<ProcessRecord[]>(`/process-records?limit=${limit}&offset=${offset}`),
  
  getById: (id: number) => 
    api.get<ProcessRecord>(`/process-records/${id}`),
  
  getByPackageId: (packageId: number) => 
    api.get<ProcessRecord[]>(`/process-records/package/${packageId}`),
  
  create: (data: Partial<ProcessRecord>) => 
    api.post<ProcessRecord>('/process-records', data),
  
  update: (id: number, data: Partial<ProcessRecord>) => 
    api.put<ProcessRecord>(`/process-records/${id}`, data),
  
  delete: (id: number) => 
    api.delete(`/process-records/${id}`)
}

export const exceptionEventApi = {
  getAll: (limit = 20, offset = 0) => 
    api.get<ExceptionEvent[]>(`/exceptions?limit=${limit}&offset=${offset}`),
  
  getOpenExceptions: (limit = 20, offset = 0) => 
    api.get<ExceptionEvent[]>(`/exceptions/open?limit=${limit}&offset=${offset}`),
  
  getById: (id: number) => 
    api.get<ExceptionEvent>(`/exceptions/${id}`),
  
  create: (data: CreateExceptionEventRequest) => 
    api.post<ExceptionEvent>('/exceptions', data),
  
  update: (id: number, data: Partial<ExceptionEvent>) => 
    api.put<ExceptionEvent>(`/exceptions/${id}`, data),
  
  delete: (id: number) => 
    api.delete(`/exceptions/${id}`),
  
  close: (id: number, data: CloseExceptionRequest) => 
    api.put(`/exceptions/${id}/close`, data),
  
  assign: (id: number, assignedTo: string) => 
    api.put(`/exceptions/${id}/assign`, { assigned_to: assignedTo })
}

export const dashboardApi = {
  getStats: () => 
    api.get<DashboardStats>('/dashboard/stats'),
  
  getTimeline: (entityType?: string, entityId?: number) => {
    const params = new URLSearchParams()
    if (entityType) params.append('entity_type', entityType)
    if (entityId) params.append('entity_id', entityId.toString())
    return api.get<TimelineEvent[]>(`/dashboard/timeline?${params.toString()}`)
  },
  
  getCompletenessRate: (packageId: number) => 
    api.get<{ completeness_rate: number }>(`/dashboard/completeness/${packageId}`)
}

export const reportApi = {
  export: (data: ExportReportRequest) => 
    api.post<string>('/reports/export', data)
}

export const configApi = {
  getAll: () => 
    api.get<Config[]>('/configs'),
  
  getByKey: (key: string) => 
    api.get<Config>(`/configs/${key}`),
  
  upsert: (key: string, value: string, description?: string) => 
    api.put<Config>(`/configs/${key}`, { value, description }),
  
  delete: (key: string) => 
    api.delete(`/configs/${key}`)
}

export const batchApi = {
  recalculate: (data: BatchRecalculateRequest) => 
    api.post('/batch/recalculate', data)
}

export default api