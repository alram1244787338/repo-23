import { describe, it, expect } from 'vitest'
import { calculateCompletenessRate, validatePackageArchive, generatePackageCode } from '@/utils'

describe('Utils', () => {
  describe('calculateCompletenessRate', () => {
    it('calculates correctly for completed package', () => {
      const rate = calculateCompletenessRate('completed', 100, 100, 100)
      expect(rate).toBe(100)
    })

    it('calculates correctly for draft package', () => {
      const rate = calculateCompletenessRate('draft', 50, 50, 50)
      expect(rate).toBeLessThan(60)
    })

    it('calculates correctly with partial completeness', () => {
      const rate = calculateCompletenessRate('reviewing', 80, 70, 90)
      expect(rate).toBeGreaterThan(70)
      expect(rate).toBeLessThan(90)
    })
  })

  describe('validatePackageArchive', () => {
    it('returns null when no high priority open exceptions', () => {
      const exceptions = [
        { status: 'closed', priority: 'high' },
        { status: 'open', priority: 'low' }
      ]
      const result = validatePackageArchive(exceptions)
      expect(result).toBeNull()
    })

    it('returns error message when high priority open exceptions exist', () => {
      const exceptions = [
        { status: 'open', priority: 'high' }
      ]
      const result = validatePackageArchive(exceptions)
      expect(result).toContain('高优先级异常事件')
    })
  })

  describe('generatePackageCode', () => {
    it('generates a valid package code', () => {
      const code = generatePackageCode()
      expect(code).toMatch(/^PKG-\d{6}$/)
    })
  })
})