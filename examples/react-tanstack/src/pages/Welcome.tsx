import { useAuth } from 'react-oidc-context'

export function Welcome() {
  const auth = useAuth()
  return (
    <section>
      <h1>Sign in with IAM</h1>
      <p>
        This single-page app signs in with the authorization code flow and PKCE, and calls a protected API with the
        access token.
      </p>
      <button onClick={() => auth.signinRedirect()}>Sign in</button>
      {auth.error && <p className="error">{auth.error.message}</p>}
    </section>
  )
}
