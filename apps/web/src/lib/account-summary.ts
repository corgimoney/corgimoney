import Decimal from 'decimal.js'

const Money = Decimal.clone({ precision: 60 })
type Account = {
  type: string
  value: string
  householdCurrency: { code: string }
}
type Holding = {
  amount: string
  value: string
  costBasis: string | null | undefined
  householdCurrency: { code: string }
}
type Rate = {
  rate: string
  fromCurrency: { code: string }
  toCurrency: { code: string }
}

export function accountSummary(
  accounts: readonly Account[],
  holdings: readonly Holding[],
  rates: readonly Rate[],
  displayCurrency: string,
) {
  const convert = (value: string, code: string) => {
    if (code === displayCurrency) return new Money(value)
    const rate = rates.find(
      (r) =>
        r.fromCurrency.code === code && r.toCurrency.code === displayCurrency,
    )
    return rate ? new Money(value).mul(rate.rate) : null
  }
  const sumAccounts = (liability: boolean) => {
    let total = new Money(0)
    for (const account of accounts) {
      if ((account.type === 'liability') !== liability) continue
      const value = convert(account.value, account.householdCurrency.code)
      if (value === null) return null
      total = total.add(value)
    }
    return total
  }
  const assets = sumAccounts(false)
  const liabilities = sumAccounts(true)
  let investment: Decimal | null = new Money(0)
  let basis: Decimal | null = new Money(0)
  for (const holding of holdings) {
    if (new Money(holding.amount).isZero()) continue
    const value = convert(holding.value, holding.householdCurrency.code)
    const cost =
      holding.costBasis == null
        ? null
        : convert(holding.costBasis, holding.householdCurrency.code)
    investment =
      investment !== null && value !== null ? investment.add(value) : null
    basis = basis !== null && cost !== null ? basis.add(cost) : null
  }
  const gain =
    investment !== null && basis !== null ? investment.sub(basis) : null
  return {
    netWorth:
      assets !== null && liabilities !== null ? assets.add(liabilities) : null,
    assets,
    liabilities,
    investment,
    gain,
    percent: gain !== null && basis?.gt(0) ? gain.div(basis).mul(100) : null,
  }
}
