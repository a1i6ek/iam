# 0038 VK sign-in uses VK ID's OAuth 2.1

- **Status:** Accepted (2026-12-21).

## Context

VK sign-in used the VK API's own OAuth: `oauth.vk.com/authorize`, a code
traded at `oauth.vk.com/access_token` with the client secret, the address in
that answer and the profile from `api.vk.com/method/users.get` (API 5.131).
VK has moved sign-in to VK ID, an OAuth 2.1 server at `id.vk.ru` (`id.vk.com`
too). Its documentation site refuses automated reading; what follows is what
VK's own web SDK does (`VKCOM/vkid-web-sdk`, `src/auth/auth.ts`).

## Decision

The `vk` kind speaks VK ID's protocol, with no new kind and no migration:

- **Authorize** at `id.vk.ru/authorize` with PKCE (S256, which VK ID
  requires) and the scopes `vkid.personal_info email phone`.
- **The redirect** carries `device_id` beside the code and state; the code is
  traded at `id.vk.ru/oauth2/auth` with it, the state and the PKCE verifier
  (`SocialSpec.CallbackParams`, `ExchangeState`). A redirect without it is
  refused.
- **No client secret is sent** (`PublicExchange`), as VK's SDK sends none:
  the PKCE verifier, which never leaves the server, binds the code to the
  sign-in that asked for it. The panel asks for no secret for VK ID; one
  stored for the old flow is kept, unused.
- **The profile** is posted for at `id.vk.ru/oauth2/user_info`, the access
  token in the form and the client id in the query (`UserInfoPost`), and
  read from `user`: `user_id`, names, `avatar`, `email`, `phone`.
- **Nothing it sends is taken as proved.** VK ID says of neither the address
  nor the number that it was confirmed, so neither goes on a new account or
  links one, as before. Its stand-in picture (`/images/camera_`) is no
  picture.

## Consequences

- `user_id` is the VK account's id that `users.get` gave, so accounts linked
  before keep signing in.
- Each VK application has to be one VK ID knows (its business account), with
  this server's callback as a trusted redirect address; VK ID's phone and
  email scopes may need the application's extended access.
- VK ID's refresh tokens, `id_token` and logout are not used: the server
  reads who the person is once and signs them in on its own session.
