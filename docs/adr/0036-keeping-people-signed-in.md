# 0036 Keeping people signed in until they sign out

- **Status:** Accepted (2026-12-20). Its switches are superseded by
  [0037](0037-always-signed-in.md).

## Context

A browser's session ended at its flow's lifetime (two weeks by default,
ninety days at most) counted from the sign-in, however much it was used, and
the account app's tokens with it. A refresh family had an absolute end (`refresh_token_lifetime`, 30 days by
default, a year at most) and an idle one. An application got a refresh token
only by asking for `offline_access`, which a new application was not
allowed. A mobile app signed people out after its ten-minute access token,
or at the latest a year after they signed in, however often they used it.
People expect a phone's app to stay signed in, as Telegram's, VK's and
Yandex's do: until they sign out, or stop using it for months.

## Decision

Browser sessions:

- A flow may renew its sessions (`renew_sessions`, on for every flow there
  is and for new ones): its lifetime is then how long a session lasts
  unused, a year at most, six months for a new installation and a new
  flow. Off, it is the fixed lifetime from the sign-in it was, ninety days
  at most.
- A session renews when it is used: signing an application in
  (authorize), an application refreshing a family begun in it, and the
  account app calling the My API. It is written at most once an hour
  (`model.SessionRenewInterval`), by an UPDATE that holds to a live
  session, so a renewal never revives one that was ended. Its cookie is
  written again with the new end when the browser is there to take it.
- A session keeps what its flow said when it began (`renew_for`, zero for
  one that does not renew); the flow of the application it signs in to
  still holds it to that flow's lifetime, from its last use when that flow
  renews, else from its sign-in. A step-up is not a use.
- The account lists each device with when it was last active, and the
  person may sign out of all the others at once (`DELETE
/api/v1/my/sessions`, from their own browser only): each session, its
  access tokens and its refresh families end in one transaction, and the
  back-channel logouts are queued with it.
- The built-in account app keeps people signed in as long as the session
  its tokens name (`MyCaller` reads it on every call), and is not listed
  among the applications acting for the person.

Applications:

- An application may keep people signed in (`keep_signed_in`). It then
  gets a refresh token at every sign-in, `offline_access` asked or not, and
  its families have no absolute end: each token lasts the idle lifetime from
  its issue, so a family in use goes on until it is revoked.
- The idle lifetime is at most a year, six months by default (Telegram's).
  `refresh_token_lifetime` goes unused while it is on.
- Everything else holds: rotation and reuse detection, the reuse grace,
  signing out, ending a session or a grant, blocking, and the account's
  sessions page, each of which ends the family.
- A new mobile app (`native`) starts with it on; other profiles off, and
  existing applications keep what they had (changelog 7). Without the
  `refresh_token` grant it is off.
- The panel asks one question, "Keep people signed in until they sign
  out", with how long unused ends it, instead of two numbers of days.

## Alternatives rejected

- **No end at all, used or not.** A token on a lost or sold phone would
  live for ever; a year unused is the longest Telegram offers.
- **Long access tokens.** An API checks them on its own, so a revoked one
  would go on working; they stay short, and the app refreshes.
- **Renewing on every request.** A write per request for a few seconds of
  precision; an hour's is invisible against months.
- **A session cookie of its own for "remember me".** The cookie already
  carries only a 256-bit secret, HttpOnly, `__Host-`, SameSite=Lax; the
  session's end is the database's, read on every request.
- **Raising the absolute limit.** Still ends an active person's session on
  a date they cannot see coming.
