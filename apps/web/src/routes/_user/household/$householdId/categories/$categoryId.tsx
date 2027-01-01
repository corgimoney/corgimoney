import { loadRouteQuery } from '@/lib/relay/load-route-query'
import { withPreparedQuery } from '@/lib/relay/with-prepared-query'
import { categoryTransactionSearchWhere } from '@/lib/category-transaction-search'
import { transactionFiltersSchema } from '@/lib/transaction-search'
import { TransactionPowerSearch } from '@/components/transaction-power-search'
import { useTransactionSearch } from '@/hooks/use-transaction-search'
import { useBackNavigation } from '@/hooks/use-back-navigation'
import { useLingui } from '@lingui/react/macro'
import { Trans } from '@lingui/react/macro'
import { environment } from '@/environment'
import { Button } from '@astryxdesign/core/Button'
import { Heading } from '@astryxdesign/core/Heading'
import { Stack } from '@astryxdesign/core/Stack'
import { createFileRoute } from '@tanstack/react-router'
import { usePreloadedQuery, useSubscribeToInvalidationState } from 'react-relay'
import { fetchQuery, graphql } from 'relay-runtime'
import type { PowerSearchFilter } from '@astryxdesign/core/PowerSearch'
import { z } from 'zod'
import { CategoryCard } from './-components/category-card'
import { EditCategory } from './-components/edit-category'
import type { CategoryIdQuery } from './__generated__/CategoryIdQuery.graphql'

import { HouseholdContentLayout } from '@/components/layouts/household-content-layout'
import { parseDateRangeFromURL } from '@/lib/date-range'
import invariant from 'tiny-invariant'
import { TransactionsList } from '../transactions/-components/transactions-list'

function categoryDetailVariables(
  categoryId: string,
  start: string,
  end: string,
  filters: ReadonlyArray<PowerSearchFilter> = [],
): CategoryIdQuery['variables'] {
  const period = parseDateRangeFromURL(start, end)
  return {
    id: categoryId,
    // The summary card keeps the period carried from the categories index.
    // The transaction list below does not: it is scoped to this category
    // only, across all dates, like account detail.
    startDate: period.startDate,
    endDate: period.endDate,
    where: categoryTransactionSearchWhere(categoryId, filters),
  }
}

export const Route = createFileRoute(
  '/_user/household/$householdId/categories/$categoryId',
)({
  component: RouteComponent,
  validateSearch: z.object({ filters: transactionFiltersSchema.optional() }),
  loaderDeps: ({ search }) => ({
    start: search.start,
    end: search.end,
    filters: search.filters,
  }),
  loader: ({ params, deps }) =>
    loadRouteQuery<CategoryIdQuery>(
      environment,
      CategoryIdQuery,
      categoryDetailVariables(
        params.categoryId,
        deps.start,
        deps.end,
        deps.filters,
      ),
      { fetchPolicy: 'store-or-network' },
    ),
})

const CategoryIdQuery = graphql`
  query CategoryIdQuery(
    $id: ID!
    $startDate: Time!
    $endDate: Time!
    $where: TransactionWhereInput
  ) {
    node(id: $id) {
      ... on TransactionCategory @alias(as: "category") {
        id
        name
        type
        ...categoryCardCategoryFragment
        ...editCategoryFragment
      }
    }
    household {
      financialReport(period: { startDate: $startDate, endDate: $endDate }) {
        ...categoryCardFinancialReportFragment
      }
      transactionCategories(first: 100) {
        edges {
          node {
            id
            name
            type
          }
        }
      }
      filteredTransactions: transactions(where: $where) {
        totalCount
      }
      ...transactionsListFragment @arguments(where: $where)
    }
  }
`

function RouteComponent() {
  const { t } = useLingui()
  const params = Route.useParams()
  const search = Route.useSearch()
  const queryRef = Route.useLoaderData()

  const data = usePreloadedQuery<CategoryIdQuery>(CategoryIdQuery, queryRef)

  const { filters, onFiltersChange, isSearching, searchError } =
    useTransactionSearch({
      filters: search.filters,
      scope: params.categoryId,
      prepare: (next, navigate) =>
        withPreparedQuery<CategoryIdQuery>(
          environment,
          CategoryIdQuery,
          categoryDetailVariables(
            params.categoryId,
            search.start,
            search.end,
            next,
          ),
          navigate,
        ),
    })

  useSubscribeToInvalidationState([params.householdId], () => {
    fetchQuery(
      environment,
      CategoryIdQuery,
      categoryDetailVariables(
        params.categoryId,
        search.start,
        search.end,
        search.filters,
      ),
      { fetchPolicy: 'network-only' },
    ).subscribe({})
  })

  const category = data.node?.category
  invariant(category, t`Category not found`)

  const goBack = useBackNavigation()

  const mergeTargets = (data.household.transactionCategories.edges ?? [])
    .flatMap((edge) => (edge?.node ? [edge.node] : []))
    .filter(
      (candidate) =>
        candidate.type === category.type && candidate.id !== category.id,
    )
    .map((candidate) => ({ id: candidate.id, name: candidate.name }))

  return (
    <HouseholdContentLayout>
      <Stack direction="vertical" gap={4}>
        <Stack direction="vertical" gap={4}>
          <Button
            onClick={() =>
              goBack({
                to: '/household/$householdId/categories',
                params: { householdId: params.householdId },
                search: (previous) => previous,
              })
            }
            label={t`Back`}
            width="fit-content"
            variant={'secondary'}
          >
            <Trans>Back</Trans>
          </Button>
        </Stack>
        <Stack direction="vertical" gap={4} className="max-w-2xl">
          <CategoryCard
            categoryRef={category}
            financialReportRef={data.household.financialReport}
          />
          <EditCategory
            key={category.id}
            fragmentRef={category}
            mergeTargets={mergeTargets}
          />
        </Stack>
        <Stack direction="vertical" gap={6}>
          <Heading level={2}>
            <Trans>Transactions</Trans>
          </Heading>
          <TransactionPowerSearch
            filters={filters}
            onChange={onFiltersChange}
            resultCount={data.household.filteredTransactions.totalCount}
            isPending={isSearching}
            error={searchError}
            fixed={{
              field: 'category',
              id: category.id,
              label: category.name,
            }}
          />
          <TransactionsList
            key={JSON.stringify([params.categoryId, search.filters])}
            fragmentRef={data.household}
          />
        </Stack>
      </Stack>
    </HouseholdContentLayout>
  )
}
