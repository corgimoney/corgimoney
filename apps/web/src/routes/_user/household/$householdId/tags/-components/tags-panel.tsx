import { useLingui } from '@lingui/react/macro'
import { plural } from '@lingui/core/macro'
import Decimal from 'decimal.js'
import { useParams } from '@tanstack/react-router'
import { useState } from 'react'
import { useFragment, graphql } from 'react-relay'
import { Button } from '@astryxdesign/core/Button'
import { EmptyState } from '@astryxdesign/core/EmptyState'
import { Heading } from '@astryxdesign/core/Heading'
import { List } from '@astryxdesign/core/List'
import { Stack, StackItem } from '@astryxdesign/core/Stack'
import { Text } from '@astryxdesign/core/Text'
import {
  SegmentedControl,
  SegmentedControlItem,
} from '@astryxdesign/core/SegmentedControl'
import { Icon } from '@astryxdesign/core/Icon'
import { Plus, Hash } from 'lucide-react'
import { DatePeriodFilter } from '@/components/date-period-filter'
import { RouterListItem } from '@/components/router-list-item'
import { useCurrency } from '@/hooks/use-currency'
import { useHistoryState } from '@/hooks/use-history-state'
import { TagEditor } from './tag-editor'
import type { tagsPanelFragment$key } from './__generated__/tagsPanelFragment.graphql'

const fragment = graphql`
  fragment tagsPanelFragment on Household
  @argumentDefinitions(
    startDate: { type: "Time!" }
    endDate: { type: "Time!" }
    viewUserIds: { type: "[ID!]" }
  ) {
    tags(first: 100) {
      edges {
        node {
          id
          name
          insights(
            period: { startDate: $startDate, endDate: $endDate }
            viewUserIDs: $viewUserIds
          ) {
            currencyCode
            period {
              total
              transactionCount
            }
            lifetime {
              total
              transactionCount
            }
          }
        }
      }
    }
  }
`
export function TagsPanel({
  fragmentRef,
  start,
  end,
  onDateRangeChange,
}: {
  fragmentRef: tagsPanelFragment$key
  start: string
  end: string
  onDateRangeChange: (start: string, end: string) => Promise<void>
}) {
  const { t, i18n } = useLingui()
  const { householdId } = useParams({ from: '/_user/household/$householdId' })
  const data = useFragment(fragment, fragmentRef)
  const { formatCurrencyWithPrivacyMode } = useCurrency()
  const [sort, setSort] = useHistoryState<'spend' | 'count'>(
    'tags:sort',
    'spend',
  )
  const [creating, setCreating] = useState(false)
  const count = (value: number) =>
    t({
      message: plural(value, { one: '# transaction', other: '# transactions' }),
    })
  const tags = (data.tags.edges ?? [])
    .flatMap((edge) => (edge?.node ? [edge.node] : []))
    .sort((a, b) => {
      const spend = new Decimal(b.insights.lifetime.total).cmp(
        a.insights.lifetime.total,
      )
      const frequency =
        b.insights.lifetime.transactionCount -
        a.insights.lifetime.transactionCount
      return (
        (sort === 'spend' ? spend || frequency : frequency || spend) ||
        a.name.localeCompare(b.name, i18n.locale)
      )
    })
  return (
    <Stack gap={6}>
      <Stack direction="horizontal" gap={3} align="center" wrap="wrap">
        <StackItem size="fill">
          <Heading level={1}>{t`Tags`}</Heading>
        </StackItem>
        <Button
          label={t`Add tag`}
          variant="secondary"
          icon={<Icon icon={Plus} />}
          onClick={() => setCreating(true)}
        />
      </Stack>
      <Text color="secondary">
        {t`Tags group a project or trip across categories, merchants and accounts. A transaction with several tags counts toward each tag, so tag totals can add up to more than you spent overall.`}
      </Text>
      <DatePeriodFilter
        startDate={start}
        endDate={end}
        onDateRangeChange={onDateRangeChange}
      />
      {tags.length === 0 ? (
        <EmptyState
          icon={<Icon icon={Hash} />}
          title={t`No tags yet`}
          description={t`Add a tag like #furnishing or #tokyo-trip when logging a transaction to see what the whole project or trip costs.`}
          headingLevel={2}
          actions={
            <Button
              label={t`Add tag`}
              variant="secondary"
              icon={<Icon icon={Plus} />}
              onClick={() => setCreating(true)}
            />
          }
        />
      ) : (
        <Stack gap={3}>
          <Stack
            direction="horizontal"
            gap={3}
            align="center"
            justify="between"
            wrap="wrap"
          >
            <Heading level={2}>{t`All tags`}</Heading>
            <SegmentedControl
              label={t`Rank tags by`}
              value={sort}
              onChange={(value) =>
                setSort(value === 'count' ? 'count' : 'spend')
              }
            >
              <SegmentedControlItem value="spend" label={t`Spend`} />
              <SegmentedControlItem value="count" label={t`Count`} />
            </SegmentedControl>
          </Stack>
          <List aria-label={t`Tags`} edge="padded" density="spacious">
            {tags.map((tag, index) => {
              const money = (value: string) =>
                formatCurrencyWithPrivacyMode({
                  value,
                  currencyCode: tag.insights.currencyCode,
                })
              const lifetime = tag.insights.lifetime
              const period = tag.insights.period
              return (
                <RouterListItem
                  key={tag.id}
                  to="/household/$householdId/tags/$tagId"
                  params={{ householdId, tagId: tag.id }}
                  search={(previous) => previous}
                  label={`#${tag.name}`}
                  startContent={
                    <Stack direction="horizontal" gap={3} align="center">
                      <Text
                        type="supporting"
                        color="secondary"
                        hasTabularNumbers
                        className="w-6 text-right"
                      >
                        {i18n.number(index + 1)}
                      </Text>
                      <Icon icon={Hash} />
                    </Stack>
                  }
                  description={
                    sort === 'spend'
                      ? `${count(lifetime.transactionCount)} · ${t`${money(period.total)} this period`}`
                      : money(lifetime.total)
                  }
                  endContent={
                    <Stack gap={0.5} className="text-right">
                      <Text
                        type="large"
                        weight="semibold"
                        hasTabularNumbers
                        textWrap="nowrap"
                      >
                        {sort === 'spend'
                          ? money(lifetime.total)
                          : count(lifetime.transactionCount)}
                      </Text>
                      {sort === 'spend' && (
                        <Text type="supporting" color="secondary">
                          {t`total spent`}
                        </Text>
                      )}
                    </Stack>
                  }
                />
              )
            })}
          </List>
        </Stack>
      )}
      {creating && <TagEditor onClose={() => setCreating(false)} />}
    </Stack>
  )
}
