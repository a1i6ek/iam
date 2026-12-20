// Everything here ships to the browser: an SPA holds no secret. Its client in
// IAM is a "Single-page app" (public, PKCE only), and the values come from
// .env at build time (copy .env.example).
function required(name: keyof ImportMetaEnv): string {
  const value = import.meta.env[name]
  if (!value) throw new Error(`${name} is not set: copy .env.example to .env`)
  return value
}

export const config = {
  /** The sign-in pages' address: IAM's issuer, as its discovery document names it. */
  issuer: required('VITE_IAM_ISSUER'),
  /** This app's client ID in IAM. */
  clientId: required('VITE_IAM_CLIENT_ID'),
  /** The protected API the app calls (go-api or spring-boot-api). */
  apiUrl: required('VITE_API_URL'),
  /** That API's identifier in IAM: asked for as resource, it is the token's aud. */
  apiAudience: required('VITE_API_AUDIENCE'),
}
