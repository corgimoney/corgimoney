import { loadRouteQuery } from '@/lib/relay/load-route-query'
import { environment } from '@/environment'
import { createFileRoute } from '@tanstack/react-router'
import {
  fetchQuery,
  usePreloadedQuery,
  useSubscribeToInvalidationState,
} from 'react-relay'
import { graphql } from 'relay-runtime'
import { ApiTokensSettings } from './-components/api-tokens-settings'
import type { apiTokensSettingsPageQuery } from './__generated__/apiTokensSettingsPageQuery.graphql'

const query = graphql`
  query apiTokensSettingsPageQuery {
    ...apiTokensSettingsFragment
  }
`

export const Route = createFileRoute(
  '/_user/household/$householdId/settings/api-tokens',
)({
  component: RouteComponent,
  loader: () => {
    return loadRouteQuery<apiTokensSettingsPageQuery>(
      environment,
      query,
      {},
      { fetchPolicy: 'store-or-network' },
    )
  },
})

function RouteComponent() {
  const params = Route.useParams()
  const queryRef = Route.useLoaderData()

  const data = usePreloadedQuery<apiTokensSettingsPageQuery>(query, queryRef)

  useSubscribeToInvalidationState([params.householdId], () => {
    fetchQuery(
      environment,
      query,
      {},
      { fetchPolicy: 'network-only' },
    ).subscribe({})
  })

  return <ApiTokensSettings tokensRef={data} />
}
