# 0037 Staying signed in is how the server works, not a choice

- **Status:** Accepted (2026-12-20). Supersedes the two switches of
  [0036](0036-keeping-people-signed-in.md); the rest of it stands.

## Context

ADR 0036 kept people signed in until they sign out behind two switches: a
flow's `renew_sessions` and an application's `keep_signed_in`. With either
off, people were signed out a fixed time after signing in, however much they
used the app. Nobody running this server wants that: the panel offered a
choice whose only other answer made people sign in more often, and an
application's tokens had two lifetimes, a fixed one and an unused one, that
had to be explained together.

## Decision

Staying signed in is the only behaviour:

- **Every session renews in use.** A flow's `session_lifetime_hours` is how
  long a session lasts unused, a year at most, six months by default.
  `login_flows.renew_sessions` is gone.
- **Every application with the `refresh_token` grant keeps people signed
  in.** It gets a refresh token at every sign-in, `offline_access` asked or
  not, and each token lasts `refresh_token_idle_lifetime` (a year at most,
  six months by default) from its issue, so a family in use has no end
  until it is revoked (`oauth.lastsUntil`). `applications.keep_signed_in`
  and the families' fixed end, `refresh_token_lifetime`, are gone.
  An application that should sign people in each time leaves out the grant.
- **Signing out signs the apps out.** A logout used to leave the refresh
  tokens issued in the session, which were all `offline_access` then. Now
  every application has one, so a logout ends the families begun in that
  session, and their access tokens, in the same transaction; only a family
  granted `offline_access` outlives it, as OpenID Connect Core §11 intends.
- Rotation, reuse detection, ending a session, signing out of every other
  device, blocking and every other revocation hold as before.

Changelog 8 drops the three columns and moves what still has the old
two-week defaults, a flow's sessions and an application's refresh tokens,
to six months; a lifetime an administrator chose is kept. A session made
before sessions renewed (`renew_for` 0) keeps the fixed end it was given.

## Alternatives rejected

- **Keeping the switches, on by default.** A switch nobody should turn off
  is a way to break sign-in by accident, and kept the two lifetimes an
  application's page had to explain.
- **Keeping the families' fixed end as a hidden ceiling.** It would sign
  people out in the middle of using the app, which is what this removes;
  revocation, not age, is what ends a stolen family.

## Consequences

- The panel asks one question in each place: how long unused before
  signing in again.
- The admin API no longer takes or sends `renew_sessions`,
  `keep_signed_in` or `refresh_token_lifetime`; a request that still sends
  them is not refused, they are ignored.
- A web application with the grant now gets a refresh token without asking
  for `offline_access`. A confidential client keeps it on its server; a
  single-page app's is rotated at every use, as before.
