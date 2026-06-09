import { describe, it, expect, vi, beforeEach } from 'vitest'
import { setActivePinia, createPinia } from 'pinia'
import { useDashboardStore } from '@/stores'

vi.mock('@/api', () => ({
  dashboardApi: {
    getStats: vi.fn().mockResolvedValue({
      data: {
        completeness_rate: 85.5,
        discrepancy_close_rate: 72.3,
        advance_days: 5,
        pending_items: 12,
        total_packages: 50,
        total_exceptions: 20,
        open_exceptions: 8,
        high_priority_exceptions: 3
      }
    })
  }
}))

describe('DashboardStore', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
  })

  it('has initial state', () => {
    const store = useDashboardStore()
    expect(store.stats).toBeNull()
    expect(store.loading).toBe(false)
    expect(store.error).toBeNull()
  })

  it('fetchStats action exists', () => {
    const store = useDashboardStore()
    expect(typeof store.fetchStats).toBe('function')
  })
})