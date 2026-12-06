import { describe, expect, it } from 'vitest'
import { accountSummary } from './account-summary'

const account = (type: string, value: string, code = 'CAD') => ({
  type,
  value,
  householdCurrency: { code },
})
const holding = (
  value: string,
  costBasis: string | null,
  code = 'CAD',
  amount = '1',
) => ({
  value,
  costBasis,
  amount,
  householdCurrency: { code },
})
const rates = [
  { rate: '1.4', fromCurrency: { code: 'USD' }, toCurrency: { code: 'CAD' } },
]

describe('account summary', () => {
  it('weights returns by converted cost basis and excludes account cash', () => {
    const result = accountSummary(
      [
        account('liquidity', '500'),
        account('investment', '1200'),
        account('liability', '-100'),
      ],
      [holding('30', '20', 'USD'), holding('90', '100')],
      rates,
      'CAD',
    )
    expect(result.assets?.toFixed()).toBe('1700')
    expect(result.liabilities?.toFixed()).toBe('-100')
    expect(result.netWorth?.toFixed()).toBe('1600')
    expect(result.investment?.toFixed()).toBe('132')
    expect(result.gain?.toFixed()).toBe('4')
    expect(result.percent?.toFixed()).toBe('3.125')
  })
  it('preserves fractional amounts until final display rounding', () => {
    const result = accountSummary(
      [],
      [holding('0.019', '0.005'), holding('0.019', '0.005')],
      [],
      'CAD',
    )
    expect(result.investment?.toFixed()).toBe('0.038')
    expect(result.gain?.toFixed()).toBe('0.028')
    expect(result.percent?.toFixed()).toBe('280')
  })
  it('uses every account rather than a paginated list of the first 50', () => {
    const result = accountSummary(
      Array.from({ length: 65 }, () => account('liquidity', '10')),
      [],
      [],
      'CAD',
    )
    expect(result.netWorth?.toFixed()).toBe('650')
  })
  it('keeps value visible but returns unavailable when any active cost is unconfirmed', () => {
    const result = accountSummary(
      [],
      [holding('100', '50'), holding('20', null)],
      [],
      'CAD',
    )
    expect(result.investment?.toFixed()).toBe('120')
    expect(result.gain).toBeNull()
    expect(result.percent).toBeNull()
  })
  it('never presents partial totals when an exchange rate is missing', () => {
    const result = accountSummary(
      [account('investment', '100', 'USD')],
      [holding('100', '50', 'USD')],
      [],
      'CAD',
    )
    expect(result.netWorth).toBeNull()
    expect(result.investment).toBeNull()
    expect(result.gain).toBeNull()
  })
  it('handles zero holdings, zero cost, and losses without invented percentages', () => {
    const empty = accountSummary(
      [],
      [holding('0', null, 'CAD', '0')],
      [],
      'CAD',
    )
    expect(empty.gain?.toFixed()).toBe('0')
    expect(empty.percent).toBeNull()
    const free = accountSummary([], [holding('100', '0')], [], 'CAD')
    expect(free.gain?.toFixed()).toBe('100')
    expect(free.percent).toBeNull()
    const loss = accountSummary([], [holding('80', '100')], [], 'CAD')
    expect(loss.percent?.toFixed()).toBe('-20')
  })
})
