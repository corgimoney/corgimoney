// @vitest-environment jsdom
import { render, screen, waitFor } from '@testing-library/react'
import { expect, it } from 'vitest'
import { CategoryIcon } from './category-icon'

// Regression test: this deliberately does not mock lucide-react/dynamic.
// The mocked category-glyph test kept passing when lucide-react 1.x
// dropped the runtime __iconNode export, so every category rendered the
// same expense fallback icon in production.
it('renders distinct real icons for different categories', async () => {
  render(
    <>
      <span data-testid="restaurant">
        <CategoryIcon type="expense" icon="soup" />
      </span>
      <span data-testid="grocery">
        <CategoryIcon type="expense" icon="apple" />
      </span>
      <span data-testid="transportation">
        <CategoryIcon type="expense" icon="car" />
      </span>
    </>,
  )

  const iconMarkup = (testId: string) =>
    screen.getByTestId(testId).querySelector('svg')?.innerHTML

  await waitFor(() => {
    const icons = [
      iconMarkup('restaurant'),
      iconMarkup('grocery'),
      iconMarkup('transportation'),
    ]
    expect(icons.every(Boolean)).toBe(true)
    expect(new Set(icons).size).toBe(3)
  })
})
