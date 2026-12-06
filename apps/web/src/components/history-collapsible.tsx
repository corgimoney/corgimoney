import { Collapsible } from '@astryxdesign/core/Collapsible'
import { useRef, type ComponentProps } from 'react'
import { flushSync } from 'react-dom'
import { useHistoryState } from '@/hooks/use-history-state'

export function HistoryCollapsible({
  historyId,
  defaultIsOpen = true,
  ...props
}: Omit<
  ComponentProps<typeof Collapsible>,
  'isOpen' | 'onOpenChange' | 'ref'
> & {
  historyId: string
}) {
  const [isOpen, setIsOpen] = useHistoryState(
    `group:${historyId}`,
    defaultIsOpen,
  )
  const rootRef = useRef<HTMLDivElement>(null)
  function onOpenChange(nextIsOpen: boolean) {
    const root = rootRef.current
    const trigger = root?.querySelector<HTMLElement>(
      ':scope > .astryx-collapsible-trigger',
    )
    if (
      !nextIsOpen &&
      root &&
      trigger &&
      getComputedStyle(trigger).position === 'sticky'
    ) {
      let scrollport = root.parentElement
      while (
        scrollport &&
        !/(auto|scroll)/.test(getComputedStyle(scrollport).overflowY)
      ) {
        scrollport = scrollport.parentElement
      }
      if (scrollport) {
        // A pinned trigger can be far below its group's natural start. Bring
        // that start to the trigger's current position as the rows disappear.
        const top =
          scrollport.scrollTop +
          Math.min(
            0,
            root.getBoundingClientRect().top -
              trigger.getBoundingClientRect().top,
          )
        // Commit before correcting scroll so browser clamping/anchoring during
        // the collapse cannot leave the reader among unrelated older rows.
        flushSync(() => setIsOpen(nextIsOpen))
        scrollport.scrollTop = top
        return
      }
    }
    setIsOpen(nextIsOpen)
  }
  return (
    <Collapsible
      {...props}
      ref={rootRef}
      isOpen={isOpen}
      onOpenChange={onOpenChange}
    />
  )
}
