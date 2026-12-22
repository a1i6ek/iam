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

export type Note = { id: string; owner: string; text: string; created_at?: string; createdAt?: string }

/** Who the API sees: the access token's subject, permissions (scopes) and roles. */
export type Me = {
  token: { sub: string; client_id: string; scopes: string[]; roles: string[] }
  userinfo?: Record<string, unknown>
}

/** The permissions the examples' API knows, in words. */
export const PERMISSIONS = [
  ['notes.read', 'See your notes'],
  ['notes.write', 'Add and delete your notes'],
  ['notes.manage', "See and delete everyone's notes"],
  ['my.read', 'See your account'],
  ['my.write', 'Change your account'],
] as const

export type AccountUser = {
  email: string
  phone: string
  first_name: string
  last_name: string
  username: string
  has_password: boolean
  /** Set once deletion was asked for: the account goes after it. */
  delete_after: string | null
}
export type AccountSession = { id: string; current: boolean; ip: string; user_agent: string; last_used_at: string }
export type Connection = { provider: string; kind: string; email: string }
export type ConnectedApplication = { client_id: string; name: string; scopes: string[] }
