import { describe, it, expect, vi } from 'vitest'
import { useFormatDate } from '@/hooks'

describe('useFormatDate', () => {
  it('formats date correctly', () => {
    const { formatDate } = useFormatDate()
    const date = '2024-01-15T10:30:00Z'
    const formatted = formatDate(date)
    expect(formatted).toContain('2024')
  })

  it('formats status correctly', () => {
    const { formatStatus } = useFormatDate()
    expect(formatStatus('draft')).toBe('草稿')
    expect(formatStatus('completed')).toBe('已完成')
    expect(formatStatus('open')).toBe('开放')
  })

  it('formats exception type correctly', () => {
    const { formatExceptionType } = useFormatDate()
    expect(formatExceptionType('attachment_missing')).toBe('附件缺失')
    expect(formatExceptionType('period_mismatch')).toBe('期间错配')
  })

  it('formats priority correctly', () => {
    const { formatPriority } = useFormatDate()
    expect(formatPriority('high')).toBe('高')
    expect(formatPriority('medium')).toBe('中')
    expect(formatPriority('low')).toBe('低')
  })
})