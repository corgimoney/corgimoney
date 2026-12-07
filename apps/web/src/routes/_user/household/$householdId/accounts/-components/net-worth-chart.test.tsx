// @vitest-environment jsdom
import '@/test/browser-setup'
import {
  cleanup,
  fireEvent,
  render,
  screen,
  act,
  waitFor,
} from '@testing-library/react'
import { afterEach, expect, it, vi } from 'vitest'
import {
  createRootRoute,
  createRoute,
  createRouter,
  createMemoryHistory,
  Outlet,
  RouterProvider,
} from '@tanstack/react-router'
import { durationToDate } from './net-worth-chart-query'
import type { ChartScope } from './use-chart-series'
import { NetWorthChart } from './net-worth-chart'

const state = vi.hoisted(() => ({
  privacy: false,
  investment: false,
  plotData: [] as Record<string, number>[],
  formatTick: (_value: number): string => '',

  pending: null as Promise<void> | null,
  empty: false,
  rangePending: null as Promise<void> | null,
  blockedRange: null as string | null,
  requestedCount: 0,
  where: null as null | { createTimeGTE: string },
  includeHoldings: true,
}))
vi.mock('@/hooks/use-mobile', () => ({ useIsMobile: () => false }))
vi.mock('@/environment', () => ({ environment: {} }))
vi.mock('@/hooks/use-household', () => ({
  useHousehold: () => ({ household: { id: '1', locale: 'en-CA' } }),
}))
vi.mock('@/hooks/use-display-currency', () => ({
  useDisplayCurrency: () => ({ displayCurrencyCode: 'CAD' }),
}))
vi.mock('@/hooks/use-household-view-scope', () => ({
  useHouseholdViewScope: () => ({ viewUserIds: null }),
}))
vi.mock('@/hooks/use-privacy-mode', () => ({
  usePrivacyMode: () => ({ isPrivacyModeEnabled: state.privacy }),
}))
vi.mock('@/hooks/use-currency', () => ({
  useCurrency: () => ({
    formatCurrencyWithPrivacyMode: () => (state.privacy ? '•••' : '$10'),
  }),
}))
vi.mock('react-relay', () => ({
  graphql: () => ({}),
  useSubscribeToInvalidationState: () => {},
  useLazyLoadQuery: (
    _query: unknown,
    variables: {
      count: number
      where: null | { createTimeGTE: string }
      includeHoldings: boolean
    },
  ) => {
    if (state.pending) throw state.pending
    if (
      state.rangePending &&
      variables.where?.createTimeGTE === state.blockedRange
    )
      throw state.rangePending
    state.requestedCount = variables.count
    state.where = variables.where
    state.includeHoldings = variables.includeHoldings
    return {
      household: {
        snapshots: {
          pageInfo: { hasPreviousPage: variables.count === 500 },
          edges: (state.empty ? [] : [10, 20]).map((value, index) => ({
            node: {
              id: String(index),
              createTime: new Date(
                Date.now() - (1 - index) * 86400000,
              ).toISOString(),
              review: {
                version: 2,
                complete: true,
                rates: [],
                accounts: [
                  {
                    accountId: '1',
                    icon: null,
                    name: 'Property',
                    type: state.investment ? 'investment' : 'property',
                    category: null,
                    ownerId: '1',
                    ownerName: 'Owner',
                    currency: 'CAD',
                    cash: state.investment ? '0' : String(value),
                    value: String(value),
                    holdings: state.investment
                      ? [
                          {
                            investmentId: '2',
                            currency: 'CAD',
                            quantity: '2',
                            value: String(value),
                            average: '5',
                            needsReview: false,
                          },
                        ]
                      : [],
                  },
                ],
              },
            },
          })),
        },
      },
    }
  },
}))
vi.mock('@/components/horizontal-chip-rail', () => ({
  HorizontalChipRail: ({ children }: { children: React.ReactNode }) => (
    <section>{children}</section>
  ),
}))
vi.mock('recharts', () => ({
  ResponsiveContainer: ({ children }: { children: React.ReactNode }) => (
    <section>{children}</section>
  ),
  AreaChart: ({
    children,
    data,
  }: {
    children: React.ReactNode
    data: Record<string, number>[]
  }) => {
    state.plotData = data
    return <svg>{children}</svg>
  },
  Area: ({ dataKey }: { dataKey: string }) => <g data-series={dataKey} />,
  CartesianGrid: () => null,
  Tooltip: () => null,
  XAxis: () => null,
  YAxis: ({ tickFormatter }: { tickFormatter: (value: number) => string }) => {
    state.formatTick = tickFormatter
    return null
  },
}))

