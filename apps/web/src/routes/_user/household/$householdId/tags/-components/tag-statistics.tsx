import { useLingui } from '@lingui/react/macro'
import { Grid } from '@astryxdesign/core/Grid'
import { Stack } from '@astryxdesign/core/Stack'
import { Text } from '@astryxdesign/core/Text'
import { useCurrency } from '@/hooks/use-currency'

type Summary = { total: string; transactionCount: number; average: string }

/**
 * Headline is lifetime total spent — what the project or trip has cost so
 * far — with the selected period alongside, mirroring merchant statistics.
 */
export function TagStatistics({
  lifetime,
  period,
  currencyCode,
}: {
  lifetime: Summary
  period: { total: string }
  currencyCode: string
}) {
  const { t, i18n } = useLingui()
  const { formatCurrencyWithPrivacyMode } = useCurrency()
  const money = (value: string) =>
    formatCurrencyWithPrivacyMode({ value, currencyCode })
  const statistics = [
    { label: t`Total spent`, value: money(lifetime.total) },
    { label: t`Transactions`, value: i18n.number(lifetime.transactionCount) },
    { label: t`Average transaction`, value: money(lifetime.average) },
    { label: t`Spent this period`, value: money(period.total) },
  ]
  return (
    <Grid columns={{ minWidth: 120, max: 4 }} gap={6}>
      {statistics.map((stat) => (
        <Stack key={stat.label} gap={1} className="min-w-0">
          <Text type="supporting" color="secondary">
            {stat.label}
          </Text>
          <Text
            type="large"
            weight="semibold"
            hasTabularNumbers
            wordBreak="break-word"
          >
            {stat.value}
          </Text>
        </Stack>
      ))}
    </Grid>
  )
}
