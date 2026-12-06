// @vitest-environment jsdom
import '@/test/browser-setup'
import {
  cleanup,
  fireEvent,
  render,
  screen,
  waitFor,
} from '@testing-library/react'
import { afterEach, expect, it } from 'vitest'
import {
  createRootRoute,
  createRoute,
  createRouter,
  createMemoryHistory,
  Outlet,
  RouterProvider,
  useRouterState,
} from '@tanstack/react-router'
import { CreditCard, Settings, ArrowLeft } from 'lucide-react'
import { NavProjects } from './nav-projects'
import { AstryxRouterProvider } from './astryx-router-provider'

afterEach(cleanup)

it('keeps Accounts links distinct when switching between settings and the app', async () => {
  function Navigation() {
    const isSettings = useRouterState({
      select: (state) => state.location.pathname.includes('/settings'),
    })
    return (
      <AstryxRouterProvider>
        <NavProjects
          title={isSettings ? 'Settings' : 'Household'}
          projects={
            isSettings
              ? [
                  {
                    name: 'Accounts',
                    icon: CreditCard,
                    link: {
                      to: '/household/$householdId/settings/accounts',
                      params: { householdId: 'test' },
                    },
                  },
                  {
                    name: 'Back to app',
                    icon: ArrowLeft,
                    link: {
                      to: '/household/$householdId/home',
                      params: { householdId: 'test' },
                    },
                  },
                ]
              : [
                  {
                    name: 'Accounts',
                    icon: CreditCard,
                    link: {
                      to: '/household/$householdId/accounts',
                      params: { householdId: 'test' },
                    },
                  },
                  {
                    name: 'Settings',
                    icon: Settings,
                    link: {
                      to: '/household/$householdId/settings/accounts',
                      params: { householdId: 'test' },
                    },
                  },
                ]
          }
        />
        <Outlet />
      </AstryxRouterProvider>
    )
  }
  const root = createRootRoute({ component: Navigation })
  const children = ['home', 'accounts', 'settings/accounts'].map((path) =>
    createRoute({
      getParentRoute: () => root,
      path: `/household/$householdId/${path}`,
      component: () => <p>Content</p>,
    }),
  )
  const router = createRouter({
    routeTree: root.addChildren(children),
    history: createMemoryHistory({
      initialEntries: ['/household/test/settings/accounts'],
    }),
  })
  render(<RouterProvider router={router} />)
  const accounts = await screen.findByRole('link', { name: 'Accounts' })
  expect(accounts.getAttribute('href')).toBe(
    '/household/test/settings/accounts',
  )
  expect(accounts.getAttribute('aria-current')).toBe('page')
  fireEvent.click(screen.getByRole('link', { name: 'Back to app' }), {
    button: 0,
  })
  await waitFor(() =>
    expect(
      screen.getByRole('link', { name: 'Accounts' }).getAttribute('href'),
    ).toBe('/household/test/accounts'),
  )
  fireEvent.click(screen.getByRole('link', { name: 'Accounts' }), { button: 0 })
  await waitFor(() =>
    expect(router.state.location.pathname).toBe('/household/test/accounts'),
  )
  fireEvent.click(screen.getByRole('link', { name: 'Settings' }), { button: 0 })
  await waitFor(() =>
    expect(
      screen.getByRole('link', { name: 'Accounts' }).getAttribute('href'),
    ).toBe('/household/test/settings/accounts'),
  )
})
