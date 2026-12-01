import { type QueryClient, useQuery } from '@tanstack/react-query';
import { useApi } from '../../components/apiContext';
import type { SessionUser } from '../../domain/session';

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
    queryFn: async (): Promise<SessionUser | null> =>
      (await session.currentUser()) ?? null,
    staleTime: 60_000,
  });
}

/**
 * Records `user` as signed in and drops every other cached response, which
 * may belong to the previous user. The session query itself is updated rather
 * than removed, so every screen watching it sees the new user at once.
 */
export function replaceSession(
  queryClient: QueryClient,
  user: SessionUser,
): void {
  queryClient.removeQueries({
    predicate: (query) => query.queryKey[0] !== SESSION_QUERY_KEY[0],
  });
  queryClient.setQueryData<SessionUser | null>(SESSION_QUERY_KEY, user);
}

/**
 * Records in the cached session that the server no longer suggests a password
 * change, after the user changed the password or declined.
 */
export function clearPasswordSuggestion(queryClient: QueryClient): void {
  queryClient.setQueryData<SessionUser | null>(SESSION_QUERY_KEY, (prev) =>
    prev == null ? prev : { ...prev, passwordChangeSuggested: false },
  );
}
