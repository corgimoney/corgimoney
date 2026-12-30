import { useLingui } from '@lingui/react/macro'
import { Trans } from '@lingui/react/macro'
import { Layout, LayoutContent } from '@astryxdesign/core/Layout'
import { Button } from '@astryxdesign/core/Button'
import { Dialog, DialogHeader } from '@astryxdesign/core/Dialog'
import { EmptyState } from '@astryxdesign/core/EmptyState'
import { FormLayout } from '@astryxdesign/core/FormLayout'
import { Icon as AstryxIcon } from '@astryxdesign/core/Icon'
import { List, ListItem } from '@astryxdesign/core/List'
import {
  SegmentedControl,
  SegmentedControlItem,
} from '@astryxdesign/core/SegmentedControl'
import { Selector } from '@astryxdesign/core/Selector'
import { Stack } from '@astryxdesign/core/Stack'
import { Text } from '@astryxdesign/core/Text'
import { TextInput } from '@astryxdesign/core/TextInput'
import { useToast } from '@astryxdesign/core/Toast'
import { CopyIcon, KeyRoundIcon, PlusIcon } from 'lucide-react'
import { useRef, useState } from 'react'
import { useFragment, useMutation } from 'react-relay'
import { graphql } from 'relay-runtime'
import { match } from 'ts-pattern'

import type { apiTokensSettingsFragment$key } from './__generated__/apiTokensSettingsFragment.graphql'
import type { apiTokensSettingsCreateMutation } from './__generated__/apiTokensSettingsCreateMutation.graphql'
import type { apiTokensSettingsRevokeMutation } from './__generated__/apiTokensSettingsRevokeMutation.graphql'

import { useHousehold } from '@/hooks/use-household'
import { commitMutationResult } from '@/lib/relay'

const apiTokensSettingsFragment = graphql`
  fragment apiTokensSettingsFragment on Query {
    apiTokens {
      id
      name
      scopes
      expiresAt
      lastUsedAt
      createTime
    }
  }
`

const createMutation = graphql`
  mutation apiTokensSettingsCreateMutation(
    $name: String!
    $householdID: ID!
    $scopes: [ApiTokenScope!]!
    $expiresAt: Time
  ) {
    createApiToken(
      name: $name
      householdID: $householdID
      scopes: $scopes
      expiresAt: $expiresAt
    ) {
      token
      apiToken {
        id
        name
        householdID
        scopes
        expiresAt
        lastUsedAt
        createTime
      }
    }
  }
`

const revokeMutation = graphql`
  mutation apiTokensSettingsRevokeMutation($id: ID!) {
    revokeApiToken(id: $id)
  }
`

export type ApiTokenItem = {
  readonly id: string
  readonly name: string
  readonly scopes: readonly string[]
  readonly expiresAt?: string | null
  readonly lastUsedAt?: string | null
  readonly createTime: string
}

type Access = 'read' | 'write'
type Expiry = 'never' | '30' | '90' | '365'

const DAY_MS = 24 * 60 * 60 * 1000

