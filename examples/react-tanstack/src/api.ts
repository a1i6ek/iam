import { config } from './config'

/** A problem the API answered with. */
export class ApiError extends Error {
  readonly status: number
  constructor(status: number, detail: string) {
    super(detail)
    this.status = status
  }
}

/**
 * Calls the protected API with the person's access token. The API allows
 * this app's origin (CORS) and takes the token in the header, never a cookie.
 */
export async function api<T>(
  accessToken: string | undefined,
  path: string,
  init: { method?: string; body?: unknown } = {},
): Promise<T> {
  if (!accessToken) throw new ApiError(401, 'Sign in first')
  const response = await fetch(new URL(path, config.apiUrl), {
    method: init.method ?? 'GET',
    headers: {
      Authorization: `Bearer ${accessToken}`,
      Accept: 'application/json',
      ...(init.body === undefined ? {} : { 'Content-Type': 'application/json' }),
    },
    body: init.body === undefined ? undefined : JSON.stringify(init.body),
  })
  if (response.status === 204) return undefined as T
  const body = await response.json().catch(() => ({}))
  if (!response.ok)
    throw new ApiError(response.status, body.detail ?? body.error ?? `The API answered ${response.status}`)
  return body as T
}

export type Note = { text: string; created_at?: string; createdAt?: string }
export type AccountUser = { email: string; phone: string; first_name: string; last_name: string; username: string }
export type AccountSession = { id: string; current: boolean; ip: string; user_agent: string; last_used_at: string }
