package authreq

// PathPushedAuthorization is where a client pushes its request (RFC 9126).
const PathPushedAuthorization = "/oauth2/par"

// PathRegistration is dynamic client registration (RFC 7591).
const PathRegistration = "/oauth2/register"

const (
	PathSocialStart    = "/oauth2/social/:slug/start"
	PathSocialCallback = "/oauth2/social/:slug/callback"
)

const (
	PathSSOStart    = "/oauth2/sso/:slug/start"
	PathSSOCallback = "/oauth2/sso/:slug/callback"
	PathSSOACS      = "/oauth2/sso/:slug/acs"
	PathSSOMetadata = "/oauth2/sso/:slug/metadata"
	PathSSOJWKS     = "/oauth2/sso/:slug/jwks"

	// The files a mobile app's platform reads to let it use the sign-in
	// origin's passkeys.
	PathAppleAssociation = "/.well-known/apple-app-site-association"
	PathAssetLinks       = "/.well-known/assetlinks.json"
)

// The device authorization grant (RFC 8628).
const (
	PathDeviceAuthorization = "/oauth2/device_authorization"
	PageDevice              = "/device"
)

const (
	PageAgreements = "/agreements"
	PageConsent    = "/consent"
)

const PageSecondFactor = "/second-factor"
