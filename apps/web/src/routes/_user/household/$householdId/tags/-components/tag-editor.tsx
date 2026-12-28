import { useRef, useState } from 'react'
import { useLingui } from '@lingui/react/macro'
import { useMutation, graphql } from 'react-relay'
import { Dialog, DialogHeader } from '@astryxdesign/core/Dialog'
import { Layout, LayoutContent, LayoutFooter } from '@astryxdesign/core/Layout'
import { Stack } from '@astryxdesign/core/Stack'
import { Button } from '@astryxdesign/core/Button'
import { TextInput } from '@astryxdesign/core/TextInput'
import { useToast } from '@astryxdesign/core/Toast'
import { FormError } from '@/components/form-error'
import { normalizeTagName } from '@/lib/tags'
import { useHousehold } from '@/hooks/use-household'
import { commitMutationResult } from '@/lib/relay'
import type { tagEditorCreateMutation } from './__generated__/tagEditorCreateMutation.graphql'

const create = graphql`
  mutation tagEditorCreateMutation($name: String!) {
    createTag(name: $name) {
      id
      name
    }
  }
`

/** Create-only tag dialog, mirroring MerchantEditor's create path. */
export function TagEditor({ onClose }: { onClose: () => void }) {
  const { t } = useLingui()
  const { household } = useHousehold()
  const toast = useToast()
  const saving = useRef(false)
  const [name, setName] = useState('')
  const [error, setError] = useState<string | null>(null)
  const [commitCreate, pending] = useMutation<tagEditorCreateMutation>(create)
  const save = async () => {
    if (pending || saving.current) return
    const cleaned = normalizeTagName(name)
    if (!cleaned) {
      setError(t`Tags are one word: no spaces or extra #, up to 50 characters.`)
      return
    }
    setError(null)
    saving.current = true
    const result = await commitMutationResult<tagEditorCreateMutation>(
      commitCreate,
      {
        variables: { name: cleaned },
        updater: (store) => {
          store.get(household.id)?.invalidateRecord()
        },
      },
    )
    saving.current = false
    if (result.status === 'error') {
      setError(t`Could not add this tag. It may already exist.`)
      return
    }
    toast({ body: t`Tag added`, type: 'info' })
    onClose()
  }
  return (
    <Dialog
      isOpen
      onOpenChange={(open) => {
        if (!open && !pending) onClose()
      }}
      purpose="form"
    >
      <Layout
        header={<DialogHeader title={t`Add tag`} />}
        content={
          <LayoutContent>
            <Stack gap={4}>
              <TextInput
                label={t`Tag name`}
                description={t`Group a project or trip across categories, merchants and accounts.`}
                placeholder="furnishing"
                value={name}
                onChange={setName}
                hasAutoFocus
                isRequired
                isDisabled={pending}
                autoComplete="off"
                autoCapitalize="off"
                hasAutoCorrect={false}
                onEnter={() => void save()}
              />
              {error && <FormError>{error}</FormError>}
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
                label={t`Save`}
                onClick={() => void save()}
                isLoading={pending}
                isDisabled={pending || !name.trim()}
              />
            </Stack>
          </LayoutFooter>
        }
      />
    </Dialog>
  )
}
