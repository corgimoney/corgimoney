import { beforeEach, describe, expect, it, vi } from 'vitest'
import { checkSession, logout } from './auth'

const { get, post } = vi.hoisted(() => ({ get: vi.fn(), post: vi.fn() }))
vi.mock('ky', () => ({
  default: { create: () => ({ get, post }) },
}))
vi.mock('@/env', () => ({ env: { VITE_SERVER_URL: '/api' } }))

const storage = new Map<string, string>()

beforeEach(() => {
  get.mockReset()
  post.mockReset()
  storage.clear()
  vi.stubGlobal('localStorage', {
    getItem: (key: string) => storage.get(key) ?? null,
    setItem: (key: string, value: string) => storage.set(key, value),
    removeItem: (key: string) => storage.delete(key),
  })
})

describe('session auth', () => {
  it('reports authenticated and deletes the legacy JWT', async () => {
    storage.set('token', 'old-jwt')
    get.mockReturnValue({
      json: async () => ({ authenticated: true }),
    })
    await expect(checkSession()).resolves.toBe(true)
    expect(get).toHaveBeenCalledWith('auth/session')
    expect(storage.has('token')).toBe(false)
  })

  it('reports unauthenticated on error', async () => {
    get.mockReturnValue({
      json: async () => {
        throw new Error('network')
      },
    })
    await expect(checkSession()).resolves.toBe(false)
  })

  it('logout destroys the server session and clears local keys', async () => {
    storage.set('token', 'old-jwt')
    storage.set('householdId', '7')
    post.mockResolvedValue({})
    await logout()
    expect(post).toHaveBeenCalledWith('auth/logout')
    expect(storage.size).toBe(0)
  })

  it('logout still clears local keys when the request fails', async () => {
    storage.set('householdId', '7')
    post.mockRejectedValue(new Error('network'))
    await logout()
    expect(storage.size).toBe(0)
  })
})
