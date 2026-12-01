import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useApi } from '../../components/apiContext';
import type { SessionUser } from '../../domain/session';
import { SESSION_QUERY_KEY } from '../session/sessionQuery';

const CLIENTS_KEY = ['clients'] as const;

/** Loads the user's client machines. */
export function useClients() {
  const { clients } = useApi();
  return useQuery({
    queryKey: CLIENTS_KEY,
    queryFn: () => clients.listClients(),
    refetchInterval: 15_000,
  });
}

/** Revokes a client's credential. */
export function useRevokeClient() {
  const { clients } = useApi();
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (id: string) => clients.revokeClient(id),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: CLIENTS_KEY }),
  });
}

/** Creates a one-time pairing token. */
export function useCreatePairingToken() {
  const { clients } = useApi();
  return useMutation({ mutationFn: () => clients.createPairingToken() });
}

/** Changes the signed-in user's display name. */
export function useUpdateProfile() {
  const { session } = useApi();
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (displayName: string) => session.updateProfile(displayName),
    onSuccess: (user) => {
      queryClient.setQueryData<SessionUser | null>(SESSION_QUERY_KEY, (prev) =>
        prev == null ? prev : { ...prev, ...user },
      );
    },
  });
}
