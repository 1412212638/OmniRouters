import type { QueryClient } from '@tanstack/react-query'

function isWorkspaceQuery(query: { queryKey: readonly unknown[] }) {
  const root = String(query.queryKey[0])
  return (
    root.startsWith('organization') ||
    [
      'keys',
      'api-key',
      'token',
      'tokens',
      'token-auto-groups',
      'user-groups',
      'user-models',
      'usage',
      'logs',
      'tasks',
      'dashboard',
      'dashboard-overview',
      'user-data',
      'quota',
      'wallet',
      'topup',
    ].includes(root)
  )
}

export async function clearWorkspaceQueries(queryClient: QueryClient) {
  const filters = { predicate: isWorkspaceQuery }
  await queryClient.cancelQueries(filters)
  queryClient.removeQueries(filters)
}
