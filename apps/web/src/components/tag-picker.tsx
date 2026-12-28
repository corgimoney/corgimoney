import { typeaheadScrollMenu } from './typeahead-scroll-menu'
import composerStyles from '@/components/transaction-composer/composer.module.css'
import { useCallback, useMemo, useRef, useState } from 'react'
import { useLingui } from '@lingui/react/macro'
import { Tokenizer } from '@astryxdesign/core/Tokenizer'
import type { SearchSource } from '@astryxdesign/core/Typeahead'
import { Button } from '@astryxdesign/core/Button'
import { Card } from '@astryxdesign/core/Card'
import { Item } from '@astryxdesign/core/Item'
import { Stack } from '@astryxdesign/core/Stack'
import { Text } from '@astryxdesign/core/Text'
import { TextInput } from '@astryxdesign/core/TextInput'
import { Token } from '@astryxdesign/core/Token'
import { fetchQuery, graphql, useRelayEnvironment } from 'react-relay'
import { useComposer } from './transaction-composer/context'
import { dedupeTagNames, normalizeTagName, tagKey } from '@/lib/tags'
import { ComposerEditor } from './transaction-composer/controls'
import type { tagPickerQuery } from './__generated__/tagPickerQuery.graphql'

const query = graphql`
  query tagPickerQuery {
    household {
      tags(first: 100) {
        edges {
          node {
            name
          }
        }
      }
    }
  }
`

type TagItem = {
  id: string
  label: string
  name: string
}

const toItem = (name: string): TagItem => ({
  id: tagKey(name),
  label: `#${name}`,
  name,
})

type TagPickerProps = {
  value: readonly string[]
  onChange: (value: string[]) => void
  disabled?: boolean
  label?: string
}

/**
 * Multi-select tag picker. Controlled by tag names (without #): existing
 * household tags can be searched and toggled, and typing a new name creates
 * it inline as a draft selection — it is persisted by the transaction
 * mutation's tagNames, not by a separate write here.
 *
 * Inside the mobile transaction composer it renders as a chip in the
 * horizontal rail that opens the composer editor, mirroring MerchantPicker;
 * elsewhere it is an Astryx Tokenizer.
 */
export function TagPicker(props: TagPickerProps) {
  const { t } = useLingui()
  const composer = useComposer()
  if (!composer) return <TagTokenizer {...props} />
  const joined = props.value.map((name) => `#${name}`).join(' ')
  return (
    <>
      <Button
        type="button"
        label={joined ? t`Tags: ${joined}` : t`Tags`}
        variant={props.value.length ? 'secondary' : 'ghost'}
        isDisabled={props.disabled}
        aria-expanded={composer.editor === 'tags'}
        onClick={() => composer.setEditor('tags')}
      >
        <Text maxLines={1} className="max-w-40">
          {joined || t`Tags`}
        </Text>
      </Button>
      <ComposerEditor name="tags">
        <TagSearchList {...props} />
      </ComposerEditor>
    </>
  )
}

/** Loads the household's tag names once per mount; filters client-side. */
function useTagNames() {
  const environment = useRelayEnvironment()
  const cache = useRef<Promise<string[]> | null>(null)
  const load = useCallback((): Promise<string[]> => {
    cache.current ??= fetchQuery<tagPickerQuery>(
      environment,
      query,
      {},
      { fetchPolicy: 'network-only' },
    )
      .toPromise()
      .then((data) =>
        dedupeTagNames(
          (data?.household.tags.edges ?? []).flatMap((edge) =>
            edge?.node ? [edge.node.name] : [],
          ),
        ),
      )
      .catch((error: unknown) => {
        cache.current = null
        throw error
      })
    return cache.current
  }, [environment])
  return load
}

