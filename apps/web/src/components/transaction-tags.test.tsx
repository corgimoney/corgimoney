// @vitest-environment jsdom
import '@/test/browser-setup'
import { cleanup, render, screen } from '@testing-library/react'
import { afterEach, expect, it, vi } from 'vitest'
import { TransactionTags } from './transaction-tags'
import { transactionTagNames } from '@/lib/tags'

vi.mock('react-relay', () => ({
  graphql: () => ({}),
  useFragment: (_fragment: unknown, ref: unknown) => ref,
}))
const withTags = (...names: string[]) =>
  ({
    tags: {
      edges: names.map((name, index) => ({
        node: { id: String(index), name },
      })),
    },
  }) as never

afterEach(cleanup)

it('renders every tag of a multi-tag transaction with a # prefix', () => {
  render(<TransactionTags fragmentRef={withTags('furnishing', 'tokyo-trip')} />)
  expect(screen.getByText('#furnishing')).toBeTruthy()
  expect(screen.getByText('#tokyo-trip')).toBeTruthy()
  expect(screen.getByLabelText('Tags: #furnishing #tokyo-trip')).toBeTruthy()
})

it('caps dense surfaces with a +N token naming the hidden tags', () => {
  render(
    <TransactionTags
      fragmentRef={withTags('a', 'b', 'c', 'd')}
      maxVisible={2}
    />,
  )
  expect(screen.getByText('#a')).toBeTruthy()
  expect(screen.getByText('#b')).toBeTruthy()
  expect(screen.queryByText('#c')).toBeNull()
  expect(screen.getByText('+2')).toBeTruthy()
})

it('renders nothing without tags and reads names from the connection', () => {
  const { container } = render(<TransactionTags fragmentRef={withTags()} />)
  expect(container.firstChild).toBeNull()
  expect(
    transactionTagNames({
      edges: [
        { node: { name: 'furnishing' } },
        null,
        { node: { name: 'tokyo-trip' } },
      ],
    }),
  ).toEqual(['furnishing', 'tokyo-trip'])
  expect(transactionTagNames(null)).toEqual([])
})
