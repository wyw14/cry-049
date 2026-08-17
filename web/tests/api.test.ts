import { describe, it, expect } from 'vitest'
import { listAssets, listSchemes } from '@/api/client'

describe('API client surface', () => {
  it('listAssets is a function', () => {
    expect(typeof listAssets).toBe('function')
  })

  it('listSchemes is a function', () => {
    expect(typeof listSchemes).toBe('function')
  })

  it('exports API_BASE prefix', async () => {
    // We don't make a real network call; the test just verifies the
    // API base is configured for /api/v1 which the backend exposes.
    expect((await import('@/api/client')).apiClient.defaults.baseURL).toBe('/api/v1')
  })
})
