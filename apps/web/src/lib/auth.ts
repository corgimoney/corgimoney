import { t } from '@lingui/core/macro'
import { notifyError } from './notifications'
import {
  LEGACY_LOCAL_STORAGE_TOKEN_KEY,
  LOCAL_STORAGE_HOUSEHOLD_ID_KEY,
} from '@/constant'
import { env } from '@/env'
import ky from 'ky'

// Browser auth is a server-side session in an httpOnly cookie. The
// frontend never sees a credential; it only asks the API whether the
// session is live and tells it to destroy the session on logout. These
// are the only non-Relay API calls in the app.
const authRequest = ky.create({
  prefix: env.VITE_SERVER_URL,
  credentials: 'include',
  headers: { 'X-Requested-With': 'XMLHttpRequest' },
})

export async function checkSession(): Promise<boolean> {
  // Hard cut from JWTs: drop any pre-session token still lying around.
  localStorage.removeItem(LEGACY_LOCAL_STORAGE_TOKEN_KEY)
  try {
    const { authenticated } = await authRequest
      .get('auth/session')
      .json<{ authenticated: boolean }>()
    return authenticated
  } catch {
    return false
  }
}

export async function logout() {
  try {
    await authRequest.post('auth/logout')
  } catch {
    // Even if the request fails, clear local state; the session row
    // expires on its own and the cookie is useless without it.
  }
  localStorage.removeItem(LEGACY_LOCAL_STORAGE_TOKEN_KEY)
  localStorage.removeItem(LOCAL_STORAGE_HOUSEHOLD_ID_KEY)
}

// Detects when a household-scoped GraphQL query fails because the caller is
// no longer a member of the active household. Patterns map to:
//   - ent NotFoundError after privacy filter rejects the row
//     ("ent: household not found", "ent: user_household not found")
//   - privacy.Denyf messages from privacy rules in ent/rules/privacy.go
//     ("FilterMemberHousehold", "missing household context")
// Keep in sync with backend privacy rule names.
export function isMembershipRevokedError(error: unknown): boolean {
  if (!error) return false
  const msg = error instanceof Error ? error.message : String(error)
  if (!msg) return false
  const lower = msg.toLowerCase()
  return (
    lower.includes('household not found') ||
    lower.includes('user_household not found') ||
    lower.includes('userhousehold not found') ||
    lower.includes('filtermemberhousehold') ||
    lower.includes('filtercomembers') ||
    lower.includes('unauthenticated member household') ||
    lower.includes('missing household context')
  )
}

export function clearHouseholdScopedStorage() {
  localStorage.removeItem(LOCAL_STORAGE_HOUSEHOLD_ID_KEY)
}

export function handleHouseholdError(error: unknown) {
  if (!isMembershipRevokedError(error)) return
  // Multiple failing queries can describe the same revoked membership.
  if (!localStorage.getItem(LOCAL_STORAGE_HOUSEHOLD_ID_KEY)) return
  clearHouseholdScopedStorage()
  notifyError(t`You no longer have access to this household.`)
}