afterEach(() => {
  cleanup()
  state.privacy = false
  state.investment = false
  state.pending = null
  state.empty = false
  state.rangePending = null
  state.blockedRange = null
})
function mountChart(scope: ChartScope = {}) {
  const root = createRootRoute({ component: Outlet })
  const chart = createRoute({
    getParentRoute: () => root,
    path: '/',
    component: () => <NetWorthChart {...scope} />,
  })
  const detail = createRoute({
    getParentRoute: () => root,
    path: '/detail',
    component: () => <p>Detail</p>,
  })
  const history = createMemoryHistory({ initialEntries: ['/'] })
  const router = createRouter({
    routeTree: root.addChildren([chart, detail]),
    history,
  })
  render(<RouterProvider router={router} />)
  return { router, history }
}

it('offers property history and restores series, duration, and loaded pages after Back', async () => {
  const { router, history } = mountChart()
  fireEvent.click(await screen.findByRole('button', { name: 'Property' }))
  expect(state.where).toEqual({ createTimeGTE: durationToDate('1M') })
  expect(state.includeHoldings).toBe(false)
  fireEvent.click(screen.getByRole('button', { name: 'Net Worth' }))
  fireEvent.click(screen.getByRole('button', { name: 'All' }))
  fireEvent.click(screen.getByRole('button', { name: 'Load older reviews' }))
  await waitFor(() => expect(state.requestedCount).toBe(1000))
  await act(async () => {
    await router.navigate({ href: '/detail' })
  })
  await screen.findByText('Detail')
  await act(async () => {
    history.back()
  })
  await screen.findByRole('button', { name: 'Property' })
  expect(state.requestedCount).toBe(1000)
  expect(state.where).toBeNull()
  expect(
    screen.queryByRole('button', { name: 'Load older reviews' }),
  ).toBeNull()
  expect(
    screen
      .getByRole('button', { name: 'Property' })
      .getAttribute('data-variant'),
  ).toBe('primary')
  expect(
    screen
      .getByRole('button', { name: 'Net Worth' })
      .getAttribute('data-variant'),
  ).toBe('secondary')
  expect(
    screen.getByRole('button', { name: 'All' }).getAttribute('data-variant'),
  ).toBe('primary')
})

it('does not reveal the change direction when financial values are hidden', async () => {
  state.privacy = true
  mountChart()
  await screen.findByRole('button', { name: 'Property' })
  expect(screen.getByText('••• (•••)')).toBeTruthy()
  expect(screen.queryByText('+••• (•••)')).toBeNull()
})

it('keeps the chart loading local and preserves all layout slots for empty history', async () => {
  let resolve!: () => void
  state.pending = new Promise<void>((done) => {
    resolve = done
  })
  state.empty = true
  mountChart()
  const heading = await screen.findByRole('heading', {
    name: 'Account history',
  })
  const loading = heading.closest('[data-chart-layout]')!
  expect(loading.getAttribute('aria-busy')).toBe('true')
  expect(
    screen
      .getByRole('button', { name: 'Property' })
      .getAttribute('aria-disabled') === 'true',
  ).toBe(true)
  const slots = ['plot', 'controls', 'stats', 'older']
  for (const slot of slots)
    expect(loading.querySelector(`[data-chart-${slot}]`)).not.toBeNull()
  await act(async () => {
    state.pending = null
    resolve()
  })
  await screen.findByText(/No snapshots in this period/)
  const loaded = screen
    .getByRole('heading', { name: 'Account history' })
    .closest('[data-chart-layout]')!
  expect(loaded.getAttribute('aria-busy')).toBe('false')
  for (const slot of slots)
    expect(loaded.querySelector(`[data-chart-${slot}]`)).not.toBeNull()
  expect(
    screen
      .getByRole('button', { name: 'Property' })
      .getAttribute('aria-disabled') === 'true',
  ).toBe(false)
})

