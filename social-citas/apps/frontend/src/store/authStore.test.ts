import { describe, it, expect, beforeEach } from 'vitest'
import { useAuthStore } from '../store/authStore'

describe('authStore', () => {
  beforeEach(() => {
    // Reset store state
    useAuthStore.setState({ userId: null, token: null })
  })

  it('initial state is null', () => {
    const { userId, token } = useAuthStore.getState()
    expect(userId).toBeNull()
    expect(token).toBeNull()
  })

  it('login sets userId and token', () => {
    const { login } = useAuthStore.getState()
    login('42', 'jwt-token-abc')
    const { userId, token } = useAuthStore.getState()
    expect(userId).toBe('42')
    expect(token).toBe('jwt-token-abc')
  })

  it('logout clears userId and token', () => {
    const { login, logout } = useAuthStore.getState()
    login('42', 'jwt-token-abc')
    logout()
    const { userId, token } = useAuthStore.getState()
    expect(userId).toBeNull()
    expect(token).toBeNull()
  })
})
