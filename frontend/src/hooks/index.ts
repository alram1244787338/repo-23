import { ref, onMounted, onUnmounted } from 'vue'

export function useLoading(initialState = false) {
  const loading = ref(initialState)

  const startLoading = () => {
    loading.value = true
  }

  const stopLoading = () => {
    loading.value = false
  }

  return {
    loading,
    startLoading,
    stopLoading
  }
}

export function useAsync<T>(asyncFn: () => Promise<T>) {
  const data = ref<T | null>(null)
  const loading = ref(false)
  const error = ref<string | null>(null)

  const execute = async () => {
    loading.value = true
    error.value = null
    try {
      data.value = await asyncFn()
    } catch (e: any) {
      error.value = e.message || '执行失败'
    } finally {
      loading.value = false
    }
  }

  return {
    data,
    loading,
    error,
    execute
  }
}

export function usePolling(fn: () => void, interval: number) {
  let timer: number | null = null

  const start = () => {
    if (timer) return
    timer = window.setInterval(fn, interval)
  }

  const stop = () => {
    if (timer) {
      window.clearInterval(timer)
      timer = null
    }
  }

  onMounted(() => {
    start()
  })

  onUnmounted(() => {
    stop()
  })

  return {
    start,
    stop
  }
}

export function useFormatDate() {
  const formatDate = (dateString: string) => {
    if (!dateString) return ''
    const date = new Date(dateString)
    return date.toLocaleString('zh-CN', {
      year: 'numeric',
      month: '2-digit',
      day: '2-digit',
      hour: '2-digit',
      minute: '2-digit'
    })
  }

  const formatStatus = (status: string) => {
    const statusMap: Record<string, string> = {
      draft: '草稿',
      reviewing: '复核中',
      submitted: '已提交',
      completed: '已完成',
      archived: '已归档',
      pending: '待处理',
      processing: '处理中',
      open: '开放',
      closed: '已关闭',
      assigned: '已分派',
      active: '活跃',
      occupied: '占用'
    }
    return statusMap[status] || status
  }

  const formatPriority = (priority: string) => {
    const priorityMap: Record<string, string> = {
      high: '高',
      medium: '中',
      low: '低'
    }
    return priorityMap[priority] || priority
  }

  const formatExceptionType = (type: string) => {
    const typeMap: Record<string, string> = {
      attachment_missing: '附件缺失',
      period_mismatch: '期间错配',
      caliber_conflict: '口径冲突',
      data_error: '数据错误'
    }
    return typeMap[type] || type
  }

  return {
    formatDate,
    formatStatus,
    formatPriority,
    formatExceptionType
  }
}

export function useExport() {
  const exportToCSV = (data: any[], filename: string) => {
    const headers = Object.keys(data[0] || {})
    const csvContent = [
      headers.join(','),
      ...data.map(row => headers.map(h => row[h]).join(','))
    ].join('\n')
    
    const blob = new Blob([csvContent], { type: 'text/csv;charset=utf-8;' })
    const link = document.createElement('a')
    link.href = URL.createObjectURL(blob)
    link.download = `${filename}.csv`
    link.click()
  }

  const exportToJSON = (data: any, filename: string) => {
    const jsonContent = JSON.stringify(data, null, 2)
    const blob = new Blob([jsonContent], { type: 'application/json;charset=utf-8;' })
    const link = document.createElement('a')
    link.href = URL.createObjectURL(blob)
    link.download = `${filename}.json`
    link.click()
  }

  return {
    exportToCSV,
    exportToJSON
  }
}