it('keeps the visible chart and statistics while a requested range suspends', async () => {
  mountChart()
  await screen.findByRole('button', { name: 'Property' })
  const chart = document.querySelector('svg')!
  const stats = document.querySelector('[data-chart-stats]')!.textContent
  let resolve!: () => void
  state.blockedRange = durationToDate('3M')
  state.rangePending = new Promise<void>((done) => {
    resolve = done
  })
  fireEvent.click(screen.getByRole('button', { name: '3 months' }))
  await waitFor(() =>
    expect(
      document.querySelector('[data-chart-layout]')!.getAttribute('aria-busy'),
    ).toBe('true'),
  )
  expect(document.querySelector('svg')).toBe(chart)
  expect(document.querySelector('[data-chart-stats]')!.textContent).toBe(stats)
  expect(document.querySelector('.astryx-skeleton')).toBeNull()
  expect(state.where).toEqual({ createTimeGTE: durationToDate('1M') })
  await act(async () => {
    state.rangePending = null
    resolve()
  })
  await waitFor(() =>
    expect(
      document.querySelector('[data-chart-layout]')!.getAttribute('aria-busy'),
    ).toBe('false'),
  )
  expect(state.where).toEqual({ createTimeGTE: durationToDate('3M') })
})

it('shows cash-only account history without redundant selectors in loading and loaded states', async () => {
  let resolve!: () => void
  state.pending = new Promise<void>((done) => {
    resolve = done
  })
  mountChart({ accountId: '1', accountType: 'liquidity' })
  await screen.findByRole('heading', { name: 'Account history' })
  for (const name of ['Account value', 'Cash', 'Investment'])
    expect(screen.queryByRole('button', { name })).toBeNull()
  await act(async () => {
    state.pending = null
    resolve()
  })
  await waitFor(() => expect(document.querySelector('svg')).not.toBeNull())
  for (const name of ['Account value', 'Cash', 'Investment'])
    expect(screen.queryByRole('button', { name })).toBeNull()
  expect(state.includeHoldings).toBe(false)
  expect(document.querySelector('[data-series="netWorth"]')).not.toBeNull()
})

it.each([{ accountId: '1', accountType: 'investment' }, { investmentId: '2' }])(
  'plots return amount and percentage using separate units for %j',
  async (scope) => {
    state.investment = true
    mountChart(scope)
    fireEvent.click(
      await screen.findByRole('button', {
        name: 'Unrealized return',
      }),
    )
    expect(state.includeHoldings).toBe(true)
    expect(state.plotData.map((point) => point.gain)).toEqual([0, 10])
    fireEvent.click(screen.getByRole('button', { name: 'Unrealized return %' }))
    expect(state.plotData.map((point) => point.gainPercent)).toEqual([0, 100])
    expect(
      [...document.querySelectorAll('[data-series]')].map((e) =>
        e.getAttribute('data-series'),
      ),
    ).toEqual(['gainPercent'])
    expect(state.formatTick(25)).toBe('25.0%')
    expect(screen.getByText('+100.00 percentage points')).toBeTruthy()
    fireEvent.click(screen.getByRole('button', { name: 'Unrealized return' }))
    expect(
      [...document.querySelectorAll('[data-series]')].map((e) =>
        e.getAttribute('data-series'),
      ),
    ).toEqual(['gain'])
  },
)

it('masks percentage history axes and changes in privacy mode', async () => {
  state.investment = true
  state.privacy = true
  mountChart({ investmentId: '2' })
  fireEvent.click(
    await screen.findByRole('button', {
      name: 'Unrealized return %',
    }),
  )
  expect(state.formatTick(25)).toBe('•••••')
  expect(document.querySelector('[data-chart-stats]')?.textContent).toBe('•••')
})
