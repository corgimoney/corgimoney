import { useLingui } from '@lingui/react/macro'
import Decimal from 'decimal.js'
import { plural } from '@lingui/core/macro'
import { useNavigate } from '@tanstack/react-router'
import {
  fetchQuery,
  graphql,
  usePreloadedQuery,
  useSubscribeToInvalidationState,
  type PreloadedQuery,
} from 'react-relay'
import { Button } from '@astryxdesign/core/Button'
import { EmptyState } from '@astryxdesign/core/EmptyState'
import { Heading } from '@astryxdesign/core/Heading'
import { List } from '@astryxdesign/core/List'
import { Stack, StackItem } from '@astryxdesign/core/Stack'
import { Text } from '@astryxdesign/core/Text'
import { Icon } from '@astryxdesign/core/Icon'
import { ArrowLeft, Hash } from 'lucide-react'
import { environment } from '@/environment'
import { HouseholdContentLayout } from '@/components/layouts/household-content-layout'
import { DatePeriodFilter } from '@/components/date-period-filter'
import { CategoryIcon } from '@/components/category-icon'
import { RouterListItem } from '@/components/router-list-item'
import { useBackNavigation } from '@/hooks/use-back-navigation'
import { useCurrency } from '@/hooks/use-currency'
import { readViewUserIds } from '@/hooks/view-scope-store'
import { parseDateRangeFromURL } from '@/lib/date-range'
import { transactionSearchVariables } from '@/lib/transaction-search'
import { TransactionsList } from '../../transactions/-components/transactions-list'
import { TagStatistics } from './tag-statistics'
import type { tagDetailQuery } from './__generated__/tagDetailQuery.graphql'

// eslint-disable-next-line react-refresh/only-export-components
export const TagDetailQuery = graphql`
  query tagDetailQuery(
    $id: ID!
    $startDate: Time!
    $endDate: Time!
    $viewUserIds: [ID!]
    $where: TransactionWhereInput!
  ) {
    node(id: $id) {
      ... on Tag {
        id
        name
        insights(
          period: { startDate: $startDate, endDate: $endDate }
          viewUserIDs: $viewUserIds
        ) {
          currencyCode
          period {
            total
          }
          lifetime {
            total
            transactionCount
            average
          }
          categories {
            category {
              id
              name
              type
              icon
            }
            total
            transactionCount
          }
        }
      }
    }
    household {
      filteredTransactions: transactions(where: $where) {
        totalCount
      }
      ...transactionsListFragment @arguments(where: $where)
    }
  }
`

// eslint-disable-next-line react-refresh/only-export-components
export function tagDetailVariables(
  householdId: string,
  tagId: string,
  start: string,
  end: string,
): tagDetailQuery['variables'] {
  const viewUserIds = readViewUserIds(householdId)
  return {
    id: tagId,
    ...parseDateRangeFromURL(start, end),
    viewUserIds,
    where: {
      ...transactionSearchVariables(viewUserIds).where,
      // Mandatory route scope: every transaction carrying this tag, all
      // types and dates, as a chronological project ledger.
      hasTagsWith: [{ id: tagId }],
    },
  }
}

export function TagDetail({
  householdId,
  tagId,
  start,
  end,
  queryRef,
}: {
  householdId: string
  tagId: string
  start: string
  end: string
  queryRef: PreloadedQuery<tagDetailQuery>
}) {
  const { t } = useLingui()
  const data = usePreloadedQuery<tagDetailQuery>(TagDetailQuery, queryRef)
  const goBack = useBackNavigation()
  const navigate = useNavigate()
  const { formatCurrencyWithPrivacyMode } = useCurrency()
  const node = data.node
  const tag =
    node?.id && node.name && node.insights
      ? { id: node.id, name: node.name, insights: node.insights }
      : null
  useSubscribeToInvalidationState([householdId], () => {
    fetchQuery(
      environment,
      TagDetailQuery,
      tagDetailVariables(householdId, tagId, start, end),
      { fetchPolicy: 'network-only' },
    ).subscribe({})
  })
  const onDateRangeChange = async (nextStart: string, nextEnd: string) => {
    await fetchQuery<tagDetailQuery>(
      environment,
      TagDetailQuery,
      tagDetailVariables(householdId, tagId, nextStart, nextEnd),
      { fetchPolicy: 'network-only' },
    ).toPromise()
    await navigate({
      to: '.',
      search: (previous) => ({ ...previous, start: nextStart, end: nextEnd }),
      resetScroll: false,
    })
  }
  const categories = [...(tag?.insights.categories ?? [])].sort((a, b) =>
    new Decimal(b.total).cmp(a.total),
  )
  const transactionCount = data.household.filteredTransactions.totalCount
  return (
    <HouseholdContentLayout>
      <Stack gap={8}>
        <Stack gap={6}>
          <Button
            label={t`Back`}
            variant="secondary"
            width="fit-content"
            icon={<Icon icon={ArrowLeft} />}
            onClick={() =>
              goBack({
                to: '/household/$householdId/tags',
                params: { householdId },
                search: (previous) => previous,
              })
            }
          />
          <Stack direction="horizontal" gap={3} align="center" wrap="wrap">
            <Icon icon={Hash} />
            <StackItem size="fill">
              <Heading level={1}>
                {tag ? `#${tag.name}` : t`Tag not found`}
              </Heading>
            </StackItem>
          </Stack>
          {tag && (
            <>
              <Text color="secondary">
                {t`Everything tagged #${tag.name}, across categories, merchants and accounts. A transaction with several tags counts toward each tag, so tag totals can add up to more than you spent overall.`}
              </Text>
              <DatePeriodFilter
                startDate={start}
                endDate={end}
                onDateRangeChange={onDateRangeChange}
              />
              <TagStatistics
                lifetime={{
                  total: tag.insights.lifetime.total,
                  transactionCount: tag.insights.lifetime.transactionCount,
                  average: tag.insights.lifetime.average,
                }}
                period={{ total: tag.insights.period.total }}
                currencyCode={tag.insights.currencyCode}
              />
            </>
          )}
        </Stack>
        {tag && categories.length > 0 && (
          <Stack gap={3}>
            <Heading level={2}>{t`Categories`}</Heading>
            <List
              aria-label={t`Spending by category`}
              edge="padded"
              density="spacious"
            >
              {categories.map(({ category, total, transactionCount }) => (
                <RouterListItem
                  key={category.id}
                  to="/household/$householdId/categories/$categoryId"
                  params={{ householdId, categoryId: category.id }}
                  search={(previous) => previous}
                  label={category.name}
                  startContent={
                    <CategoryIcon type={category.type} icon={category.icon} />
                  }
                  description={t({
                    message: plural(transactionCount, {
                      one: '# transaction',
                      other: '# transactions',
                    }),
                  })}
                  endContent={
                    <Text hasTabularNumbers textWrap="nowrap">
                      {formatCurrencyWithPrivacyMode({
                        value: total,
                        currencyCode: tag.insights.currencyCode,
                      })}
                    </Text>
                  }
                />
              ))}
            </List>
          </Stack>
        )}
        {tag && (
          <Stack gap={4}>
            <Heading level={2}>{t`Transactions`}</Heading>
            {transactionCount === 0 ? (
              <EmptyState
                icon={<Icon icon={Hash} />}
                title={t`No transactions with #${tag.name} yet`}
                description={t`Add #${tag.name} when logging a transaction and it will show up here.`}
                headingLevel={3}
              />
            ) : (
              <TransactionsList key={tagId} fragmentRef={data.household} />
            )}
          </Stack>
        )}
      </Stack>
    </HouseholdContentLayout>
  )
}
