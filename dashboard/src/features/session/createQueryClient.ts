import { MutationCache, QueryCache, QueryClient } from '@tanstack/react-query';
import { isProblem } from '../../domain/problem';
import { SESSION_QUERY_KEY } from './sessionQuery';

const MAX_RETRIES = 2;

// Only failures that may pass on their own are retried; a 4xx answer will
// not change by asking again.
function shouldRetry(failureCount: number, error: unknown): boolean {
  if (failureCount >= MAX_RETRIES) return false;
  return isProblem(error, 'network') || isProblem(error, 'internal');
}

/**
 * Creates the dashboard's query client. Any request that fails because the
 * session ended marks the user signed out, which sends every screen behind
 * `RequireSession` to the login page.
 */
export function createQueryClient(): QueryClient {
  function onError(error: unknown) {
    if (isProblem(error, 'unauthenticated')) {
      client.setQueryData(SESSION_QUERY_KEY, null);
    }
  }
  const client: QueryClient = new QueryClient({
    queryCache: new QueryCache({ onError }),
    mutationCache: new MutationCache({ onError }),
    defaultOptions: {
      queries: { retry: shouldRetry, staleTime: 10_000 },
      mutations: { retry: false },
    },
  });
  return client;
}
