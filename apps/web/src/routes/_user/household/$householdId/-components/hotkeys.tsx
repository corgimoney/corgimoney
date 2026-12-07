import { useLogTransaction } from '@/hooks/use-log-transaction'
import { useHotkey } from '@tanstack/react-hotkeys'
import { useNavigate } from '@tanstack/react-router'
import { identity } from 'lodash-es'

const Hotkeys = () => {
  const navigate = useNavigate()
  const { open } = useLogTransaction()

  useHotkey(['N', 'E'], () => {
    open('expense')
  })

  useHotkey(['N', 'I'], () => {
    open('income')
  })

  useHotkey(['N', 'T'], () => {
    open('transfer')
  })

  useHotkey(['N', 'B'], () => {
    open('buy')
  })

  useHotkey(['N', 'S'], () => {
    open('sell')
  })

  useHotkey(['N', 'M'], () => {
    open('move')
  })

  useHotkey(['G', 'H'], () => {
    navigate({
      from: '/household/$householdId',
      to: '/household/$householdId/home',
      search: (prev) => ({ ...prev, filters: undefined }),
    })
  })

  useHotkey(['G', 'T'], () => {
    navigate({
      from: '/household/$householdId',
      to: '/household/$householdId/transactions',
      search: (prev) => ({
        ...prev,
        start: undefined,
        end: undefined,
        filters: undefined,
      }),
    })
  })

  useHotkey(['G', 'A'], () => {
    navigate({
      from: '/household/$householdId',
      to: '/household/$householdId/accounts',
      search: identity,
    })
  })

  useHotkey(['G', 'C'], () => {
    navigate({
      from: '/household/$householdId',
      to: '/household/$householdId/categories',
      search: identity,
    })
  })

  useHotkey(['G', 'I'], () => {
    navigate({
      from: '/household/$householdId',
      to: '/household/$householdId/investments',
      search: identity,
    })
  })

  useHotkey(['G', 'S'], () => {
    navigate({
      from: '/household/$householdId',
      to: '/household/$householdId/subscriptions',
      search: identity,
    })
  })

  useHotkey(['G', ','], () => {
    navigate({
      from: '/household/$householdId',
      to: '/household/$householdId/settings/general',
      search: identity,
    })
  })

  return null
}

export default Hotkeys
