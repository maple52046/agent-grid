import { useQuery } from '@tanstack/react-query';
import { useApi } from './apiContext';

/** The query key of the server information. */
export const SERVER_INFO_QUERY_KEY = ['server-info'] as const;

/**
 * Loads the server's version, limits, and whether self sign-up is open. It
 * needs no session, so the sign-in page can use it.
 */
export function useServerInfo() {
  const { server } = useApi();
  return useQuery({
    queryKey: SERVER_INFO_QUERY_KEY,
    queryFn: () => server.getServerInfo(),
    staleTime: 5 * 60_000,
  });
}
