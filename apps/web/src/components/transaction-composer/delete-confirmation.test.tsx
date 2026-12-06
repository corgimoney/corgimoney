// @vitest-environment jsdom
import '@/test/browser-setup'
import { useState } from 'react'
import { Dialog } from '@astryxdesign/core/Dialog'
import {
  act,
  cleanup,
  fireEvent,
  render,
  screen,
  waitFor,
  within,
} from '@testing-library/react'
import { afterEach, expect, it } from 'vitest'
import { TransactionDeleteConfirmation } from './delete-confirmation'

afterEach(cleanup)

it('releases the nested modal and scroll lock after deletion closes the retained editor', async () => {
  let complete!: () => void
  const deletion = new Promise<void>((resolve) => {
    complete = resolve
  })
  function Editor() {
    const [open, setOpen] = useState(true)
    const [confirm, setConfirm] = useState(true)
    return (
      <Dialog
        aria-label="Edit transaction"
        isOpen={open}
        onOpenChange={setOpen}
      >
        <p>Editor</p>
        <TransactionDeleteConfirmation
          isOpen={confirm}
          onOpenChange={setConfirm}
          pending={false}
          onDelete={async () => {
            await deletion
            setOpen(false)
            return true
          }}
        />
      </Dialog>
    )
  }
  render(<Editor />)
  fireEvent.click(
    within(screen.getByRole('alertdialog')).getByRole('button', {
      name: 'Delete transaction',
    }),
  )
  expect(document.documentElement.style.overflow).toBe('hidden')
  await act(async () => complete())
  await waitFor(() =>
    expect(document.querySelectorAll('dialog[open]')).toHaveLength(0),
  )
  expect(document.documentElement.style.overflow).not.toBe('hidden')
})
