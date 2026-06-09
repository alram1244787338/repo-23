export const statusColors: Record<string, string> = {
  draft: '#909399',
  reviewing: '#E6A23C',
  submitted: '#409EFF',
  completed: '#67C23A',
  archived: '#909399',
  pending: '#E6A23C',
  processing: '#409EFF',
  open: '#F56C6C',
  closed: '#67C23A',
  assigned: '#409EFF',
  active: '#67C23A',
  occupied: '#E6A23C'
}

export const priorityColors: Record<string, string> = {
  high: '#F56C6C',
  medium: '#E6A23C',
  low: '#67C23A'
}

export const exceptionTypeColors: Record<string, string> = {
  attachment_missing: '#F56C6C',
  period_mismatch: '#E6A23C',
  caliber_conflict: '#409EFF',
  data_error: '#909399'
}

export const getStatusColor = (status: string): string => {
  return statusColors[status] || '#909399'
}

export const getPriorityColor = (priority: string): string => {
  return priorityColors[priority] || '#909399'
}

export const getExceptionTypeColor = (type: string): string => {
  return exceptionTypeColors[type] || '#909399'
}

export const calculateCompletenessRate = (
  packageStatus: string,
  invoiceCompleteness: number,
  attachmentOnTime: number,
  exceptionClosed: number
): number => {
  const statusScore = {
    completed: 100,
    reviewing: 80,
    submitted: 60,
    draft: 40
  }[packageStatus] || 20

  return (
    statusScore * 0.3 +
    invoiceCompleteness * 0.25 +
    attachmentOnTime * 0.25 +
    exceptionClosed * 0.2
  )
}

export const validatePackageArchive = (exceptions: any[]): string | null => {
  const highPriorityOpen = exceptions.filter(
    e => e.status === 'open' && e.priority === 'high'
  )
  if (highPriorityOpen.length > 0) {
    return `存在 ${highPriorityOpen.length} 个高优先级异常事件未关闭，禁止归档`
  }
  return null
}

export const generatePackageCode = (): string => {
  const timestamp = Date.now().toString().slice(-6)
  return `PKG-${timestamp}`
}

export const generateInvoiceCode = (): string => {
  const timestamp = Date.now().toString().slice(-6)
  return `INV-${timestamp}`
}

export const generateExceptionCode = (): string => {
  const timestamp = Date.now().toString().slice(-6)
  return `EXC-${timestamp}`
}