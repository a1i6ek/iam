import { createRootRouteWithContext, createRoute, createRouter, redirect } from '@tanstack/react-router'
import type { AuthContextProps } from 'react-oidc-context'
import { Account } from './pages/Account'
import { Layout } from './pages/Layout'
import { Notes } from './pages/Notes'
import { Profile } from './pages/Profile'
import { Welcome } from './pages/Welcome'

type RouterContext = { auth: AuthContextProps }

const rootRoute = createRootRouteWithContext<RouterContext>()({ component: Layout })

/** A page for signed-in people only: anyone else is sent to sign in first. */
const signedIn = createRoute({
  getParentRoute: () => rootRoute,
  id: 'signed-in',
  beforeLoad: ({ context }) => {
    if (!context.auth.isAuthenticated) throw redirect({ to: '/welcome' })
  },
})

const welcomeRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/welcome',
  beforeLoad: ({ context }) => {
    if (context.auth.isAuthenticated) throw redirect({ to: '/' })
  },
  component: Welcome,
})

// IAM sends the person back here; react-oidc-context finishes the sign-in.
const callbackRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/callback',
  component: () => <p>Signing in…</p>,
})

const profileRoute = createRoute({
  getParentRoute: () => signedIn,
  path: '/',
  component: Profile,
})

const notesRoute = createRoute({
  getParentRoute: () => signedIn,
  path: '/notes',
  component: Notes,
})

const accountRoute = createRoute({
  getParentRoute: () => signedIn,
  path: '/account',
  component: Account,
})

const routeTree = rootRoute.addChildren([
  welcomeRoute,
  callbackRoute,
  signedIn.addChildren([profileRoute, notesRoute, accountRoute]),
])

export const router = createRouter({
  routeTree,
  context: { auth: undefined! },
})

declare module '@tanstack/react-router' {
  interface Register {
    router: typeof router
  }
}
