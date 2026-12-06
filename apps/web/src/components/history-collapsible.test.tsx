// @vitest-environment jsdom
import '@/test/browser-setup'
import { cleanup, fireEvent, render, screen } from '@testing-library/react'
import { afterEach, expect, it, vi } from 'vitest'
import { HistoryCollapsible } from './history-collapsible'

vi.mock('@/hooks/use-history-state', async () => {
  const { useState } = await import('react')
  return {
    useHistoryState: (_key: string, initial: boolean) => useState(initial),
  }
})
afterEach(() => {
  cleanup()
  vi.restoreAllMocks()
})

function fixture({ sticky = true, groupTop = -200 } = {}) {
  const { container } = render(
    <div style={{ overflowY: 'auto' }}>
      <HistoryCollapsible historyId="today" trigger="Today">
        <p>Today's transactions</p>
      </HistoryCollapsible>
      <HistoryCollapsible historyId="yesterday" trigger="Yesterday">
        <p>Yesterday's transactions</p>
      </HistoryCollapsible>
    </div>,
  )
  const scrollport = container.firstElementChild as HTMLElement
  const trigger = screen.getByRole('button', { name: 'Today' })
  const group = trigger.parentElement!
  trigger.style.position = sticky ? 'sticky' : 'static'
  scrollport.scrollTop = 600
  vi.spyOn(group, 'getBoundingClientRect').mockReturnValue(
    new DOMRect(0, groupTop, 300, 800),
  )
  vi.spyOn(trigger, 'getBoundingClientRect').mockReturnValue(
    new DOMRect(0, 100, 300, 48),
  )
  return { scrollport, trigger }
}

it('keeps a pinned day at the top when its offscreen rows collapse', () => {
  const { scrollport, trigger } = fixture()
  fireEvent.click(trigger)
  expect(trigger.getAttribute('aria-expanded')).toBe('false')
  expect(scrollport.scrollTop).toBe(300)
  expect(
    screen
      .getByRole('button', { name: 'Yesterday' })
      .getAttribute('aria-expanded'),
  ).toBe('true')
  fireEvent.click(trigger)
  expect(trigger.getAttribute('aria-expanded')).toBe('true')
  expect(scrollport.scrollTop).toBe(300)
})

it('preserves the offset when the day header has not become pinned', () => {
  const { scrollport, trigger } = fixture({ groupTop: 100 })
  fireEvent.click(trigger)
  expect(scrollport.scrollTop).toBe(600)
})

it('does not scroll ordinary collapsibles', () => {
  const { scrollport, trigger } = fixture({ sticky: false })
  fireEvent.click(trigger)
  expect(scrollport.scrollTop).toBe(600)
})
