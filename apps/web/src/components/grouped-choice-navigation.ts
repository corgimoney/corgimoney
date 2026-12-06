// A grouped picker is one keyboard sequence, including disclosure headings.
// Use their ARIA relationships so collapsed choices never receive focus.
export function focusGroupedChoice(
  root: HTMLElement | null,
  key: string,
  current: EventTarget | null,
) {
  if (!root) return false
  const buttons = Array.from(root.querySelectorAll<HTMLButtonElement>('button'))
  const collapsed = buttons
    .filter((button) => button.getAttribute('aria-expanded') === 'false')
    .map((button) => {
      const id = button.getAttribute('aria-controls')
      return id ? root.ownerDocument.getElementById(id) : null
    })
  const rows = buttons.filter(
    (button) =>
      !button.disabled &&
      button.getAttribute('aria-disabled') !== 'true' &&
      !button.closest('[hidden], [inert]') &&
      !collapsed.some((panel) => panel?.contains(button)),
  )
  if (!rows.length) return false
  const index = rows.findIndex((row) => row === current)
  const next =
    key === 'Home'
      ? 0
      : key === 'End'
        ? rows.length - 1
        : key === 'ArrowDown'
          ? (index + 1) % rows.length
          : key === 'ArrowUp'
            ? (index < 0 ? rows.length - 1 : index - 1 + rows.length) %
              rows.length
            : -1
  if (next < 0) return false
  rows[next].focus()
  // ListItem paints focus on the row around its inner button. Scroll that
  // whole surface into the padded viewport so its outline stays visible.
  const surface =
    rows[next].closest<HTMLElement>('.astryx-list-item') ?? rows[next]
  surface.scrollIntoView?.({ block: 'nearest' })
  return true
}
