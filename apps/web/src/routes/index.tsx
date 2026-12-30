import { checkSession } from '@/lib/auth'
import { createFileRoute, redirect } from '@tanstack/react-router'

export const Route = createFileRoute('/')({
  beforeLoad: async () => {
    throw redirect({
      to: (await checkSession()) ? '/household' : '/login',
    })
  },
})
