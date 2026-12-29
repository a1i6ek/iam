package model

import (
	"slices"
)

type Profile string

const (
	// ProfileWeb is a confidential server-side application (a BFF):
	// private_key_jwt, or a secret while it migrates.
	ProfileWeb Profile = "web"
	ProfileSPA Profile = "spa"
	// ProfileNative is a mobile app: public, redirecting to a claimed https
	// address or a private-use scheme (RFC 8252).
	ProfileNative Profile = "native"
	// ProfileDesktop is a desktop or command-line app, or a TV: public,
	// redirecting to a loopback address on any port, or using the device
	// grant.
	ProfileDesktop Profile = "desktop"
	// ProfileMachine is a service with no user: client_credentials, signing with
	// its own key (private_key_jwt) or with a client secret.
	ProfileMachine Profile = "machine"
)

var Profiles = []Profile{ProfileWeb, ProfileSPA, ProfileNative, ProfileDesktop, ProfileMachine}

func (p Profile) SignsInNatively() bool {
	return p == ProfileNative || p == ProfileDesktop
}

func (p Profile) Public() bool {
	return p == ProfileSPA || p == ProfileNative || p == ProfileDesktop
}

func (p Profile) Valid() bool {
	return slices.Contains(Profiles, p)
}

type AuthMethod string

const (
	AuthClientSecretBasic AuthMethod = "client_secret_basic"
	AuthClientSecretPost  AuthMethod = "client_secret_post"
	// AuthPrivateKeyJWT is a signed assertion (RFC 7523 §2.2, OpenID
	// Connect Core §9): the client holds a private key, never a secret the
	// server also knows.
	AuthPrivateKeyJWT AuthMethod = "private_key_jwt"
	AuthNone          AuthMethod = "none"
)

var AuthMethods = []AuthMethod{AuthClientSecretBasic, AuthClientSecretPost, AuthPrivateKeyJWT, AuthNone}

// MachineAuthMethods are how a machine client, or a web app, may authenticate: a
// secret, or a signed assertion.
var MachineAuthMethods = []AuthMethod{AuthClientSecretBasic, AuthClientSecretPost, AuthPrivateKeyJWT}

// AuthMethods is how an application of the profile may authenticate at the token
// endpoint: a public client never, a web app with a secret or a signed
// assertion, a machine likewise. Anything else is refused, not changed.
func (p Profile) AuthMethods() []AuthMethod {
	switch {
	case p.Public():
		return []AuthMethod{AuthNone}
	case p == ProfileWeb, p == ProfileMachine:
		return MachineAuthMethods
	}
	return nil
}
