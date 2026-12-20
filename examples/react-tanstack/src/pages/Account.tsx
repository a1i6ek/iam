import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import type { FormEvent } from 'react'
import { useAuth } from 'react-oidc-context'
import { api, type AccountSession, type AccountUser } from '../api'

export function Account() {
  const token = useAuth().user?.access_token
  const queryClient = useQueryClient()
  const account = useQuery({
    queryKey: ['account'],
    queryFn: () => api<{ user: AccountUser }>(token, '/api/account'),
  })
  const sessions = useQuery({
    queryKey: ['account', 'sessions'],
    queryFn: () => api<{ sessions: AccountSession[] }>(token, '/api/account/sessions'),
  })
  const rename = useMutation({
    mutationFn: (name: { first_name: string; last_name: string }) =>
      api(token, '/api/account', { method: 'PATCH', body: name }),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['account'] }),
  })
  const endSession = useMutation({
    mutationFn: (id: string) => api(token, `/api/account/sessions/${encodeURIComponent(id)}`, { method: 'DELETE' }),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['account', 'sessions'] }),
  })

  if (account.isPending) return <p>Loading…</p>
  if (account.error) return <p className="error">{account.error.message}</p>
  const user = account.data.user
  const save = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault()
    const form = new FormData(event.currentTarget)
    rename.mutate({ first_name: String(form.get('first_name')), last_name: String(form.get('last_name')) })
  }
  return (
    <>
      <section>
        <h1>Your account</h1>
        <p>
          {user.email || user.phone} · @{user.username}
        </p>
        <form onSubmit={save} key={`${user.first_name} ${user.last_name}`}>
          <label>
            First name <input name="first_name" defaultValue={user.first_name} maxLength={100} />
          </label>
          <label>
            Last name <input name="last_name" defaultValue={user.last_name} maxLength={100} />
          </label>
          <button disabled={rename.isPending}>Save</button>
        </form>
        {rename.error && <p className="error">{rename.error.message}</p>}
      </section>
      <section>
        <h2>Where you are signed in</h2>
        <ul>
          {sessions.data?.sessions.map((session) => (
            <li key={session.id}>
              {session.user_agent || 'Unknown browser'} · {session.ip} · last used{' '}
              {new Date(session.last_used_at).toLocaleString()}{' '}
              <button onClick={() => endSession.mutate(session.id)}>Sign out</button>
            </li>
          ))}
        </ul>
      </section>
    </>
  )
}
