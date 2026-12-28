// @vitest-environment jsdom
import '@/test/browser-setup'
import { cleanup, fireEvent, render, screen } from '@testing-library/react'
import { afterEach, expect, it, vi } from 'vitest'
import { FormError } from './form-error'
import {
  firstFieldErrorMessage,
  useInvalidSubmitToast,
} from '@/lib/form-validation'

const mocks = vi.hoisted(() => ({ toast: vi.fn() }))
vi.mock('@astryxdesign/core/Toast', () => ({ useToast: () => mocks.toast }))

afterEach(() => {
  cleanup()
  mocks.toast.mockClear()
})

it('picks the first human field message', () => {
  expect(
    firstFieldErrorMessage({
      amount: { errors: [{ message: 'Enter an amount' }] },
      accountId: { errors: [{ message: 'Please select an account' }] },
    }),
  ).toBe('Enter an amount')
  expect(firstFieldErrorMessage({ amount: { errors: [] } })).toBeUndefined()
})

it('renders no inline box that could shift layout', () => {
  const { container } = render(
    <FormError errors={[{ message: 'Enter an amount' }]} />,
  )
  expect(container.innerHTML).toBe('')
})

it('toasts with dedupe id and focuses the first invalid field', async () => {
  function Probe() {
    const invalidSubmitToast = useInvalidSubmitToast()
    return (
      <>
        <button type="button" aria-invalid="true">
          Amount
        </button>
        <button
          type="button"
          onClick={() => invalidSubmitToast('Enter an amount')}
        >
          Save
        </button>
      </>
    )
  }
  render(<Probe />)
  fireEvent.click(screen.getByRole('button', { name: 'Save' }))
  fireEvent.click(screen.getByRole('button', { name: 'Save' }))
  expect(mocks.toast).toHaveBeenCalledTimes(2)
  expect(mocks.toast).toHaveBeenCalledWith(
    expect.objectContaining({
      type: 'error',
      body: 'Enter an amount',
      uniqueID: 'form-validation',
      collisionBehavior: 'overwrite',
    }),
  )
  await vi.waitFor(() =>
    expect(document.activeElement?.textContent).toBe('Amount'),
  )
})
