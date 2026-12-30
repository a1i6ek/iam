import { RouterProvider } from '@tanstack/react-router'
import { useEffect } from 'react'
import { useAuth, type AuthContextProps } from 'react-oidc-context'
import { router } from './router'

export function App() {
  const auth = useAuth()
  // The router decides with the sign-in settled: until then, nothing to show.
  if (auth.isLoading) return <p className="loading">Loading…</p>
  return <Pages auth={auth} />
}

function Pages({ auth }: { auth: AuthContextProps }) {
  // The routes check the sign-in only as they load: when it ends on the page
  // somebody is on (a new password, a session IAM ended), check again.
  useEffect(() => {
    void router.invalidate()
  }, [auth.isAuthenticated])
  return <RouterProvider router={router} context={{ auth }} />
}
