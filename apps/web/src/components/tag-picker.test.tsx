// @vitest-environment jsdom
import '@/test/browser-setup'
import {
  cleanup,
  fireEvent,
  render,
  screen,
  waitFor,
} from '@testing-library/react'
import { afterEach, expect, it, vi } from 'vitest'
import { useState } from 'react'
import { TagPicker } from './tag-picker'
import { dedupeTagNames, normalizeTagName } from '@/lib/tags'
import { ComposerContext } from './transaction-composer/context'

const relay = vi.hoisted(() => ({ load: vi.fn(), environment: {} }))
vi.mock('react-relay', () => ({
  graphql: () => ({}),
  useRelayEnvironment: () => relay.environment,
  fetchQuery: () => ({ toPromise: () => relay.load() }),
}))
const onChange = vi.fn()
const existing = {
  household: {
    tags: {
      edges: [
        { node: { id: '1', name: 'furnishing' } },
        { node: { id: '2', name: 'tokyo-trip' } },
      ],
    },
  },
}
function ComposerHarness({ initial = [] }: { initial?: string[] }) {
  const [editor, setEditor] = useState<string | null>(null)
  const [target, setTarget] = useState<HTMLElement | null>(null)
  const [value, setValue] = useState<string[]>(initial)
  return (
    <ComposerContext.Provider
      value={{
        editor,
        setEditor,
        target,
        keypadTarget: null,
        activeAmount: '',
        setActiveAmount: () => {},
        dateField: null,
        chooseCategory: () => {},
        compactCategories: true,
      }}
    >
      <TagPicker
        value={value}
        onChange={(next) => {
          setValue(next)
          onChange(next)
        }}
      />
      <section ref={setTarget} aria-label="Editor" />
    </ComposerContext.Provider>
  )
}
function DesktopHarness({ initial = [] }: { initial?: string[] }) {
  const [value, setValue] = useState<string[]>(initial)
  return (
    <TagPicker
      value={value}
      onChange={(next) => {
        setValue(next)
        onChange(next)
      }}
    />
  )
}
afterEach(() => {
  cleanup()
  vi.resetAllMocks()
})

it('normalizes and validates tag names', () => {
  expect(normalizeTagName('#furnishing')).toBe('furnishing')
  expect(normalizeTagName('  ##tokyo-trip ')).toBe('tokyo-trip')
  expect(normalizeTagName('tokyo trip')).toBeNull()
  expect(normalizeTagName('tokyo#trip')).toBeNull()
  expect(normalizeTagName('#')).toBeNull()
  expect(normalizeTagName('a'.repeat(51))).toBeNull()
  expect(normalizeTagName('a'.repeat(50))).toBe('a'.repeat(50))
  expect(dedupeTagNames(['Home', 'home', 'trip'])).toEqual(['Home', 'trip'])
})

it('toggles several existing tags in the composer editor without closing it', async () => {
  relay.load.mockResolvedValue(existing)
  render(<ComposerHarness />)
  fireEvent.click(screen.getByRole('button', { name: 'Tags' }))
  fireEvent.click(await screen.findByRole('button', { name: '#furnishing' }))
  expect(onChange).toHaveBeenLastCalledWith(['furnishing'])
  fireEvent.click(screen.getByRole('button', { name: '#tokyo-trip' }))
  expect(onChange).toHaveBeenLastCalledWith(['furnishing', 'tokyo-trip'])
  // Editor stays open for multi-select; chip label lists both tags.
  expect(screen.getByRole('searchbox', { name: 'Search tags' })).toBeTruthy()
  expect(
    screen.getByRole('button', { name: 'Tags: #furnishing #tokyo-trip' }),
  ).toBeTruthy()
  fireEvent.click(screen.getByRole('button', { name: '#furnishing' }))
  expect(onChange).toHaveBeenLastCalledWith(['tokyo-trip'])
})

it('creates a new tag inline and rejects invalid names with an inline error', async () => {
  relay.load.mockResolvedValue(existing)
  render(<ComposerHarness />)
  fireEvent.click(screen.getByRole('button', { name: 'Tags' }))
  const search = await screen.findByRole('searchbox', { name: 'Search tags' })
  fireEvent.change(search, { target: { value: 'tokyo trip' } })
  expect(
    await screen.findByText(/Tags are one word: no spaces or extra #/),
  ).toBeTruthy()
  expect(screen.queryByRole('button', { name: /Add #/ })).toBeNull()
  fireEvent.change(search, { target: { value: '#kitchen-reno' } })
  fireEvent.click(
    await screen.findByRole('button', { name: 'Add #kitchen-reno' }),
  )
  expect(onChange).toHaveBeenLastCalledWith(['kitchen-reno'])
})

it('shows the empty state when the household has no tags', async () => {
  relay.load.mockResolvedValue({ household: { tags: { edges: [] } } })
  render(<ComposerHarness />)
  fireEvent.click(screen.getByRole('button', { name: 'Tags' }))
  expect(
    await screen.findByText(/No tags yet\. Type a name above/),
  ).toBeTruthy()
})

it('removes a selected tag from its token', async () => {
  relay.load.mockResolvedValue(existing)
  render(<ComposerHarness initial={['furnishing']} />)
  fireEvent.click(screen.getByRole('button', { name: 'Tags: #furnishing' }))
  await screen.findByRole('button', { name: '#tokyo-trip' })
  fireEvent.click(screen.getByRole('button', { name: /Remove #furnishing/ }))
  expect(onChange).toHaveBeenLastCalledWith([])
})

it('selects multiple tags in the desktop tokenizer', async () => {
  relay.load.mockResolvedValue(existing)
  render(<DesktopHarness />)
  const input = screen.getByRole('combobox', { name: /Tags/ })
  fireEvent.focus(input)
  fireEvent.change(input, { target: { value: 'furn' } })
  fireEvent.click(await screen.findByRole('option', { name: '#furnishing' }))
  await waitFor(() => expect(onChange).toHaveBeenLastCalledWith(['furnishing']))
  fireEvent.change(input, { target: { value: 'tokyo' } })
  fireEvent.click(await screen.findByRole('option', { name: '#tokyo-trip' }))
  await waitFor(() =>
    expect(onChange).toHaveBeenLastCalledWith(['furnishing', 'tokyo-trip']),
  )
})
