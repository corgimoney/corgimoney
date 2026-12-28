// @vitest-environment jsdom
import '@/test/browser-setup'
import { cleanup, render, screen, within } from '@testing-library/react'
import { afterEach, expect, it, vi } from 'vitest'
import { TagsPanel } from './tags-panel'

const summary = (total: string, transactionCount: number) => ({
  total,
  transactionCount,
  average: '10',
})
const tag = (
  id: string,
  name: string,
  lifetime: ReturnType<typeof summary>,
  period: ReturnType<typeof summary>,
) => ({
  node: {
    id,
    name,
    insights: { currencyCode: 'USD', lifetime, period },
  },
})
vi.mock('react-relay', () => ({
  graphql: () => ({}),
  useFragment: (_fragment: unknown, ref: unknown) => ref,
  useMutation: () => [vi.fn(), false],
}))
vi.mock('@tanstack/react-router', () => ({
  useParams: () => ({ householdId: 'household' }),
  useRouter: () => ({ buildLocation: () => ({ href: '/tag' }) }),
}))
vi.mock('@/hooks/use-history-state', async () => {
  const { useState } = await import('react')
  return {
    useHistoryState: (_name: string, initial: string) => useState(initial),
  }
})
vi.mock('@/hooks/use-currency', () => ({
  useCurrency: () => ({
    formatCurrencyWithPrivacyMode: ({
      value,
      currencyCode,
    }: {
      value: string
      currencyCode: string
    }) => `${currencyCode} ${value}`,
  }),
}))
vi.mock('@/components/date-period-filter', () => ({
  DatePeriodFilter: () => <p>Selected period</p>,
}))
vi.mock('./tag-editor', () => ({ TagEditor: () => null }))
vi.mock('@/components/router-list-item', () => ({
  RouterListItem: ({
    label,
    description,
    endContent,
    startContent,
    params,
  }: {
    label: string
    description: string
    endContent: React.ReactNode
    startContent: React.ReactNode
    params: { tagId?: string }
  }) => (
    <li>
      <a href={`/${params.tagId}`}>
        {startContent}
        {label}
        {description}
        {endContent}
      </a>
    </li>
  ),
}))
afterEach(cleanup)

it('shows the empty state when the household has no tags', () => {
  render(
    <TagsPanel
      fragmentRef={{ tags: { edges: [] } } as never}
      start="2026-11-01"
      end="2026-11-30"
      onDateRangeChange={vi.fn()}
    />,
  )
  expect(screen.getByText('No tags yet')).toBeTruthy()
  expect(screen.getByText(/#furnishing or #tokyo-trip/)).toBeTruthy()
  expect(screen.getAllByRole('button', { name: 'Add tag' }).length).toBe(2)
})

it('headlines lifetime total spent per tag with period spend alongside', () => {
  render(
    <TagsPanel
      fragmentRef={
        {
          tags: {
            edges: [
              tag('2', 'tokyo-trip', summary('300', 4), summary('50', 1)),
              tag('1', 'furnishing', summary('900', 12), summary('200', 3)),
            ],
          },
        } as never
      }
      start="2026-11-01"
      end="2026-11-30"
      onDateRangeChange={vi.fn()}
    />,
  )
  const list = screen.getByRole('list', { name: 'Tags' })
  const links = within(list).getAllByRole('link')
  expect(links.map((link) => link.getAttribute('href'))).toEqual(['/1', '/2'])
  expect(within(list).getByText(/#furnishing/)).toBeTruthy()
  expect(within(list).getByText('USD 900')).toBeTruthy()
  expect(
    within(list).getByText(/12 transactions · USD 200 this period/),
  ).toBeTruthy()
  expect(
    screen.getByText(/counts toward each tag, so tag totals can add up/),
  ).toBeTruthy()
})
