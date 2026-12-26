// Package internal holds the whole server, in layers: each package imports
// only the layers below it (layers_test.go).
//
//   - model: one file per table, the types and their rules.
//   - store: every query; database, cache, mail, passkey, signing and
//     outbound adapt the outside world.
//   - authreq, signin, oauth, oidc, federation, admin: the use cases.
//   - http: the three sites, their route tables and handlers.
//   - crypto, brand, config: shared; app wires everything together.
package internal
