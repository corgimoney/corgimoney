// @vitest-environment jsdom
import '@/test/browser-setup'
import {
  act,
  cleanup,
  fireEvent,
  render,
  screen,
  waitFor,
} from '@testing-library/react'
import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { MergeCategory } from './merge-category'

const mocks = vi.hoisted(() => ({
  commit: vi.fn(),
  toast: vi.fn(),
}))

vi.mock('@/hooks/use-household', () => ({
  useHousehold: () => ({ household: { id: 'household-1' } }),
}))
vi.mock('react-relay', async (original) => ({
  ...(await original<typeof import('react-relay')>()),
  useMutation: () => [vi.fn(), false],
}))
vi.mock('@/lib/relay', () => ({
  commitMutationResult: (...args: unknown[]) => mocks.commit(...args),
}))
vi.mock('@astryxdesign/core/Toast', () => ({ useToast: () => mocks.toast }))
vi.mock('@astryxdesign/core/Selector', () => ({
  Selector: ({
    options,
    onChange,
  }: {
    options: Array<{ value: string; label: string }>
    onChange: (value: string) => void
  }) => (
    <>
      <p>Targets: {options.map((option) => option.label).join(',')}</p>
      {options.map((option) => (
        <button key={option.value} onClick={() => onChange(option.value)}>
          Choose {option.label}
        </button>
      ))}
    </>
  ),
}))

beforeEach(() => {
  vi.clearAllMocks()
})
afterEach(cleanup)

it('confirms lifetime count, merges once into the chosen target and navigates only after success', async () => {
  const close = vi.fn()
  const merged = vi.fn().mockResolvedValue(undefined)
  let finish!: (value: unknown) => void
  mocks.commit.mockImplementation(
    () =>
      new Promise((resolve) => {
        finish = resolve
      }),
  )
  render(
    <MergeCategory
      category={{ id: 'source-1', name: 'Coffee' }}
      targets={[
        { id: 'target-1', name: 'Restaurant' },
        { id: 'target-2', name: 'Groceries' },
      ]}
      transactionCount={72}
      onClose={close}
      onMerged={merged}
    />,
  )
  expect(screen.getByText(/Move all 72 transactions from Coffee/)).toBeTruthy()
  expect(screen.getByText('Targets: Restaurant,Groceries')).toBeTruthy()
  fireEvent.click(screen.getByRole('button', { name: 'Merge categories' }))
  expect(mocks.commit).not.toHaveBeenCalled()
  fireEvent.click(screen.getByRole('button', { name: 'Choose Restaurant' }))
  expect(
    screen.getByText(/Coffee will be removed. This cannot be undone./),
  ).toBeTruthy()
  fireEvent.click(screen.getByRole('button', { name: 'Merge categories' }))
  fireEvent.click(screen.getByRole('button', { name: 'Merge categories' }))
  expect(mocks.commit).toHaveBeenCalledTimes(1)
  expect(mocks.commit.mock.calls[0][1].variables).toEqual({
    sourceID: 'source-1',
    targetID: 'target-1',
  })
  expect(merged).not.toHaveBeenCalled()
  await act(async () =>
    finish({
      status: 'success',
      data: {
        mergeTransactionCategory: {
          reassignedCount: 72,
          targetCategory: { id: 'target-1' },
        },
      },
    }),
  )
  expect(close).toHaveBeenCalledOnce()
  expect(merged).toHaveBeenCalledWith('target-1')
})

it('keeps the dialog open and toasts on failure', async () => {
  const close = vi.fn()
  const merged = vi.fn()
  mocks.commit.mockResolvedValue({
    status: 'error',
    error: new Error('nope'),
  })
  render(
    <MergeCategory
      category={{ id: 'source-1', name: 'Coffee' }}
      targets={[{ id: 'target-1', name: 'Restaurant' }]}
      transactionCount={3}
      onClose={close}
      onMerged={merged}
    />,
  )
  fireEvent.click(screen.getByRole('button', { name: 'Choose Restaurant' }))
  fireEvent.click(screen.getByRole('button', { name: 'Merge categories' }))
  await waitFor(() => expect(mocks.commit).toHaveBeenCalledOnce())
  expect(close).not.toHaveBeenCalled()
  expect(merged).not.toHaveBeenCalled()
  await waitFor(() =>
    expect(mocks.toast).toHaveBeenCalledWith(
      expect.objectContaining({
        body: 'Could not merge these categories. Please try again.',
        type: 'error',
      }),
    ),
  )
})
