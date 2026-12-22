import { WebStorageStateStore } from 'oidc-client-ts'
import type { AuthProviderProps } from 'react-oidc-context'
import { config } from './config'

/**
 * oidc-client-ts, through react-oidc-context: the authorization code flow
 * with PKCE (always, for a public client), the endpoints from IAM's discovery
 * document, and the ID token checked before anything is kept.
 */
export const oidcConfig: AuthProviderProps = {
  authority: config.issuer,
  client_id: config.clientId,
  redirect_uri: `${window.location.origin}/callback`,
  post_logout_redirect_uri: `${window.location.origin}/`,
  // Who the person is, their roles, and the API's permissions. The API
  // enforces roles: a token carries only the permissions the person's roles
  // grant, so asking is not getting.
  scope: 'openid profile email phone roles notes.read notes.write notes.manage my.read my.write',
  // The token is for the API: its identifier as resource (RFC 8707).
  extraQueryParams: { resource: config.apiAudience },
  // IAM gives every application with the refresh_token grant a refresh token
  // at sign-in; oidc-client-ts uses it before the access token runs out.
  automaticSilentRenew: true,
  // Fills user.profile with what IAM's userinfo answers.
  loadUserInfo: true,
  // Tokens are kept for this tab only. An SPA's tokens can be read by any
  // script on its page: keep the page free of others' scripts (a strict CSP).
  userStore: new WebStorageStateStore({ store: window.sessionStorage }),
  // Drop ?code=…&state=… from the address once the sign-in is done.
  onSigninCallback: () => window.history.replaceState({}, document.title, '/'),
}
