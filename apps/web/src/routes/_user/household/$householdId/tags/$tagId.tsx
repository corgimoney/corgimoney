import { createFileRoute } from '@tanstack/react-router'
import { loadRouteQuery } from '@/lib/relay/load-route-query'
import { environment } from '@/environment'
import {
  TagDetail,
  TagDetailQuery,
  tagDetailVariables,
} from './-components/tag-detail'
import type { tagDetailQuery } from './-components/__generated__/tagDetailQuery.graphql'

export const Route = createFileRoute(
  '/_user/household/$householdId/tags/$tagId',
)({
  component: RouteComponent,
  loaderDeps: ({ search }) => ({ start: search.start, end: search.end }),
  loader: ({ params, deps }) =>
    loadRouteQuery<tagDetailQuery>(
      environment,
      TagDetailQuery,
      tagDetailVariables(
        params.householdId,
        params.tagId,
        deps.start,
        deps.end,
      ),
      { fetchPolicy: 'store-or-network' },
    ),
})
function RouteComponent() {
  const params = Route.useParams()
  const search = Route.useSearch()
  return <TagDetail {...params} {...search} queryRef={Route.useLoaderData()} />
}
