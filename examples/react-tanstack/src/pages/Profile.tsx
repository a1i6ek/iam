import { useQuery } from '@tanstack/react-query'
import { useAuth } from 'react-oidc-context'
import { api, PERMISSIONS, type Me } from '../api'

export function Profile() {
  const auth = useAuth()
  const me = useQuery({
    queryKey: ['me'],
    queryFn: () => api<Me>(auth.user?.access_token, '/api/me'),
  })
  const caller = me.data?.token
  return (
    <>
      <section>
        <h2>Permissions</h2>
        <p>
          The token's scopes are what you may do; your roles in IAM grant them
          {caller?.roles.length ? ` (yours: ${caller.roles.join(', ')})` : ''}. The API checks them on every call.
        </p>
        <ul className="permissions">
          {PERMISSIONS.map(([scope, what]) => {
            const held = caller?.scopes.includes(scope) ?? false
            return (
              <li key={scope} className={held ? 'held' : undefined}>
                {held ? '✓' : '✗'} {what} <code>{scope}</code>
              </li>
            )
          })}
        </ul>
      </section>
      <section>
        <h2>From the ID token and IAM's userinfo</h2>
        <pre>{JSON.stringify(auth.user?.profile, null, 2)}</pre>
      </section>
      <section>
        <h2>What the API sees (GET /api/me)</h2>
        <pre>{me.isPending ? 'Loading…' : JSON.stringify(me.data ?? me.error?.message, null, 2)}</pre>
      </section>
    </>
  )
}
