import type { Session } from './accounts'
import { api } from './client'
import { t } from '../i18n/t'

/** Another site people can sign in with. */
export type Provider = { id: string; name: string; linked: boolean }
export type Signup = { email: string; firstName: string; lastName: string }

export const getProviders = (signal?: AbortSignal) => api<Provider[]>('/oauth', { signal })
/** An address to open as a page: it leads to the other site and back. */
export const oauthAddress = (id: string, link = false) => `/api/oauth/${id}/start${link ? '?link=true' : ''}`

export const getSignup = (token: string) => api<Signup>('/oauth/signup', { method: 'POST', body: { token } })
export const completeSignup = (body: Record<string, string>) =>
  api<Session>('/oauth/signup/complete', { method: 'POST', body })

export const getLogins = (signal?: AbortSignal) => api<Provider[]>('/profile/logins', { signal })
export const unlink = (id: string) => api<Provider[]>(`/profile/logins/${id}`, { method: 'DELETE' })

/** Why someone came back from the other site without success. */
const problems: Record<string, string> = {
  refused: t('You didn’t agree on the other site, so nothing happened.'),
  expired: t('That took too long, or started in another browser. Please try again.'),
  known_email: t('You already have an account with this email address. Sign in with your password, then connect the other site in your profile.'),
  unverified: t('The other site hasn’t confirmed your email address yet. Confirm it there first.'),
  taken: t('This account is already connected to somebody on Matchy.'),
}
export const oauthProblem = (code: string | null) =>
  code ? (problems[code] ?? t('The other site didn’t answer as expected. Please try again.')) : ''
