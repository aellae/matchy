import { api } from './client'

export type User = { username: string; firstName: string }
export type Session = { user: User | null; csrfToken: string }
export type Registration = {
  username: string
  email: string
  firstName: string
  lastName: string
  birthDate: string
  password: string
}

export const getSession = () => api<Session>('/session')
export const signIn = (username: string, password: string) =>
  api<Session>('/session', { method: 'POST', body: { username, password } })
export const signOut = () => api<void>('/session', { method: 'DELETE' })

export const register = (body: Registration) => api<void>('/accounts', { method: 'POST', body })
export const confirmEmail = (token: string) => api<void>('/accounts/confirm', { method: 'POST', body: { token } })
export const resendConfirmation = (email: string) =>
  api<void>('/accounts/confirmation', { method: 'POST', body: { email } })

export const forgotPassword = (email: string) => api<void>('/password/forgotten', { method: 'POST', body: { email } })
export const resetPassword = (token: string, password: string) =>
  api<void>('/password', { method: 'POST', body: { token, password } })
export const confirmNewEmail = (token: string) => api<void>('/email/confirm', { method: 'POST', body: { token } })
