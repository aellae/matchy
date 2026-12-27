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

type Options = { method?: 'GET' | 'POST' | 'PUT' | 'PATCH' | 'DELETE'; body?: unknown; signal?: AbortSignal }

const isRecord = (value: unknown): value is Record<string, unknown> => typeof value === 'object' && value !== null

/**
 * Calls the server. Every failure becomes an ApiError, also when the network is
 * down or something other than our server answers. A cancelled request keeps its
 * AbortError, because nobody is waiting for it any more.
 */
export async function api<T>(path: string, { method = 'GET', body, signal }: Options = {}): Promise<T> {
  let status: number
  let text: string
  try {
    const response = await fetch(`/api${path}`, {
      method,
      signal,
      headers: body === undefined ? undefined : { 'Content-Type': 'application/json' },
      body: body === undefined ? undefined : JSON.stringify(body),
    })
    status = response.status
    text = await response.text()
  } catch (error) {
    if (signal?.aborted) throw error
    throw new ApiError(0, 'offline', "We can't reach Matchy. Check your connection and try again.")
  }

  const ok = status >= 200 && status < 300
  if (ok && text === '') return undefined as T
  let data: unknown
  try {
    data = JSON.parse(text)
  } catch {
    throw new ApiError(status, 'unreadable', 'Something went wrong. Please try again.')
  }
  if (ok) return data as T

  const error = isRecord(data) && isRecord(data.error) ? data.error : {}
  throw new ApiError(
    status,
    typeof error.code === 'string' ? error.code : 'unknown',
    typeof error.message === 'string' ? error.message : 'Something went wrong. Please try again.',
    isRecord(error.fields) ? (error.fields as Record<string, string>) : {},
  )
}
