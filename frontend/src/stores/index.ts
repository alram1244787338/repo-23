import { defineStore } from 'pinia'
import { ref } from 'vue'
import type { DeclarationPackage, DashboardStats, ExceptionEvent } from '@/types'
import { declarationPackageApi, dashboardApi, exceptionEventApi } from '@/api'

export const usePackageStore = defineStore('package', () => {
  const packages = ref<DeclarationPackage[]>([])
  const currentPackage = ref<DeclarationPackage | null>(null)
  const loading = ref(false)
  const error = ref<string | null>(null)

  const fetchPackages = async (limit = 20, offset = 0) => {
    loading.value = true
    error.value = null
    try {
      const response = await declarationPackageApi.getAll(limit, offset)
      packages.value = response.data
    } catch (e) {
      error.value = '获取申报资料包列表失败'
    } finally {
      loading.value = false
    }
  }

  const fetchPackageById = async (id: number) => {
    loading.value = true
    error.value = null
    try {
      const response = await declarationPackageApi.getById(id)
      currentPackage.value = response.data
    } catch (e) {
      error.value = '获取申报资料包详情失败'
    } finally {
      loading.value = false
    }
  }

  const createPackage = async (data: any) => {
    loading.value = true
    error.value = null
    try {
      const response = await declarationPackageApi.create(data)
      packages.value.unshift(response.data)
      return response.data
    } catch (e) {
      error.value = '创建申报资料包失败'
      return null
    } finally {
      loading.value = false
    }
  }

  const updatePackage = async (id: number, data: any) => {
    loading.value = true
    error.value = null
    try {
      const response = await declarationPackageApi.update(id, data)
      const index = packages.value.findIndex(p => p.id === id)
      if (index !== -1) {
        packages.value[index] = response.data
      }
      return response.data
    } catch (e) {
      error.value = '更新申报资料包失败'
      return null
    } finally {
      loading.value = false
    }
  }

  const deletePackage = async (id: number) => {
    loading.value = true
    error.value = null
    try {
      await declarationPackageApi.delete(id)
      packages.value = packages.value.filter(p => p.id !== id)
    } catch (e) {
      error.value = '删除申报资料包失败'
    } finally {
      loading.value = false
    }
  }

  return {
    packages,
    currentPackage,
    loading,
    error,
    fetchPackages,
    fetchPackageById,
    createPackage,
    updatePackage,
    deletePackage
  }
})

export const useDashboardStore = defineStore('dashboard', () => {
  const stats = ref<DashboardStats | null>(null)
  const loading = ref(false)
  const error = ref<string | null>(null)

  const fetchStats = async () => {
    loading.value = true
    error.value = null
    try {
      const response = await dashboardApi.getStats()
      stats.value = response.data
    } catch (e) {
      error.value = '获取驾驶舱统计数据失败'
    } finally {
      loading.value = false
    }
  }

  return {
    stats,
    loading,
    error,
    fetchStats
  }
})

export const useExceptionStore = defineStore('exception', () => {
  const exceptions = ref<ExceptionEvent[]>([])
  const loading = ref(false)
  const error = ref<string | null>(null)

  const fetchExceptions = async (limit = 20, offset = 0) => {
    loading.value = true
    error.value = null
    try {
      const response = await exceptionEventApi.getAll(limit, offset)
      exceptions.value = response.data
    } catch (e) {
      error.value = '获取异常事件列表失败'
    } finally {
      loading.value = false
    }
  }

  const fetchOpenExceptions = async (limit = 20, offset = 0) => {
    loading.value = true
    error.value = null
    try {
      const response = await exceptionEventApi.getOpenExceptions(limit, offset)
      exceptions.value = response.data
    } catch (e) {
      error.value = '获取开放异常事件列表失败'
    } finally {
      loading.value = false
    }
  }

  const closeException = async (id: number, closeReason: string, closedBy: string) => {
    loading.value = true
    error.value = null
    try {
      await exceptionEventApi.close(id, { close_reason: closeReason, closed_by: closedBy })
      const index = exceptions.value.findIndex(e => e.id === id)
      if (index !== -1) {
        exceptions.value[index].status = 'closed'
        exceptions.value[index].close_reason = closeReason
      }
    } catch (e) {
      error.value = '关闭异常事件失败'
    } finally {
      loading.value = false
    }
  }

  const assignException = async (id: number, assignedTo: string) => {
    loading.value = true
    error.value = null
    try {
      await exceptionEventApi.assign(id, assignedTo)
      const index = exceptions.value.findIndex(e => e.id === id)
      if (index !== -1) {
        exceptions.value[index].assigned_to = assignedTo
      }
    } catch (e) {
      error.value = '分派异常事件失败'
    } finally {
      loading.value = false
    }
  }

  return {
    exceptions,
    loading,
    error,
    fetchExceptions,
    fetchOpenExceptions,
    closeException,
    assignException
  }
})