import { RouterProvider } from '@tanstack/react-router'
import { useAuth } from 'react-oidc-context'
import { router } from './router'

export function App() {
  const auth = useAuth()
  // The router decides with the sign-in settled: until then, nothing to show.
  if (auth.isLoading) return <p className="loading">Loading…</p>
  return <RouterProvider router={router} context={{ auth }} />
}
