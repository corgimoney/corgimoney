import styles from './accounts-summary.module.css'
import { Card } from '@astryxdesign/core/Card'
import { Carousel } from '@astryxdesign/core/Carousel'
import { Grid } from '@astryxdesign/core/Grid'
import { HStack, VStack } from '@astryxdesign/core/Layout'
import { Text } from '@astryxdesign/core/Text'
import { useLingui } from '@lingui/react/macro'
import { graphql, useFragment } from 'react-relay'
import { useCurrency } from '@/hooks/use-currency'
import { useDisplayCurrency } from '@/hooks/use-display-currency'
import { useIsMobile } from '@/hooks/use-mobile'
import { usePrivacyMode } from '@/hooks/use-privacy-mode'
import { accountSummary } from '@/lib/account-summary'
import type { accountsSummaryFragment$key } from './__generated__/accountsSummaryFragment.graphql'

const fragment = graphql`
  fragment accountsSummaryFragment on Household
  @argumentDefinitions(viewUserIds: { type: "[ID!]" }) {
    summaryAccounts: accounts(
      where: { archived: false, userIDIn: $viewUserIds }
    ) {
      edges {
        node {
          type
          value
          householdCurrency {
            code
          }
        }
      }
    }
    summaryHoldings: investments(
      where: {
        archived: false
        hasAccountWith: { archived: false, userIDIn: $viewUserIds }
      }
    ) {
      edges {
        node {
          amount
          value
          costBasis
          householdCurrency {
            code
          }
        }
      }
    }
    householdRates {
      rate
      fromCurrency {
        code
      }
      toCurrency {
        code
      }
    }
  }
`

export function AccountsSummary({
  fragmentRef,
}: {
  fragmentRef: accountsSummaryFragment$key
}) {
  const data = useFragment(fragment, fragmentRef)
  const { t } = useLingui()
  const isMobile = useIsMobile()
  const { displayCurrencyCode } = useDisplayCurrency()
  const { formatCurrencyWithPrivacyMode } = useCurrency()
  const { isPrivacyModeEnabled } = usePrivacyMode()
  const totals = accountSummary(
    data.summaryAccounts.edges?.flatMap((e) =>
      e?.node
        ? [
            {
              type: e.node.type,
              value: e.node.value,
              householdCurrency: { code: e.node.householdCurrency.code },
            },
          ]
        : [],
    ) ?? [],
    data.summaryHoldings.edges?.flatMap((e) =>
      e?.node
        ? [
            {
              amount: e.node.amount,
              value: e.node.value,
              costBasis: e.node.costBasis,
              householdCurrency: { code: e.node.householdCurrency.code },
            },
          ]
        : [],
    ) ?? [],
    data.householdRates?.map((rate) => ({
      rate: rate.rate,
      fromCurrency: { code: rate.fromCurrency.code },
      toCurrency: { code: rate.toCurrency.code },
    })) ?? [],
    displayCurrencyCode,
  )
  const options = [
    { key: 'netWorth', label: t`Net Worth` },
    { key: 'assets', label: t`Assets` },
    { key: 'liabilities', label: t`Liabilities` },
    { key: 'investment', label: t`Investment` },
    { key: 'gain', label: t`Unrealized return` },
    { key: 'percent', label: t`Unrealized return %` },
  ] as const
  const format = (key: (typeof options)[number]['key']) => {
    if (isPrivacyModeEnabled) return '•••'
    const value = totals[key]
    if (value === null) return '—'
    if (key === 'percent')
      return `${value.gt(0) ? '+' : ''}${value.toFixed(2)}%`
    const formatted = formatCurrencyWithPrivacyMode({
      value: value.toFixed(2),
      currencyCode: displayCurrencyCode,
      liability: key === 'liabilities',
    })
    return key === 'gain' && value.gt(0) ? `+${formatted}` : formatted
  }

  if (isMobile) {
    return (
      <Carousel
        className={styles.carousel}
        aria-label={t`Account summary`}
        gap={3}
        hasSnap
        hasEdgeFade={false}
      >
        {[options.slice(0, 3), options.slice(3)].map((group) => (
          <Card key={group[0].key} width="100%">
            <VStack gap={3}>
              {group.map(({ key, label }) => (
                <HStack
                  key={key}
                  hAlign="between"
                  vAlign="center"
                  gap={3}
                  wrap="wrap"
                >
                  <Text color="secondary">{label}</Text>
                  <Text type="label" hasTabularNumbers wordBreak="break-word">
                    {format(key)}
                  </Text>
                </HStack>
              ))}
            </VStack>
          </Card>
        ))}
      </Carousel>
    )
  }
  return (
    <Grid columns={{ minWidth: 160, max: 6, repeat: 'fit' }} gap={3}>
      {options.map(({ key, label }) => (
        <Card key={key}>
          <VStack gap={3}>
            <Text color="secondary">{label}</Text>
            <Text
              type="label"
              size="lg"
              hasTabularNumbers
              wordBreak="break-word"
            >
              {format(key)}
            </Text>
          </VStack>
        </Card>
      ))}
    </Grid>
  )
}
