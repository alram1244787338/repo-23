import { describe, it, expect, vi, beforeEach } from 'vitest'
import { setActivePinia, createPinia } from 'pinia'
import { useExceptionStore } from '@/stores'

vi.mock('@/api', () => ({
  exceptionEventApi: {
    getAll: vi.fn().mockResolvedValue({
      data: [
        { id: 1, code: 'EXC-001', name: '附件缺失异常', status: 'open', priority: 'high' },
        { id: 2, code: 'EXC-002', name: '期间错配异常', status: 'closed', priority: 'medium' }
      ]
    }),
    close: vi.fn().mockResolvedValue({ data: { success: true } }),
    assign: vi.fn().mockResolvedValue({ data: { success: true } })
  }
}))

describe('ExceptionStore', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
  })

  it('has initial state', () => {
    const store = useExceptionStore()
    expect(store.exceptions).toEqual([])
    expect(store.loading).toBe(false)
    expect(store.error).toBeNull()
  })

  it('fetchExceptions action exists', () => {
    const store = useExceptionStore()
    expect(typeof store.fetchExceptions).toBe('function')
  })

  it('closeException action exists', () => {
    const store = useExceptionStore()
    expect(typeof store.closeException).toBe('function')
  })
})