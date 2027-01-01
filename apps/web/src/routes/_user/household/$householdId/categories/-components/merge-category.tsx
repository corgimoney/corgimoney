import { useRef, useState } from 'react'
import { useLingui } from '@lingui/react/macro'
import { useMutation, graphql } from 'react-relay'
import { Dialog, DialogHeader } from '@astryxdesign/core/Dialog'
import { Layout, LayoutContent, LayoutFooter } from '@astryxdesign/core/Layout'
import { Stack } from '@astryxdesign/core/Stack'
import { Text } from '@astryxdesign/core/Text'
import { Button } from '@astryxdesign/core/Button'
import { Selector } from '@astryxdesign/core/Selector'
import { useToast } from '@astryxdesign/core/Toast'
import { useInvalidSubmitToast } from '@/lib/form-validation'
import { useHousehold } from '@/hooks/use-household'
import { commitMutationResult } from '@/lib/relay'
import type { mergeCategoryMutation } from './__generated__/mergeCategoryMutation.graphql'

const mutation = graphql`
  mutation mergeCategoryMutation($sourceID: ID!, $targetID: ID!) {
    mergeTransactionCategory(sourceID: $sourceID, targetID: $targetID) {
      deletedTransactionCategoryID
      reassignedCount
      targetCategory {
        id
        name
        icon
      }
    }
  }
`

export type MergeCategoryTarget = {
  id: string
  name: string
}

export function MergeCategory({
  category,
  targets,
  transactionCount,
  onClose,
  onMerged,
}: {
  category: { id: string; name: string }
  // Same-type categories the source may merge into, excluding itself.
  targets: ReadonlyArray<MergeCategoryTarget>
  transactionCount: number
  onClose: () => void
  onMerged: (id: string) => Promise<void>
}) {
  const { t, i18n } = useLingui()
  const { household } = useHousehold()
  const toast = useToast()
  const saving = useRef(false)
  const [targetId, setTargetId] = useState<string | null>(null)
  const invalidSubmitToast = useInvalidSubmitToast()
  const [commit, pending] = useMutation<mergeCategoryMutation>(mutation)
  const target = targets.find((candidate) => candidate.id === targetId)
  const merge = async () => {
    if (!target || target.id === category.id || pending || saving.current)
      return
    saving.current = true
    const result = await commitMutationResult<mergeCategoryMutation>(commit, {
      variables: { sourceID: category.id, targetID: target.id },
      updater: (store) => {
        store.get(household.id)?.invalidateRecord()
      },
    })
    saving.current = false
    if (result.status === 'error') {
      invalidSubmitToast(t`Could not merge these categories. Please try again.`)
      return
    }
    const count = i18n.number(
      result.data.mergeTransactionCategory.reassignedCount,
    )
    toast({ body: t`Merged ${count} transactions`, type: 'info' })
    onClose()
    await onMerged(result.data.mergeTransactionCategory.targetCategory.id)
  }
  const count = i18n.number(transactionCount)
  return (
    <Dialog
      isOpen
      purpose="form"
      onOpenChange={(open) => {
        if (!open && !pending) onClose()
      }}
    >
      <Layout
        header={<DialogHeader title={t`Merge category`} />}
        content={
          <LayoutContent>
            <Stack gap={4}>
              <Text>{t`Move all ${count} transactions from ${category.name} to another category, including dates and members outside the current view.`}</Text>
              <Selector
                label={t`Merge into`}
                placeholder={t`Choose a category`}
                hasSearch
                options={targets.map((candidate) => ({
                  value: candidate.id,
                  label: candidate.name,
                }))}
                value={targetId ?? undefined}
                onChange={setTargetId}
                isDisabled={pending}
              />
              {target && (
                <Text color="secondary">{t`${target.name} will keep its name and icon. ${category.name} will be removed. This cannot be undone.`}</Text>
              )}
            </Stack>
          </LayoutContent>
        }
        footer={
          <LayoutFooter>
            <Stack direction="horizontal" gap={2} justify="end">
              <Button
                label={t`Cancel`}
                variant="secondary"
                onClick={onClose}
                isDisabled={pending}
              />
              <Button
                label={t`Merge categories`}
                onClick={() => void merge()}
                isLoading={pending}
                isDisabled={pending || !target}
              />
            </Stack>
          </LayoutFooter>
        }
      />
    </Dialog>
  )
}
