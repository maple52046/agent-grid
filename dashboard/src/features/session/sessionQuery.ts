import { useQuery } from '@tanstack/react-query';
import { useApi } from '../../components/apiContext';
import type { User } from '../../domain/user';

/**
 * The query key of the signed-in user. Its data is the user, or `null` when
 * no session is active.
 */
export const SESSION_QUERY_KEY = ['session'] as const;

/** Loads the signed-in user, `null` when signed out. */
export function useSessionQuery() {
  const { session } = useApi();
  return useQuery({
    queryKey: SESSION_QUERY_KEY,
    queryFn: async (): Promise<User | null> =>
      (await session.currentUser()) ?? null,
    staleTime: 60_000,
  });
}
