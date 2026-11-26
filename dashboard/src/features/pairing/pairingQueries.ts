import { useMutation, useQuery } from '@tanstack/react-query';
import { useApi } from '../../components/apiContext';

/**
 * Loads the pending pairing request shown as `code`; `null` when the code is
 * unknown or expired. It is read once: after a decision the request is
 * gone, and refetching would replace what the user just saw.
 */
export function usePairing(code: string) {
  const { clients } = useApi();
  return useQuery({
    queryKey: ['pairing', code],
    queryFn: async () => (await clients.getPairing(code)) ?? null,
    enabled: code !== '',
    staleTime: Infinity,
    refetchOnWindowFocus: false,
    retry: false,
  });
}

/** Approves or denies a pairing request. */
export function useDecidePairing() {
  const { clients } = useApi();
  return useMutation({
    mutationFn: ({ code, approve }: { code: string; approve: boolean }) =>
      clients.decidePairing(code, approve),
  });
}
