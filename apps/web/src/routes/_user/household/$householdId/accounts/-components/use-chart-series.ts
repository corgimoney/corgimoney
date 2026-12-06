import { useLingui } from '@lingui/react/macro'
export type ChartScope = {
  accountId?: string
  investmentId?: string
  accountType?: string
}
export type SeriesKey =
  | 'netWorth'
  | 'liquidity'
  | 'investment'
  | 'property'
  | 'receivable'
  | 'liability'
  | 'asset'
  | 'gain'
  | 'gainPercent'

export function useChartSeries({
  accountId,
  investmentId,
  accountType,
}: ChartScope) {
  const { t } = useLingui()
  const chartConfig = {
    netWorth: {
      label: investmentId
        ? t`Market value`
        : accountId
          ? t`Account value`
          : t`Net Worth`,
      color: 'var(--chart-net-worth)',
    },
    asset: { label: t`Asset`, color: 'var(--chart-asset)' },
    liquidity: {
      label: investmentId ? t`Cost Basis` : accountId ? t`Cash` : t`Liquidity`,
      color: 'var(--chart-liquidity)',
    },
    investment: {
      label: t`Investment`,
      color: 'var(--chart-investment)',
    },
    gain: { label: t`Unrealized return`, color: 'var(--chart-investment)' },
    gainPercent: { label: t`Unrealized return %`, color: 'var(--chart-asset)' },
    property: { label: t`Property`, color: 'var(--chart-property)' },
    receivable: { label: t`Receivable`, color: 'var(--chart-receivable)' },
    liability: { label: t`Liability`, color: 'var(--chart-liability)' },
  }

  const keys: SeriesKey[] = investmentId
    ? ['netWorth', 'liquidity', 'gain', 'gainPercent']
    : accountId
      ? accountType === 'investment'
        ? ['netWorth', 'liquidity', 'investment', 'gain', 'gainPercent']
        : ['netWorth']
      : [
          'netWorth',
          'asset',
          'liquidity',
          'investment',
          'property',
          'receivable',
          'liability',
        ]

  return {
    chartConfig,
    series: keys.map((key) => ({ key, ...chartConfig[key] })),
  }
}