function TagTokenizer({ value, onChange, disabled, label }: TagPickerProps) {
  const { t } = useLingui()
  const load = useTagNames()
  const [loadError, setLoadError] = useState(false)
  const [queryText, setQueryText] = useState('')
  const [attemptedInvalid, setAttemptedInvalid] = useState(false)
  const knownNames = useRef<string[]>([])
  const source = useMemo<SearchSource<TagItem>>(() => {
    const search = async (input: string): Promise<TagItem[]> => {
      try {
        const names = await load()
        knownNames.current = names
        setLoadError(false)
        const needle = tagKey(input.trim().replace(/^#+/u, ''))
        return names
          .filter((name) => !needle || tagKey(name).includes(needle))
          .map(toItem)
      } catch {
        setLoadError(true)
        return []
      }
    }
    return {
      search,
      bootstrap: () => search(''),
      cancel: () => {},
    }
  }, [load])
  const invalidQuery =
    queryText.trim().replace(/^#+/u, '') !== '' &&
    normalizeTagName(queryText) === null
  const showError = invalidQuery || attemptedInvalid
  return (
    <Tokenizer<TagItem>
      label={label ?? t`Tags`}
      isOptional
      description={t`Group this under a project or trip, like #furnishing or #tokyo-trip.`}
      placeholder={t`Search or add tags`}
      searchSource={source}
      value={value.map(toItem)}
      hasCreate
      hasClear
      hasEntriesOnFocus
      minQueryLength={0}
      maxMenuItems={21}
      menu={typeaheadScrollMenu}
      width="100%"
      isDisabled={disabled}
      status={
        showError
          ? {
              type: 'error',
              message: t`Tags are one word: no spaces or extra #, up to 50 characters.`,
            }
          : undefined
      }
      emptySearchText={
        loadError
          ? t`Could not load tags. Type to retry.`
          : t`No matching tags. Press Enter to create one.`
      }
      onChangeQuery={(next) => {
        setQueryText(next)
        setAttemptedInvalid(false)
      }}
      onChange={(items) => {
        const names: string[] = []
        for (const item of items) {
          const normalized = normalizeTagName(item.name ?? item.label)
          if (!normalized) {
            setAttemptedInvalid(true)
            return
          }
          // Prefer the household's existing spelling over a typed variant.
          const existing = [...knownNames.current, ...value].find(
            (name) => tagKey(name) === tagKey(normalized),
          )
          names.push(existing ?? normalized)
        }
        setAttemptedInvalid(false)
        onChange(dedupeTagNames(names))
      }}
      renderToken={(item, onRemove) => (
        <Token label={`#${item.name}`} onRemove={onRemove} />
      )}
      renderItem={(item) => <Text maxLines={1}>{item.label}</Text>}
    />
  )
}

// The composer already owns the mobile editor surface. Keep choices in its
// scroll region, like merchant choices, instead of opening a nested popover.
// Unlike the merchant list, selecting toggles and stays open: tags are a set.
function TagSearchList({ value, onChange, disabled, label }: TagPickerProps) {
  const { t } = useLingui()
  const load = useTagNames()
  const [queryText, setQueryText] = useState('')
  const [existing, setExisting] = useState<string[]>([])
  const [loading, setLoading] = useState(true)
  const [loadError, setLoadError] = useState(false)
  const generation = useRef(0)
  const refresh = useCallback(async () => {
    const current = ++generation.current
    setLoading(true)
    try {
      const names = await load()
      if (current !== generation.current) return
      setExisting(names)
      setLoadError(false)
    } catch {
      if (current === generation.current) setLoadError(true)
    } finally {
      if (current === generation.current) setLoading(false)
    }
  }, [load])
  const mount = useCallback(() => {
    void refresh()
    return () => {
      generation.current++
    }
  }, [refresh])

  const selectedKeys = new Set(value.map(tagKey))
  const toggle = (name: string) => {
    onChange(
      selectedKeys.has(tagKey(name))
        ? value.filter((selected) => tagKey(selected) !== tagKey(name))
        : dedupeTagNames([...value, name]),
    )
  }
  const needle = tagKey(queryText.trim().replace(/^#+/u, ''))
  // Draft tags that do not exist yet still list alongside household tags.
  const all = dedupeTagNames([...value, ...existing])
  const matches = all.filter((name) => !needle || tagKey(name).includes(needle))
  const typed = normalizeTagName(queryText)
  const invalidQuery =
    queryText.trim().replace(/^#+/u, '') !== '' && typed === null
  const canCreate =
    typed !== null &&
    !all.some((name) => tagKey(name) === tagKey(typed)) &&
    !selectedKeys.has(tagKey(typed))
  const addTyped = () => {
    if (!typed) return
    const existingName = existing.find((name) => tagKey(name) === tagKey(typed))
    if (!selectedKeys.has(tagKey(typed)))
      onChange(dedupeTagNames([...value, existingName ?? typed]))
    setQueryText('')
  }

  return (
    <Stack ref={mount} gap={3} className={composerStyles['composer-choice']}>
      <Text type="label">{label ?? t`Tags`}</Text>
      <Text type="supporting" color="secondary">
        {t`Group this under a project or trip, like #furnishing or #tokyo-trip. A transaction can have several tags.`}
      </Text>
      {value.length > 0 && (
        <Stack direction="horizontal" gap={2} wrap="wrap">
          {value.map((name) => (
            <Token
              key={tagKey(name)}
              label={`#${name}`}
              isDisabled={disabled}
              onRemove={() => toggle(name)}
            />
          ))}
        </Stack>
      )}
      <TextInput
        label={t`Search tags`}
        isLabelHidden
        type="search"
        placeholder={t`Search or add tags`}
        value={queryText}
        isDisabled={disabled}
        isLoading={loading}
        hasClear
        autoComplete="off"
        autoCapitalize="off"
        hasAutoCorrect={false}
        status={
          invalidQuery
            ? {
                type: 'error',
                message: t`Tags are one word: no spaces or extra #, up to 50 characters.`,
              }
            : undefined
        }
        onChange={setQueryText}
        onEnter={addTyped}
      />
      <Stack
        className={composerStyles['composer-choice-results']}
        aria-busy={loading}
      >
        <Stack gap={2}>
          {canCreate && (
            <Card padding={0}>
              <Item
                density="spacious"
                label={t`Add #${typed}`}
                isDisabled={disabled}
                onClick={addTyped}
              />
            </Card>
          )}
          {matches.map((name) => (
            <Card key={tagKey(name)} padding={0}>
              <Item
                density="spacious"
                label={`#${name}`}
                isSelected={selectedKeys.has(tagKey(name))}
                isDisabled={disabled || loading}
                onClick={() => toggle(name)}
              />
            </Card>
          ))}
          {!loading && loadError && (
            <>
              <Text type="supporting" role="status">
                {t`Could not load tags.`}
              </Text>
              <Button
                label={t`Retry`}
                variant="secondary"
                onClick={() => void refresh()}
              />
            </>
          )}
          {!loading && !loadError && matches.length === 0 && !canCreate && (
            <Text type="supporting" role="status">
              {existing.length === 0 && !queryText.trim()
                ? t`No tags yet. Type a name above to create your first one.`
                : t`No matching tags.`}
            </Text>
          )}
        </Stack>
      </Stack>
    </Stack>
  )
}
