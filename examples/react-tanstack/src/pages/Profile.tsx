import { useQuery } from '@tanstack/react-query'
import { useAuth } from 'react-oidc-context'
import { api } from '../api'

export function Profile() {
  const auth = useAuth()
  const me = useQuery({
    queryKey: ['me'],
    queryFn: () => api<unknown>(auth.user?.access_token, '/api/me'),
  })
  return (
    <>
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
