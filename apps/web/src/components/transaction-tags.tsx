import { useLingui } from '@lingui/react/macro'
import { Stack } from '@astryxdesign/core/Stack'
import { Token } from '@astryxdesign/core/Token'
import { graphql, useFragment } from 'react-relay'
import type { transactionTagsFragment$key } from './__generated__/transactionTagsFragment.graphql'

const fragment = graphql`
  fragment transactionTagsFragment on Transaction {
    tags {
      edges {
        node {
          name
        }
      }
    }
  }
`

/**
 * Read-only #tag tokens for a transaction. Wraps when there is room;
 * maxVisible caps dense surfaces (list card, table) with a +N token whose
 * accessible description names the hidden tags.
 */
export function TransactionTags({
  fragmentRef,
  maxVisible,
  size = 'sm',
}: {
  fragmentRef: transactionTagsFragment$key
  maxVisible?: number
  size?: 'sm' | 'md' | 'lg'
}) {
  const { t } = useLingui()
  const data = useFragment(fragment, fragmentRef)
  const names = (data.tags?.edges ?? []).flatMap((edge) =>
    edge?.node ? [edge.node.name] : [],
  )
  if (names.length === 0) return null
  const visible = maxVisible === undefined ? names : names.slice(0, maxVisible)
  const hidden = names.slice(visible.length)
  return (
    <Stack
      direction="horizontal"
      gap={1}
      wrap="wrap"
      aria-label={t`Tags: ${names.map((name) => `#${name}`).join(' ')}`}
    >
      {visible.map((name) => (
        <Token key={name} size={size} label={`#${name}`} />
      ))}
      {hidden.length > 0 && (
        <Token
          size={size}
          label={`+${hidden.length}`}
          description={hidden.map((name) => `#${name}`).join(' ')}
        />
      )}
    </Stack>
  )
}
