/**
 * Format a decimal string as currency without going through a float, so
 * every stored decimal survives (e.g. an average cost of
 * "56.5845009784735812" stays exactly that). Trailing zeros are trimmed,
 * but at least two fraction digits are kept so it still reads as money.
 */
export function formatExactCurrency(
  value: string,
  currencyCode: string,
  locale: string,
): string {
  const match = /^(-?)(\d+)(?:\.(\d+))?$/.exec(value.trim())
  if (!match) return value

  const [, sign, integerDigits, fractionDigits = ''] = match
  const fraction = fractionDigits.replace(/0+$/, '').padEnd(2, '0')
  const isZero = /^0+$/.test(integerDigits) && /^0*$/.test(fractionDigits)

  const parts = Intl.NumberFormat(locale, {
    style: 'currency',
    currency: currencyCode,
    minimumFractionDigits: 0,
    maximumFractionDigits: 0,
  }).formatToParts(BigInt(integerDigits))

  const decimalSeparator =
    Intl.NumberFormat(locale)
      .formatToParts(1.1)
      .find((part) => part.type === 'decimal')?.value ?? '.'

  let result = sign && !isZero ? '-' : ''
  let insertedFraction = false
  for (let i = 0; i < parts.length; i++) {
    result += parts[i].value
    const next = parts[i + 1]
    if (
      !insertedFraction &&
      (parts[i].type === 'integer' || parts[i].type === 'group') &&
      next?.type !== 'integer' &&
      next?.type !== 'group'
    ) {
      result += decimalSeparator + fraction
      insertedFraction = true
    }
  }
  return result
}
