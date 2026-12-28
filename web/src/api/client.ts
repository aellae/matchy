import { t } from '../i18n/t'

/** A failed request, with a message that can be shown as it is. */
export class ApiError extends Error {
  readonly status: number
  readonly code: string
  /** One message per invalid form field. */
  readonly fields: Record<string, string>

  constructor(status: number, code: string, message: string, fields: Record<string, string> = {}) {
    super(message)
    this.name = 'ApiError'
    this.status = status
    this.code = code
    this.fields = fields
  }
}

type Options = { method?: 'GET' | 'POST' | 'PUT' | 'PATCH' | 'DELETE'; body?: unknown; signal?: AbortSignal; keepalive?: boolean }

let csrfToken = ''
/** Remembers the token that proves a change comes from our own page. */
export const setCsrfToken = (token: string) => {
  csrfToken = token
}

/** Sent on window when the server no longer agrees about who is signed in. */
export const SESSION_CHANGED = 'matchy:session-changed'

const isRecord = (value: unknown): value is Record<string, unknown> => typeof value === 'object' && value !== null

/**
 * Calls the server. Every failure becomes an ApiError, also when the network is
 * down or something other than our server answers. A cancelled request keeps its
 * AbortError, because nobody is waiting for it any more.
 */
export async function api<T>(path: string, { method = 'GET', body, signal, keepalive }: Options = {}): Promise<T> {
  let status: number
  let text: string
  try {
    const response = await fetch(`/api${path}`, {
      method,
      signal,
      // Finishes even if the page closes.
      keepalive,
      headers: {
        // A file names its own type.
        ...(body !== undefined && !(body instanceof Blob) && { 'Content-Type': 'application/json' }),
        ...(method !== 'GET' && csrfToken && { 'X-CSRF-Token': csrfToken }),
      },
      body: body === undefined || body instanceof Blob ? body : JSON.stringify(body),
    })
    status = response.status
    text = await response.text()
  } catch (error) {
    if (signal?.aborted) throw error
    throw new ApiError(0, 'offline', t('We can’t reach Matchy. Check your connection and try again.'))
  }

  const ok = status >= 200 && status < 300
  if (ok && text === '') return undefined as T
  let data: unknown
  try {
    data = JSON.parse(text)
  } catch {
    throw new ApiError(status, 'unreadable', t('Something went wrong. Please try again.'))
  }
  if (ok) return data as T

  const error = isRecord(data) && isRecord(data.error) ? data.error : {}
  if (error.code === 'stale_session' || (error.code === 'unauthenticated' && path !== '/session')) {
    window.dispatchEvent(new Event(SESSION_CHANGED))
  }
  throw new ApiError(
    status,
    typeof error.code === 'string' ? error.code : 'unknown',
    typeof error.message === 'string' ? error.message : t('Something went wrong. Please try again.'),
    isRecord(error.fields) ? (error.fields as Record<string, string>) : {},
  )
}
