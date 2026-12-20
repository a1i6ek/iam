import { Link, Outlet } from '@tanstack/react-router'
import { useAuth } from 'react-oidc-context'

export function Layout() {
  const auth = useAuth()
  return (
    <>
      <header>
        <strong>React + TanStack example</strong>
        {auth.isAuthenticated && (
          <>
            <nav>
              <Link to="/">Profile</Link>
              <Link to="/notes">Notes</Link>
              <Link to="/account">Account</Link>
            </nav>
            <button onClick={() => auth.signoutRedirect({ id_token_hint: auth.user?.id_token })}>Sign out</button>
          </>
        )}
      </header>
      <main>
        <Outlet />
      </main>
    </>
  )
}
