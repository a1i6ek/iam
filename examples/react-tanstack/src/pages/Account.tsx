import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import type { FormEvent } from 'react'
import { useAuth } from 'react-oidc-context'
import { api, type AccountSession, type AccountUser, type ConnectedApplication, type Connection } from '../api'

/**
 * The person's IAM account, through the protected API, which passes these on
 * to IAM's My API (my.read to look, my.write to change). The app never calls
 * IAM's My API itself.
 */
export function Account() {
  const auth = useAuth()
  const token = auth.user?.access_token
  const queryClient = useQueryClient()
  const get =
    <T,>(path: string) =>
    () =>
      api<T>(token, path)
  const account = useQuery({ queryKey: ['account'], queryFn: get<{ user: AccountUser }>('/api/account') })
  const sessions = useQuery({
    queryKey: ['account', 'sessions'],
    queryFn: get<{ sessions: AccountSession[] }>('/api/account/sessions'),
  })
  const connections = useQuery({
    queryKey: ['account', 'connections'],
    queryFn: get<{ connections: Connection[] }>('/api/account/connections'),
  })
  const applications = useQuery({
    queryKey: ['account', 'applications'],
    queryFn: get<{ applications: ConnectedApplication[] }>('/api/account/applications'),
  })

  // One mutation for every change: a method, a path and a body, then the
  // account is loaded again. IAM's sentence shows when it refuses.
  const change = useMutation({
    mutationFn: ({ method, path, body }: { method: string; path: string; body?: unknown; done: string }) =>
      api(token, path, { method, body }),
    onSuccess: (_, { path }) => {
      // A new password ends every refresh token of the account, this app's
      // too: drop the tokens and sign in again.
      if (path === '/api/account/password') return auth.removeUser()
      return queryClient.invalidateQueries({ queryKey: ['account'] })
    },
  })
  const submit =
    (build: (form: FormData) => Parameters<typeof change.mutate>[0]) => (event: FormEvent<HTMLFormElement>) => {
      event.preventDefault()
      change.mutate(build(new FormData(event.currentTarget)))
    }

  if (account.isPending) return <p>Loading…</p>
  if (account.error) return <p className="error">{account.error.message}</p>
  const user = account.data.user
  return (
    <>
      {change.error && <p className="error">{change.error.message}</p>}
      {change.isSuccess && <p className="done">{change.variables.done}</p>}
      <section>
        <h1>Your account</h1>
        <p>
          {[user.email, user.phone].filter(Boolean).join(' · ')} · @{user.username}
        </p>
        <form
          key={`${user.first_name} ${user.last_name}`}
          onSubmit={submit((form) => ({
            method: 'PATCH',
            path: '/api/account',
            body: { first_name: form.get('first_name'), last_name: form.get('last_name') },
            done: 'Saved.',
          }))}
        >
          <label>
            First name <input name="first_name" defaultValue={user.first_name} maxLength={100} />
          </label>
          <label>
            Last name <input name="last_name" defaultValue={user.last_name} maxLength={100} />
          </label>
          <button disabled={change.isPending}>Save</button>
        </form>
      </section>

      {/* A password goes only with an address: an account that signs in by codes or providers alone has none. */}
      {user.has_password && (
        <section>
          <h2>Password</h2>
          <form
            onSubmit={submit((form) => ({
              method: 'POST',
              path: '/api/account/password',
              body: { current_password: form.get('current_password'), new_password: form.get('new_password') },
              done: 'Password changed.',
            }))}
          >
            <label>
              Current password{' '}
              <input name="current_password" type="password" autoComplete="current-password" required />
            </label>
            <label>
              New password <input name="new_password" type="password" autoComplete="new-password" required />
            </label>
            <button disabled={change.isPending}>Change password</button>
          </form>
        </section>
      )}

      <section>
        <h2>Signed in with</h2>
        <ul>
          {connections.data?.connections.map((connection) => (
            <li key={connection.provider}>
              {connection.provider} {connection.email && `· ${connection.email}`}
            </li>
          ))}
          {connections.data?.connections.length === 0 && <li>No social accounts.</li>}
        </ul>
      </section>

      <section>
        <h2>Where you are signed in</h2>
        <ul>
          {sessions.data?.sessions.map((session) => (
            <li key={session.id}>
              {session.user_agent || 'Unknown browser'} · {session.ip} · last used{' '}
              {new Date(session.last_used_at).toLocaleString()}{' '}
              {session.current ? (
                <strong>this one</strong>
              ) : (
                <button
                  onClick={() =>
                    change.mutate({
                      method: 'DELETE',
                      path: `/api/account/sessions/${encodeURIComponent(session.id)}`,
                      done: 'Signed out there.',
                    })
                  }
                >
                  Sign out
                </button>
              )}
            </li>
          ))}
        </ul>
      </section>

      <section>
        <h2>Apps with access</h2>
        <ul>
          {applications.data?.applications.map((app) => (
            <li key={app.client_id}>
              {app.name} · <code>{app.scopes.join(' ')}</code>{' '}
              <button
                onClick={() =>
                  change.mutate({
                    method: 'DELETE',
                    path: `/api/account/applications/${encodeURIComponent(app.client_id)}`,
                    done: 'Access removed.',
                  })
                }
              >
                Remove
              </button>
            </li>
          ))}
          {applications.data?.applications.length === 0 && <li>None.</li>}
        </ul>
      </section>

      <section>
        <h2>Delete account</h2>
        {user.delete_after ? (
          <>
            <p>
              Your account will be deleted on {new Date(user.delete_after).toLocaleDateString()}. Until then it works as
              before.
            </p>
            <button
              onClick={() =>
                change.mutate({ method: 'DELETE', path: '/api/account/deletion', done: 'Your account stays.' })
              }
            >
              Keep my account
            </button>
          </>
        ) : (
          <form
            onSubmit={submit((form) => ({
              method: 'DELETE',
              path: '/api/account',
              body: user.has_password ? { current_password: form.get('current_password') } : {},
              done: 'Your account will be deleted in a week.',
            }))}
          >
            <p>Your account is deleted a week after you ask, and you can change your mind until then.</p>
            {user.has_password && (
              <label>
                Your password <input name="current_password" type="password" autoComplete="current-password" required />
              </label>
            )}
            <button className="danger" disabled={change.isPending}>
              Delete my account
            </button>
          </form>
        )}
      </section>
    </>
  )
}
