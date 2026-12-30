import { presentedLocation } from '@/lib/presented-location'
import { useLingui } from '@lingui/react/macro'
import { SETTINGS_NAV } from '@/constant'
import { useIsMobile } from '@/hooks/use-mobile'
import { handleHouseholdError } from '@/lib/auth'
import { RouteContentBoundary } from '@/components/route-content-boundary'
import { GenericError } from '@/components/generic-error'
import { HouseholdContentLayout } from '@/components/layouts/household-content-layout'
import { Heading } from '@astryxdesign/core/Heading'
import { HStack, VStack } from '@astryxdesign/core/Layout'
import { Button } from '@astryxdesign/core/Button'
import { Icon } from '@astryxdesign/core/Icon'
import { Tab, TabList } from '@astryxdesign/core/TabList'
import { ArrowLeft } from 'lucide-react'
import { Section } from '@astryxdesign/core/Section'
import {
  createFileRoute,
  Outlet,
  useRouter,
  useRouterState,
} from '@tanstack/react-router'

export const Route = createFileRoute('/_user/household/$householdId/settings')({
  component: RouteComponent,
  errorComponent: GenericError,
  onError: handleHouseholdError,
})

function RouteComponent() {
  const { t, i18n } = useLingui()
  const isMobile = useIsMobile()
  const router = useRouter()
  const params = Route.useParams()
  const SETTINGS_HEADERS = {
    general: {
      title: t`General settings`,
    },
    accounts: {
      title: t`Account settings`,
    },
    members: {
      title: t`Members`,
    },
    'api-tokens': {
      title: t`API tokens`,
    },
  }

  const pathname = useRouterState({
    select: (state) => presentedLocation(state).pathname,
  })
  const section = pathname.split('/').filter(Boolean).at(-1)
  const header =
    SETTINGS_HEADERS[section as keyof typeof SETTINGS_HEADERS] ??
    SETTINGS_HEADERS.general
  return (
    <HouseholdContentLayout>
      <VStack gap={4}>
        {isMobile && (
          <HStack>
            <Button
              label={t`Back to app`}
              icon={<Icon icon={ArrowLeft} />}
              variant="ghost"
              href={
                router.buildLocation({
                  to: '/household/$householdId/home',
                  params,
                }).href
              }
            />
          </HStack>
        )}
        <Heading level={1}>{isMobile ? t`Settings` : header.title}</Heading>
        {isMobile && (
          <TabList
            value={section ?? 'general'}
            onChange={() => {}}
            hasDivider
            layout="fill"
            aria-label={t`Settings`}
          >
            {SETTINGS_NAV.map((item) => (
              <Tab
                key={item.value}
                value={item.value}
                label={i18n._(item.name)}
                href={router.buildLocation({ ...item.link, params }).href}
              />
            ))}
          </TabList>
        )}
      </VStack>
      <Section padding={isMobile ? 4 : 6} aria-label={header.title}>
        <RouteContentBoundary>
          <Outlet />
        </RouteContentBoundary>
      </Section>
    </HouseholdContentLayout>
  )
}
