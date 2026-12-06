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
import { GroupedSearchTypeahead } from './grouped-search-typeahead'

const items = [
  { id: 'checking', label: 'Checking', group: 'Liquidity' },
  { id: 'savings', label: 'Savings', group: 'Liquidity' },
  { id: 'credit', label: 'Credit card', group: 'Liability' },
]
afterEach(cleanup)
function mount() {
  const onChange = vi.fn()
  render(
    <GroupedSearchTypeahead
      items={items}
      getKey={(x) => x.id}
      getLabel={(x) => x.label}
      getGroupLabel={(x) => x.group}
      label="Account"
      onChange={onChange}
    />,
  )
  return onChange
}
it('cycles through group headings and account rows in both directions', async () => {
  mount()
  const input = screen.getByRole('combobox', { name: 'Account' })
  fireEvent.focus(input)
  fireEvent.keyDown(input, { key: 'ArrowDown' })
  const liquidity = await screen.findByRole('button', { name: 'Liquidity' })
  await waitFor(() => expect(document.activeElement).toBe(liquidity))
  for (const name of [
    'Checking',
    'Savings',
    'Liability',
    'Credit card',
    'Liquidity',
  ]) {
    fireEvent.keyDown(document.activeElement!, { key: 'ArrowDown' })
    expect(document.activeElement).toBe(screen.getByRole('button', { name }))
  }
  fireEvent.keyDown(liquidity, { key: 'ArrowUp' })
  expect(document.activeElement).toBe(
    screen.getByRole('button', { name: 'Credit card' }),
  )
})
it('skips collapsed choices and keeps the disclosure heading in the cycle', async () => {
  mount()
  fireEvent.focus(screen.getByRole('combobox', { name: 'Account' }))
  const liquidity = await screen.findByRole('button', { name: 'Liquidity' })
  fireEvent.click(liquidity)
  fireEvent.keyDown(liquidity, { key: 'ArrowDown' })
  expect(document.activeElement).toBe(
    screen.getByRole('button', { name: 'Liability' }),
  )
  fireEvent.keyDown(document.activeElement!, { key: 'ArrowUp' })
  expect(document.activeElement).toBe(liquidity)
  fireEvent.click(liquidity)
  fireEvent.keyDown(liquidity, { key: 'ArrowDown' })
  expect(document.activeElement).toBe(
    screen.getByRole('button', { name: 'Checking' }),
  )
})
it('navigates filtered results, selects a row, and returns Escape to the input', async () => {
  const onChange = mount()
  const input = screen.getByRole('combobox', { name: 'Account' })
  fireEvent.change(input, { target: { value: 'credit' } })
  fireEvent.keyDown(input, { key: 'ArrowUp' })
  const credit = await screen.findByRole('button', { name: 'Credit card' })
  await waitFor(() => expect(document.activeElement).toBe(credit))
  fireEvent.keyDown(credit, { key: 'Home' })
  expect(document.activeElement).toBe(
    screen.getByRole('button', { name: 'Liability' }),
  )
  fireEvent.keyDown(document.activeElement!, { key: 'End' })
  expect(document.activeElement).toBe(credit)
  fireEvent.click(credit)
  expect(onChange).toHaveBeenCalledWith(items[2])
  fireEvent.keyDown(input, { key: 'ArrowDown' })
  await waitFor(() =>
    expect(document.activeElement).toBe(
      screen.getByRole('button', { name: 'Liquidity' }),
    ),
  )
  fireEvent.keyDown(document.activeElement!, { key: 'Escape' })
  expect(document.activeElement).toBe(input)
  expect(input.getAttribute('aria-expanded')).toBe('false')
})
