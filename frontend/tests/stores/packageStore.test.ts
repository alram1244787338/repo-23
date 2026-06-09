import { describe, it, expect, vi } from 'vitest'
import { usePackageStore } from '@/stores'
import { createPinia, setActivePinia } from 'pinia'

describe('PackageStore', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
  })

  it('has initial state', () => {
    const store = usePackageStore()
    expect(store.packages).toEqual([])
    expect(store.currentPackage).toBeNull()
    expect(store.loading).toBe(false)
    expect(store.error).toBeNull()
  })

  it('fetchPackages action exists', () => {
    const store = usePackageStore()
    expect(typeof store.fetchPackages).toBe('function')
  })

  it('createPackage action exists', () => {
    const store = usePackageStore()
    expect(typeof store.createPackage).toBe('function')
  })

  it('updatePackage action exists', () => {
    const store = usePackageStore()
    expect(typeof store.updatePackage).toBe('function')
  })

  it('deletePackage action exists', () => {
    const store = usePackageStore()
    expect(typeof store.deletePackage).toBe('function')
  })
})