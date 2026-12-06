import { useLingui } from '@lingui/react/macro'
import { AlertDialog } from '@astryxdesign/core/AlertDialog'
import { useState } from 'react'

export function TransactionDeleteConfirmation({
  isOpen,
  onOpenChange,
  pending,
  onDelete,
}: {
  isOpen: boolean
  onOpenChange: (open: boolean) => void
  pending: boolean
  onDelete: () => Promise<boolean>
}) {
  const { t } = useLingui()
  const [submitting, setSubmitting] = useState(false)
  const [error, setError] = useState('')
  const busy = pending || submitting
  return (
    <AlertDialog
      isOpen={isOpen}
      onOpenChange={(open) => {
        if (!busy) {
          setError('')
          onOpenChange(open)
        }
      }}
      title={t`Delete transaction?`}
      description={
        error ||
        t`This will permanently remove this transaction and its entries. You can’t undo this.`
      }
      actionLabel={t`Delete transaction`}
      isActionLoading={busy}
      onAction={async () => {
        if (busy) return
        setSubmitting(true)
        setError('')
        try {
          if (await onDelete()) {
            // The editor is retained after its parent dialog closes. Explicitly
            // close this nested modal too, or its scroll/focus lock survives.
            onOpenChange(false)
          } else {
            setError(t`Could not delete this transaction. Please try again.`)
          }
        } catch {
          setError(t`Could not delete this transaction. Please try again.`)
        } finally {
          setSubmitting(false)
        }
      }}
    />
  )
}
