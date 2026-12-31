// @vitest-environment jsdom
import '@/test/browser-setup'
import type { ReactNode } from 'react'
import { cleanup, render, screen, within } from '@testing-library/react'
import currency from 'currency.js'
import { afterEach, expect, it, vi } from 'vitest'
import { InvestmentsPanel } from './investments-panel'

const state = vi.hoisted(() => ({ groupBy: 'symbol', privacy: false }))
vi.mock('react-relay', async (original) => ({
  ...(await original<typeof import('react-relay')>()),
  useFragment: (_: unknown, data: unknown) => data,
}))
vi.mock('@tanstack/react-router', () => ({
  useNavigate: () => vi.fn(),
  useParams: () => ({ householdId: 'household' }),
  useSearch: () => ({ investments_group_by: state.groupBy }),
}))
vi.mock('@/hooks/use-household', () => ({
  useHousehold: () => ({ household: { locale: 'en-CA' } }),
}))
vi.mock('@/hooks/use-privacy-mode', () => ({
  usePrivacyMode: () => ({ isPrivacyModeEnabled: state.privacy }),
}))
vi.mock('@/hooks/use-display-currency', () => ({
  useDisplayCurrency: () => ({
    displayCurrencyCode: 'CAD',
    convert: (value: string) => currency(value),
  }),
}))
vi.mock('@/hooks/use-currency', () => ({
  useCurrency: () => ({
    formatCurrency: ({ value }: { value: string }) => `$${value}`,
    formatCurrencyWithPrivacyMode: ({ value }: { value: string }) =>
      state.privacy ? '•••' : `$${value}`,
    formatExactCurrencyWithPrivacyMode: ({ value }: { value: string }) =>
      state.privacy ? '•••' : `$${value}`,
  }),
}))
vi.mock('@/lib/logo', () => ({
  getLogoTickerURL: () => undefined,
  getLogoDomainURL: () => undefined,
}))
vi.mock('@/lib/relay', () => ({
  NodeType: { Investment: 'Investment' },
  useRegisterConnection: () => undefined,
}))
vi.mock('@/components/page-add-button', () => ({ PageAddButton: () => null }))
vi.mock('@/components/history-collapsible', () => ({
  HistoryCollapsible: ({
    trigger,
    children,
  }: {
    trigger: ReactNode
    children: ReactNode
  }) => (
    <section>
      <header>{trigger}</header>
      {children}
    </section>
  ),
}))
vi.mock('@/components/router-list-item', () => ({
  RouterListItem: ({ label }: { label: ReactNode }) => (
    <a href="#holding">{label}</a>
  ),
}))

const holding = (
  id: string,
  name: string,
  symbol: string | null,
  account: string,
) => ({
  id,
  name,
  symbol,
  amount: '2',
  value: '200',
  quote: '59.25',
  averageCost: '56.584500978473581213',
  averageNeedsReview: false,
  unrealizedReturn: '10',
  unrealizedReturnPercent: '0.05',
  householdCurrency: { code: 'CAD' },
  user: { name: 'Joey' },
  account: {
    id: account,
    name: account,
    icon: null,
    user: { name: 'Joey', isSynthetic: false },
    householdCurrency: { code: 'CAD' },
  },
})
const holdings = [
  holding('1', 'Apple Inc.', 'AAPL', 'Retirement'),
  holding('2', 'My Apple shares', 'AAPL', 'Trading'),
  holding('3', 'Private fund', null, 'Retirement'),
]
function open() {
  render(
    <InvestmentsPanel
      fragmentRef={
        {
          investments: {
            __id: 'holdings',
            edges: holdings.map((node) => ({ node })),
          },
        } as never
      }
    />,
  )
}
afterEach(() => {
  cleanup()
  state.groupBy = 'symbol'
  state.privacy = false
})

it('combines identical symbols with different names and shows account identities in their rows', () => {
  open()
  const header = screen.getByRole('img', { name: 'AAPL' }).closest('header')!
  expect(within(header).getByRole('img', { name: 'AAPL' })).toBeTruthy()
  const rows = within(header.parentElement!).getAllByRole('link')
  expect(rows).toHaveLength(2)
  expect(within(rows[0]).getAllByText('Retirement')).toBeTruthy()
  expect(within(rows[0]).getByRole('img', { name: 'Retirement' })).toBeTruthy()
  expect(within(rows[1]).getAllByText('Trading')).toBeTruthy()
  for (const row of rows) {
    expect(row.textContent).not.toMatch(/AAPL|Apple/)
    expect(row.textContent).toContain('2 shares')
  }
  expect(
    screen.getByRole('img', { name: 'Private fund' }).closest('header'),
  ).toBeTruthy()
})

it('shows account headers and investment identities without repeated account or owner labels', () => {
  state.groupBy = 'account'
  open()
  const header = screen
    .getByRole('img', { name: 'Retirement' })
    .closest('header')!
  expect(within(header).getByRole('img', { name: 'Retirement' })).toBeTruthy()
  const rows = within(header.parentElement!).getAllByRole('link')
  expect(rows).toHaveLength(2)
  expect(within(rows[0]).getAllByText('Apple Inc.')).toBeTruthy()
  expect(within(rows[0]).getByRole('img', { name: 'Apple Inc.' })).toBeTruthy()
  for (const row of rows) {
    expect(row.textContent).not.toContain('Retirement')
    expect(within(row).queryByRole('img', { name: 'Joey' })).toBeNull()
  }
})

it('keeps share quantities and holding values masked in symbol grouping', () => {
  state.privacy = true
  open()
  const group = screen.getByRole('img', { name: 'AAPL' }).closest('section')!
  expect(group.textContent).not.toContain('4 shares')
  expect(group.textContent).not.toContain('2 shares')
  expect(group.textContent).not.toContain('$200')
  expect(group.textContent).toContain('•••')
})

it('shows full-precision average cost per share, not the current price', () => {
  state.groupBy = 'account'
  open()
  expect(
    screen.getAllByText(/avg \$56\.584500978473581213\/share/),
  ).toBeTruthy()
  expect(document.body.textContent).not.toContain('59.25')
})
