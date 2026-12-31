import { describe, expect, it } from 'vitest'
import { formatExactCurrency } from './exact-currency'

describe('formatExactCurrency', () => {
  it('keeps every stored decimal instead of rounding to cents', () => {
    // 28914.68 / 511 shares: a repeating decimal stored at full precision
    expect(formatExactCurrency('56.584500978473581213', 'CAD', 'en-CA')).toBe(
      '$56.584500978473581213',
    )
  })

  it('trims trailing zeros but keeps at least two decimals', () => {
    expect(formatExactCurrency('56.5800', 'CAD', 'en-CA')).toBe('$56.58')
    expect(formatExactCurrency('56.5', 'CAD', 'en-CA')).toBe('$56.50')
    expect(formatExactCurrency('56', 'CAD', 'en-CA')).toBe('$56.00')
    expect(formatExactCurrency('0.00010', 'CAD', 'en-CA')).toBe('$0.0001')
  })

  it('groups thousands and handles sign and zero', () => {
    expect(formatExactCurrency('1234567.891', 'CAD', 'en-CA')).toBe(
      '$1,234,567.891',
    )
    expect(formatExactCurrency('-0.125', 'CAD', 'en-CA')).toBe('-$0.125')
    expect(formatExactCurrency('-0.00', 'CAD', 'en-CA')).toBe('$0.00')
  })

  it('passes through non-decimal values unchanged', () => {
    expect(formatExactCurrency('—', 'CAD', 'en-CA')).toBe('—')
  })
})