export function ApiTokensSettings({
  tokensRef,
}: {
  tokensRef: apiTokensSettingsFragment$key
}) {
  const { apiTokens: tokens } = useFragment(
    apiTokensSettingsFragment,
    tokensRef,
  )
  const { t } = useLingui()
  const showToast = useToast()
  const { household } = useHousehold()

  const [commitCreate, isCreateInFlight] =
    useMutation<apiTokensSettingsCreateMutation>(createMutation)
  const [commitRevoke, isRevokeInFlight] =
    useMutation<apiTokensSettingsRevokeMutation>(revokeMutation)

  const [createOpen, setCreateOpen] = useState(false)
  const [name, setName] = useState('')
  const [access, setAccess] = useState<Access>('read')
  const [expiry, setExpiry] = useState<Expiry>('never')
  const [revealedToken, setRevealedToken] = useState<string | null>(null)
  const [revokeTarget, setRevokeTarget] = useState<ApiTokenItem | null>(null)
  const submittingRef = useRef(false)

  const formatDate = (value: string) =>
    new Date(value).toLocaleDateString(household.locale, {
      month: 'short',
      day: 'numeric',
      year: 'numeric',
    })

  const scopeLabel = (scope: string) =>
    scope === 'WRITE' ? t`Write` : scope === 'READ' ? t`Read` : scope

  const resetCreateForm = () => {
    setName('')
    setAccess('read')
    setExpiry('never')
  }

  const handleCreate = async () => {
    if (submittingRef.current) return
    const trimmedName = name.trim()
    if (trimmedName.length === 0) {
      showToast({ type: 'error', body: t`Give the token a name.` })
      return
    }
    if (trimmedName.length > 80) {
      showToast({
        type: 'error',
        body: t`Token names can be at most 80 characters.`,
      })
      return
    }
    // household.id is a GraphQL ID string and Ent global IDs exceed
    // Int32, so pass it through as-is instead of Number(...).
    submittingRef.current = true
    try {
      const result =
        await commitMutationResult<apiTokensSettingsCreateMutation>(
          commitCreate,
          {
            variables: {
              name: trimmedName,
              householdID: household.id,
              scopes: access === 'write' ? ['READ', 'WRITE'] : ['READ'],
              expiresAt:
                expiry === 'never'
                  ? null
                  : new Date(
                      Date.now() + Number(expiry) * DAY_MS,
                    ).toISOString(),
            },
            updater: (store) => {
              store.get(household.id)?.invalidateRecord()
            },
          },
        )

      match(result)
        .with({ status: 'success' }, ({ data }) => {
          setCreateOpen(false)
          resetCreateForm()
          setRevealedToken(data.createApiToken.token)
        })
        .with({ status: 'error' }, () => {
          showToast({
            type: 'error',
            body: t`Could not create the API token. Please try again.`,
          })
        })
        .exhaustive()
    } finally {
      submittingRef.current = false
    }
  }

  const handleCopy = async () => {
    if (revealedToken === null) return
    try {
      await navigator.clipboard.writeText(revealedToken)
      showToast({ type: 'info', body: t`Token copied.` })
    } catch {
      showToast({
        type: 'error',
        body: t`Could not copy the token. Copy it manually instead.`,
      })
    }
  }

  const handleConfirmRevoke = async () => {
    if (revokeTarget === null || submittingRef.current) return
    submittingRef.current = true
    try {
      const result =
        await commitMutationResult<apiTokensSettingsRevokeMutation>(
          commitRevoke,
          {
            variables: { id: revokeTarget.id },
            updater: (store) => {
              store.get(household.id)?.invalidateRecord()
            },
          },
        )

      match(result)
        .with({ status: 'success' }, ({ data }) => {
          setRevokeTarget(null)
          if (data.revokeApiToken) {
            showToast({ type: 'info', body: t`API token revoked.` })
          } else {
            showToast({
              type: 'error',
              body: t`That token no longer exists.`,
            })
          }
        })
        .with({ status: 'error' }, () => {
          showToast({
            type: 'error',
            body: t`Could not revoke the API token. Please try again.`,
          })
        })
        .exhaustive()
    } finally {
      submittingRef.current = false
    }
  }

  return (
    <Stack direction="vertical" gap={4} width="100%" className="max-w-2xl">
      <Text color="secondary">
        {t`Personal access tokens let agents, scripts, and other tools access this household through the API and the MCP endpoint at /api/mcp. Each token is tied to you and this household, so treat it like a password.`}
      </Text>
      <Stack direction="horizontal" gap={4}>
        <Button
          label={t`Create token`}
          variant="primary"
          icon={<AstryxIcon icon={PlusIcon} />}
          onClick={() => setCreateOpen(true)}
        />
      </Stack>

      {tokens.length === 0 ? (
        <EmptyState
          icon={<AstryxIcon icon={KeyRoundIcon} />}
          title={t`No API tokens yet`}
          description={t`Create a token to let an agent or script access this household.`}
          headingLevel={2}
        />
      ) : (
        <List edge="outset" hasDividers>
          {tokens.map((token) => (
            <ListItem
              key={token.id}
              label={token.name}
              description={
                <Stack direction="vertical" gap={0.5}>
                  <Text type="supporting" color="secondary">
                    {token.scopes.map(scopeLabel).join(' · ')}
                  </Text>
                  <Text type="supporting" color="secondary">
                    {t`Created ${formatDate(token.createTime)}`} ·{' '}
                    {token.lastUsedAt
                      ? t`Last used ${formatDate(token.lastUsedAt)}`
                      : t`Last used: Never`}{' '}
                    ·{' '}
                    {token.expiresAt
                      ? t`Expires ${formatDate(token.expiresAt)}`
                      : t`No expiry`}
                  </Text>
                </Stack>
              }
              endContent={
                <Button
                  label={t`Revoke ${token.name}`}
                  variant="ghost"
                  onClick={() => setRevokeTarget(token)}
                >
                  {t`Revoke`}
                </Button>
              }
            />
          ))}
        </List>
      )}

      <Dialog
        isOpen={createOpen}
        onOpenChange={(open) => {
          setCreateOpen(open)
          if (!open) resetCreateForm()
        }}
        purpose="info"
        padding={0}
      >
        <Layout
          padding={6}
          header={
            <DialogHeader
              title={
                <>
                  <Trans>Create API token</Trans>
                </>
              }
              onOpenChange={(open) => {
                setCreateOpen(open)
                if (!open) resetCreateForm()
              }}
            />
          }
        >
          <LayoutContent>
            <Stack direction="vertical" gap={6} paddingBlockStart={4}>
              <Stack
                as="form"
                direction="vertical"
                gap={6}
                id="create-api-token-form"
                onSubmit={(e) => {
                  e.preventDefault()
                  void handleCreate()
                }}
              >
                <FormLayout>
                  <TextInput
                    data-1p-ignore
                    id="api-token-name"
                    label={t`Name`}
                    placeholder={t`e.g. Claude`}
                    autoComplete="off"
                    value={name}
                    onChange={(value) => setName(value)}
                    htmlName="name"
                  />
                  <Stack direction="vertical" gap={1}>
                    <Text type="label">
                      <Trans>Access</Trans>
                    </Text>
                    <SegmentedControl
                      label={t`Access`}
                      value={access}
                      onChange={(value) => {
                        if (value === 'read' || value === 'write') {
                          setAccess(value)
                        }
                      }}
                    >
                      <SegmentedControlItem value="read" label={t`Read only`} />
                      <SegmentedControlItem
                        value="write"
                        label={t`Read + write`}
                      />
                    </SegmentedControl>
                  </Stack>
                  <Selector
                    id="api-token-expiry"
                    label={t`Expiry`}
                    value={expiry}
                    onChange={(value) => {
                      if (
                        value === 'never' ||
                        value === '30' ||
                        value === '90' ||
                        value === '365'
                      ) {
                        setExpiry(value)
                      }
                    }}
                    options={[
                      { value: 'never', label: String(t`Never`) },
                      { value: '30', label: String(t`30 days`) },
                      { value: '90', label: String(t`90 days`) },
                      { value: '365', label: String(t`1 year`) },
                    ]}
                  />
                </FormLayout>
              </Stack>
              <Stack
                direction="horizontal"
                gap={3}
                align="center"
                wrap="wrap"
                justify="end"
              >
                <Button
                  label={t`Cancel`}
                  onClick={() => {
                    setCreateOpen(false)
                    resetCreateForm()
                  }}
                />
                <Button
                  type="submit"
                  form="create-api-token-form"
                  label={String(
                    isCreateInFlight ? t`Creating...` : t`Create token`,
                  )}
                  variant="primary"
                  isDisabled={isCreateInFlight}
                >
                  {isCreateInFlight ? t`Creating...` : t`Create token`}
                </Button>
              </Stack>
            </Stack>
          </LayoutContent>
        </Layout>
      </Dialog>

      <Dialog
        isOpen={revealedToken !== null}
        onOpenChange={(open) => {
          if (!open) setRevealedToken(null)
        }}
        purpose="info"
        padding={0}
      >
        <Layout
          padding={6}
          header={
            <DialogHeader
              title={
                <>
                  <Trans>Your new API token</Trans>
                </>
              }
              onOpenChange={(open) => {
                if (!open) setRevealedToken(null)
              }}
            />
          }
        >
          <LayoutContent>
            <Stack direction="vertical" gap={6} paddingBlockStart={4}>
              <Text as="div" display="block" type="supporting">
                <Trans>
                  Copy this token now and store it somewhere safe. It is shown
                  only once and cannot be recovered later.
                </Trans>
              </Text>
              <TextInput
                data-1p-ignore
                id="api-token-secret"
                label={t`API token`}
                value={revealedToken ?? ''}
                isReadOnly
                autoComplete="off"
              />
              <Stack
                direction="horizontal"
                gap={3}
                align="center"
                wrap="wrap"
                justify="end"
              >
                <Button
                  label={t`Copy token`}
                  icon={<AstryxIcon icon={CopyIcon} />}
                  onClick={() => void handleCopy()}
                />
                <Button
                  label={t`Done`}
                  variant="primary"
                  onClick={() => setRevealedToken(null)}
                />
              </Stack>
            </Stack>
          </LayoutContent>
        </Layout>
      </Dialog>

      <Dialog
        isOpen={revokeTarget !== null}
        onOpenChange={(open) => {
          if (!open) setRevokeTarget(null)
        }}
        purpose="info"
        role="alertdialog"
        padding={0}
      >
        <Layout
          padding={6}
          header={
            <DialogHeader
              title={
                <>
                  <Trans>Revoke API token?</Trans>
                </>
              }
              onOpenChange={(open) => {
                if (!open) setRevokeTarget(null)
              }}
            />
          }
        >
          <LayoutContent>
            <Stack direction="vertical" gap={6} paddingBlockStart={4}>
              <Text as="div" display="block" type="supporting">
                {revokeTarget
                  ? t`"${revokeTarget.name}" will stop working immediately. Anything using it will lose access to this household.`
                  : null}
              </Text>
              <Stack
                direction="horizontal"
                gap={3}
                align="center"
                wrap="wrap"
                justify="end"
              >
                <Button
                  label={t`Cancel`}
                  onClick={() => setRevokeTarget(null)}
                />
                <Button
                  variant="destructive"
                  isDisabled={isRevokeInFlight}
                  onClick={() => void handleConfirmRevoke()}
                  label={t`Revoke token`}
                >
                  {isRevokeInFlight ? t`Revoking...` : t`Revoke`}
                </Button>
              </Stack>
            </Stack>
          </LayoutContent>
        </Layout>
      </Dialog>
    </Stack>
  )
}
