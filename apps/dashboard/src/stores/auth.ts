import { reactive } from 'vue'
import { apiRequest } from '@/api/client'
import type { AuthStatus } from '@/api/types'

export const authState = reactive({
  loaded: false,
  loading: false,
  pinConfigured: false,
  authenticated: false,
  error: '',
})

let inflight: Promise<void> | null = null

export async function loadAuthStatus(force = false): Promise<void> {
  if (authState.loaded && !force) return
  if (inflight) return inflight
  authState.loading = true
  authState.error = ''
  inflight = (async () => {
    try {
      const status = await apiRequest<AuthStatus>('/auth/status')
      authState.pinConfigured = status.pin_configured
      authState.authenticated = status.authenticated
    } catch (error) {
      authState.authenticated = false
      authState.error = error instanceof Error ? error.message : 'Gagal memeriksa status autentikasi.'
    } finally {
      authState.loaded = true
      authState.loading = false
      inflight = null
    }
  })()
  return inflight
}

export async function setupPin(pin: string): Promise<void> {
  await apiRequest('/auth/setup', { method: 'POST', body: { pin } })
  authState.pinConfigured = true
  authState.authenticated = true
  authState.loaded = true
}

export async function loginWithPin(pin: string): Promise<void> {
  await apiRequest('/auth/login', { method: 'POST', body: { pin } })
  authState.authenticated = true
  authState.loaded = true
}

export async function logoutOwner(): Promise<void> {
  try {
    await apiRequest('/auth/logout', { method: 'POST' })
  } finally {
    authState.authenticated = false
  }
}
