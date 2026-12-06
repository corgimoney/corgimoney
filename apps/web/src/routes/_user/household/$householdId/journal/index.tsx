import { lazy, Suspense } from 'react'
import { fetchQuery } from 'react-relay'
import { NetWorthChartSkeleton } from '../accounts/-components/net-worth-chart-layout'
import {
  NetWorthChartQuery,
  durationToDate,
  type Duration,
} from '../accounts/-components/net-worth-chart-query'
import { loadRouteQuery } from '@/lib/relay/load-route-query'
import { environment } from '@/environment'
import { readHistoryState } from '@/hooks/use-history-state'
import { getHistoryViewKey } from '@/lib/history-view-key'
import reviewJournalQueryNode from '@/components/__generated__/reviewJournalQuery.graphql'
import type { reviewJournalQuery } from '@/components/__generated__/reviewJournalQuery.graphql'
import { HouseholdContentLayout } from '@/components/layouts/household-content-layout'
import { createFileRoute } from '@tanstack/react-router'
import { ReviewJournal } from '@/components/review-journal'
import { GenericError } from '@/components/generic-error'
import { handleHouseholdError } from '@/lib/auth'

const NetWorthChart = lazy(() =>
  import('../accounts/-components/net-worth-chart').then((module) => ({
    default: module.NetWorthChart,
  })),
)

export const Route = createFileRoute('/_user/household/$householdId/journal/')({
  component: JournalPage,
  loader: ({ location }) => {
    const viewKey = getHistoryViewKey(location)
    const duration = readHistoryState<Duration>(
      viewKey,
      'net-worth-chart:all:duration',
      '1M',
    )
    const createTimeGTE = durationToDate(duration)
    fetchQuery(
      environment,
      NetWorthChartQuery,
      {
        count: readHistoryState(viewKey, 'net-worth-chart:all:count', 500),
        where: createTimeGTE ? { createTimeGTE } : null,
        includeHoldings: false,
      },
      { fetchPolicy: 'store-or-network' },
    ).subscribe({ error: () => {} })
    return loadRouteQuery<reviewJournalQuery>(
      environment,
      reviewJournalQueryNode,
      {
        count: readHistoryState(
          getHistoryViewKey(location),
          'journal:count',
          100,
        ),
      },
      { fetchPolicy: 'store-or-network' },
    )
  },
  errorComponent: GenericError,
  onError: handleHouseholdError,
})

function JournalPage() {
  return (
    <HouseholdContentLayout>
      <ReviewJournal
        chart={
          <Suspense fallback={<NetWorthChartSkeleton />}>
            <NetWorthChart />
          </Suspense>
        }
      />
    </HouseholdContentLayout>
  )
}
