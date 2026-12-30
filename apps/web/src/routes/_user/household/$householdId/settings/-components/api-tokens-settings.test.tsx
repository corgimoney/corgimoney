// @vitest-environment jsdom
import '@/test/browser-setup'
import {
  cleanup,
  fireEvent,
  render,
  screen,
  waitFor,
} from '@testing-library/react'
import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { ApiTokensSettings } from './api-tokens-settings'
import type { ApiTokenItem } from './api-tokens-settings'

const mocks = vi.hoisted(() => ({
  commit: vi.fn(),
  toast: vi.fn(),
  writeText: vi.fn(),
  tokens: [] as ApiTokenItem[],
}))

vi.mock('@/hooks/use-household', () => ({
  useHousehold: () => ({
    household: { id: '8589934593', locale: 'en-US' },
  }),
}))
vi.mock('react-relay', async (original) => ({
  ...(await original<typeof import('react-relay')>()),
  useMutation: () => [vi.fn(), false],
  useFragment: () => ({ apiTokens: mocks.tokens }),
}))
vi.mock('@/lib/relay', () => ({
  commitMutationResult: (...args: unknown[]) => mocks.commit(...args),
}))
vi.mock('@astryxdesign/core/Toast', () => ({ useToast: () => mocks.toast }))

const tokens: ApiTokenItem[] = [
  {
    id: '98784247809',
    name: 'Claude',
    scopes: ['READ'],
    expiresAt: null,
    lastUsedAt: null,
    createTime: '2026-01-02T12:00:00Z',
  },
  {
    id: '98784247810',
    name: 'Script',
    scopes: ['READ', 'WRITE'],
    expiresAt: '2027-03-04T12:00:00Z',
    lastUsedAt: '2026-02-03T12:00:00Z',
    createTime: '2026-01-05T12:00:00Z',
  },
]

beforeEach(() => {
  vi.clearAllMocks()
  mocks.writeText.mockResolvedValue(undefined)
  Object.defineProperty(navigator, 'clipboard', {
    configurable: true,
    value: { writeText: mocks.writeText },
  })
  mocks.commit.mockResolvedValue({
    status: 'success',
    data: {
      createApiToken: {
        token: 'corgi_pat_test-secret',
        apiToken: { id: '98784247811', name: 'Agent' },
      },
      revokeApiToken: true,
    },
  })
})
afterEach(cleanup)

it('lists tokens with scopes and dates', () => {
  mocks.tokens = tokens
  render(<ApiTokensSettings tokensRef={{} as never} />)
  expect(screen.getByText('Claude')).toBeTruthy()
  expect(screen.getByText('Script')).toBeTruthy()
  expect(screen.getByText('Read')).toBeTruthy()
  expect(screen.getByText('Read · Write')).toBeTruthy()
  expect(screen.getByText(/Created Jan 2, 2026/)).toBeTruthy()
  expect(screen.getByText(/Last used: Never/)).toBeTruthy()
  expect(screen.getByText(/No expiry/)).toBeTruthy()
  expect(screen.getByText(/Last used Feb 3, 2026/)).toBeTruthy()
  expect(screen.getByText(/Expires Mar 4, 2027/)).toBeTruthy()
  expect(screen.getByText(/\/api\/mcp/)).toBeTruthy()
})

it('shows an empty state when there are no tokens', () => {
  mocks.tokens = []
  render(<ApiTokensSettings tokensRef={{} as never} />)
  expect(screen.getByText('No API tokens yet')).toBeTruthy()
  expect(screen.getByRole('button', { name: 'Create token' })).toBeTruthy()
})

it('creates a token and reveals it once with copy', async () => {
  mocks.tokens = []
  render(<ApiTokensSettings tokensRef={{} as never} />)
  fireEvent.click(screen.getAllByRole('button', { name: 'Create token' })[0])
  fireEvent.change(screen.getByRole('textbox', { name: /Name/ }), {
    target: { value: '  Agent  ' },
  })
  fireEvent.click(screen.getByRole('radio', { name: 'Read + write' }))
  const submitButtons = screen.getAllByRole('button', {
    name: 'Create token',
  })
  fireEvent.click(submitButtons[submitButtons.length - 1])

  await waitFor(() => expect(mocks.commit).toHaveBeenCalledOnce())
  expect(mocks.commit.mock.calls[0][1].variables).toEqual({
    name: 'Agent',
    householdID: '8589934593',
    scopes: ['READ', 'WRITE'],
    expiresAt: null,
  })
  const secret = await screen.findByDisplayValue('corgi_pat_test-secret')
  expect((secret as HTMLInputElement).readOnly).toBe(true)
  expect(screen.getByText(/shown\s+only once/)).toBeTruthy()

  fireEvent.click(screen.getByRole('button', { name: 'Copy token' }))
  await waitFor(() =>
    expect(mocks.writeText).toHaveBeenCalledWith('corgi_pat_test-secret'),
  )
  await waitFor(() =>
    expect(mocks.toast).toHaveBeenCalledWith(
      expect.objectContaining({ body: 'Token copied.', type: 'info' }),
    ),
  )
})

it('revokes a token after confirmation', async () => {
  mocks.tokens = tokens
  render(<ApiTokensSettings tokensRef={{} as never} />)
  fireEvent.click(screen.getByRole('button', { name: 'Revoke Claude' }))
  expect(screen.getByText(/"Claude" will stop working/)).toBeTruthy()
  expect(mocks.commit).not.toHaveBeenCalled()
  fireEvent.click(screen.getByRole('button', { name: 'Revoke token' }))

  await waitFor(() => expect(mocks.commit).toHaveBeenCalledOnce())
  expect(mocks.commit.mock.calls[0][1].variables).toEqual({
    id: '98784247809',
  })
  await waitFor(() =>
    expect(mocks.toast).toHaveBeenCalledWith(
      expect.objectContaining({ body: 'API token revoked.', type: 'info' }),
    ),
  )
})

it('toasts an error and keeps the dialog open when creation fails', async () => {
  mocks.commit.mockResolvedValue({
    status: 'error',
    error: new Error('boom'),
  })
  mocks.tokens = []
  render(<ApiTokensSettings tokensRef={{} as never} />)
  fireEvent.click(screen.getAllByRole('button', { name: 'Create token' })[0])
  fireEvent.change(screen.getByRole('textbox', { name: /Name/ }), {
    target: { value: 'Agent' },
  })
  const submitButtons = screen.getAllByRole('button', {
    name: 'Create token',
  })
  fireEvent.click(submitButtons[submitButtons.length - 1])

  await waitFor(() =>
    expect(mocks.toast).toHaveBeenCalledWith(
      expect.objectContaining({
        body: 'Could not create the API token. Please try again.',
        type: 'error',
      }),
    ),
  )
  expect(screen.queryByDisplayValue(/corgi_pat_/)).toBeNull()
})
