// @vitest-environment jsdom
import { act, render, screen, waitFor } from '@testing-library/react'
import { expect, it, vi } from 'vitest'
import { CategoryGlyph } from './category-glyph'

const { loadIcon, loadBrokenIcon } = vi.hoisted(() => ({
  loadIcon: vi.fn(async () => ({
    __iconData: {
      name: 'wallet',
      size: 24,
      node: [['path', { d: 'M0 0L1 1', key: 'test' }]],
    },
  })),
  loadBrokenIcon: vi.fn(async () => ({})),
}))
vi.mock('lucide-react/dynamic', () => ({
  dynamicIconImports: { wallet: loadIcon, broken: loadBrokenIcon },
}))

it('immediately renders a cached icon on remount', async () => {
  const first = render(
    <CategoryGlyph name="wallet" fallback={<span>Loading icon</span>} />,
  )
  await act(async () => {
    await Promise.resolve()
  })
  await waitFor(() =>
    expect(first.container.querySelector('svg')).not.toBeNull(),
  )
  first.unmount()
  const second = render(
    <CategoryGlyph name="wallet" fallback={<span>Loading icon</span>} />,
  )
  expect(second.container.querySelector('svg')).not.toBeNull()
  expect(screen.queryByText('Loading icon')).toBeNull()
  expect(loadIcon).toHaveBeenCalledTimes(1)
  second.unmount()
})

it('keeps the fallback and retries when the module has no icon data', async () => {
  const first = render(
    <CategoryGlyph
      name={'broken' as 'wallet'}
      fallback={<span>Default icon</span>}
    />,
  )
  await act(async () => {
    await Promise.resolve()
  })
  expect(screen.getByText('Default icon')).toBeTruthy()
  first.unmount()

  const second = render(
    <CategoryGlyph
      name={'broken' as 'wallet'}
      fallback={<span>Default icon</span>}
    />,
  )
  await act(async () => {
    await Promise.resolve()
  })
  expect(screen.getByText('Default icon')).toBeTruthy()
  // A failed resolve must not be cached as if it succeeded.
  expect(loadBrokenIcon).toHaveBeenCalledTimes(2)
  second.unmount()
})

it('keeps the fallback for an unknown icon name', async () => {
  const view = render(
    <CategoryGlyph
      name={'not-an-icon' as 'wallet'}
      fallback={<span>Default icon</span>}
    />,
  )
  await act(async () => {
    await Promise.resolve()
  })
  expect(screen.getByText('Default icon')).toBeTruthy()
  view.unmount()
})
