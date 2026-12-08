import styles from './grouped-search-typeahead.module.css'
import { useRef, useState, type ReactNode } from 'react'
import { useLingui } from '@lingui/react/macro'
import { Stack } from '@astryxdesign/core/Stack'
import { ScrollableArea } from '@astryxdesign/core/ScrollableArea'
import { Text } from '@astryxdesign/core/Text'
import { TextInput } from '@astryxdesign/core/TextInput'
import { Collapsible } from '@astryxdesign/core/Collapsible'
import { focusGroupedChoice } from './grouped-choice-navigation'
import { List, ListItem } from '@astryxdesign/core/List'

export function GroupedSearchChoices<T>({
  items,
  value,
  getKey,
  getLabel,
  getGroupLabel,
  getSearchText,
  renderOption,
  onChange,
  label,
  disabled,
  emptyText,
}: {
  items: readonly T[]
  value?: T | null
  getKey: (item: T) => string
  getLabel: (item: T) => string
  getGroupLabel: (item: T) => string
  getSearchText?: (item: T) => string
  renderOption?: (item: T) => ReactNode
  onChange: (item: T) => void
  label: string
  disabled?: boolean
  emptyText?: ReactNode
}) {
  const { t } = useLingui()
  const [query, setQuery] = useState('')
  const choices = useRef<HTMLDivElement>(null)
  const needle = query.trim().toLocaleLowerCase()
  const groups = new Map<string, T[]>()
  for (const item of items) {
    const group = getGroupLabel(item)
    if (
      !`${getLabel(item)} ${group} ${getSearchText?.(item) ?? ''}`
        .toLocaleLowerCase()
        .includes(needle)
    )
      continue
    groups.set(group, [...(groups.get(group) ?? []), item])
  }
  return (
    <Stack gap={3} className="min-w-0">
      <TextInput
        label={t`Search ${label.toLowerCase()}`}
        placeholder={t`Search ${label.toLowerCase()}`}
        isLabelHidden
        hasAutoFocus
        hasClear
        value={query}
        onChange={setQuery}
        onKeyDown={(event) => {
          if (event.nativeEvent.isComposing) return
          if (
            (event.key === 'ArrowDown' || event.key === 'ArrowUp') &&
            focusGroupedChoice(choices.current, event.key, null)
          ) {
            event.preventDefault()
            event.stopPropagation()
          }
        }}
        isDisabled={disabled}
        width="100%"
      />
      <ScrollableArea
        ref={choices}
        label={t`${label} choices`}
        padding={2}
        className={`${styles.choices} max-h-80 scroll-p-2`}
        onKeyDownCapture={(event) => {
          if (
            !event.nativeEvent.isComposing &&
            focusGroupedChoice(event.currentTarget, event.key, event.target)
          ) {
            event.preventDefault()
            event.stopPropagation()
          }
        }}
      >
        <Stack gap={3}>
          {[...groups].map(([group, entries]) => (
            <Collapsible
              chevronPosition="start"
              key={`${needle}:${group}`}
              trigger={
                <Stack paddingBlock={2}>
                  <Text type="label" color="secondary">
                    {group}
                  </Text>
                </Stack>
              }
              defaultIsOpen
              isDisabled={disabled}
            >
              <List density="spacious" className="overflow-visible!">
                {entries.map((item) => (
                  <ListItem
                    key={getKey(item)}
                    label={renderOption?.(item) ?? getLabel(item)}
                    isSelected={value != null && getKey(value) === getKey(item)}
                    isDisabled={disabled}
                    onClick={() => onChange(item)}
                  />
                ))}
              </List>
            </Collapsible>
          ))}
          {!groups.size && (
            <Text type="supporting">
              {emptyText ?? t`No matching options.`}
            </Text>
          )}
        </Stack>
      </ScrollableArea>
    </Stack>
  )
}
