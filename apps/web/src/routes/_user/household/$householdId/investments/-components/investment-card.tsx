import styles from './investment-card.module.css'
import { AccountAvatar } from '@/components/account-avatar'
import { Trans, useLingui } from '@lingui/react/macro'
import { RouterListItem } from '@/components/router-list-item'
import { useCurrency } from '@/hooks/use-currency'
import { Avatar } from '@astryxdesign/core/Avatar'
import { HStack, VStack } from '@astryxdesign/core/Layout'
import { Text } from '@astryxdesign/core/Text'
import { LinkOptions } from '@tanstack/react-router'
import currency from 'currency.js'
import { useFragment } from 'react-relay'
import { graphql } from 'relay-runtime'
import type { investmentCardFragment$key } from './__generated__/investmentCardFragment.graphql'

import { usePrivacyMode } from '@/hooks/use-privacy-mode'
import { getLogoTickerURL } from '@/lib/logo'

const investmentCardFragment = graphql`
  fragment investmentCardFragment on Investment {
    id
    name
    symbol
    householdCurrency {
      code
    }
    user {
      name
    }
    account {
      name
      icon
      user {
        name
        isSynthetic
      }
    }
    amount
    value
    averageCost
    averageNeedsReview
    unrealizedReturn
    unrealizedReturnPercent
  }
`

type InvestmentCardProps = {
  fragmentRef: investmentCardFragment$key
  linkOptions?: LinkOptions
  className?: string
  showReturn?: boolean
  groupBy?: 'account' | 'symbol'
}

export function InvestmentCard({
  fragmentRef,
  linkOptions,
  showReturn = true,
  groupBy,
  className,
}: InvestmentCardProps) {
  const data = useFragment(investmentCardFragment, fragmentRef)

  const { t } = useLingui()
  const { formatCurrencyWithPrivacyMode, formatExactCurrencyWithPrivacyMode } =
    useCurrency()
  const { isPrivacyModeEnabled } = usePrivacyMode()

  const hasShares = currency(data.amount).value !== 0
  const unrealizedReturn = currency(data.unrealizedReturn ?? 0, {
    precision: 8,
  })
  const unrealizedReturnPercent =
    parseFloat(data.unrealizedReturnPercent ?? '0') * 100
  const isPositive = unrealizedReturn.value > 0
  const isNegative = unrealizedReturn.value < 0

  const formattedReturn = formatCurrencyWithPrivacyMode({
    value: data.unrealizedReturn ?? '0',
    currencyCode: data.householdCurrency.code,
  })
  const formattedPercent = isPrivacyModeEnabled
    ? '•••'
    : `${Math.abs(unrealizedReturnPercent).toFixed(2)}%`
  const signedPercent = isPrivacyModeEnabled
    ? '•••'
    : isPositive
      ? `+${formattedPercent}`
      : isNegative
        ? `−${formattedPercent}`
        : formattedPercent

  return (
    <RouterListItem
      from="/household/$householdId"
      to="/household/$householdId/investments/$investmentId"
      params={{ investmentId: data.id }}
      {...linkOptions}
      className={[styles.row, className].filter(Boolean).join(' ')}
      label={
        <HStack gap={3} vAlign="center" className="min-w-0">
          {groupBy === 'symbol' ? (
            <AccountAvatar
              account={{
                name: data.account.name,
                icon: data.account.icon,
                user: {
                  name: data.account.user.name,
                  isSynthetic: data.account.user.isSynthetic,
                },
              }}
            />
          ) : groupBy === 'account' ? (
            <Avatar
              src={getLogoTickerURL(data.symbol || '')}
              name={data.name}
            />
          ) : (
            <HStack
              gap={0}
              vAlign="center"
              className="relative shrink-0 pr-2 pb-2"
            >
              <Avatar
                src={getLogoTickerURL(data.symbol || '')}
                name={data.name}
              />
              <HStack className="absolute right-1 bottom-1 z-10 rounded-full bg-(--color-background-card) ring-2 ring-(--color-background-card)">
                <Avatar name={data.user.name} size="xsm" />
              </HStack>
            </HStack>
          )}
          <VStack gap={1} className="min-w-0 flex-1">
            <HStack hAlign="between" vAlign="start" gap={3}>
              <Text maxLines={2} className="min-w-0">
                {groupBy === 'symbol' ? data.account.name : data.name}
              </Text>
              <Text type="label" hasTabularNumbers textWrap="nowrap">
                {formatCurrencyWithPrivacyMode({
                  value: data.value,
                  currencyCode: data.householdCurrency.code,
                })}
              </Text>
            </HStack>
            <HStack hAlign="between" vAlign="start" gap={3}>
              <Text type="supporting" hasTabularNumbers className="min-w-0">
                {groupBy !== 'symbol' &&
                  data.symbol &&
                  data.symbol !== data.name &&
                  `${data.symbol} · `}
                {isPrivacyModeEnabled ? '•••' : data.amount}{' '}
                <Trans>shares ·</Trans>{' '}
                {data.averageCost == null || data.averageNeedsReview
                  ? t`avg —/share`
                  : t`avg ${formatExactCurrencyWithPrivacyMode({
                      value: data.averageCost,
                      currencyCode: data.householdCurrency.code,
                    })}/share`}
              </Text>
              {showReturn && hasShares && (
                <Text type="supporting" hasTabularNumbers justify="end">
                  {data.unrealizedReturn === null ? (
                    <Trans>Average cost needs review</Trans>
                  ) : (
                    <>
                      {formattedReturn} (
                      {data.unrealizedReturnPercent === null
                        ? '—'
                        : signedPercent}
                      )
                    </>
                  )}
                </Text>
              )}
            </HStack>
          </VStack>
        </HStack>
      }
    />
  )
}
