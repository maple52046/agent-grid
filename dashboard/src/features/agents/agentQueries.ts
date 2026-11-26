import {
  type Query,
  useMutation,
  useQuery,
  useQueryClient,
} from '@tanstack/react-query';
import { useApi } from '../../components/apiContext';
import type { AgentPatch, AgentQuery } from '../../domain/agent';

// Presence changes as clients connect and drop; the server marks an agent
// offline after missing heartbeats, so polling at that pace keeps the badges
// honest without a push channel.
const PRESENCE_REFRESH_MS = 15_000;

/** Query keys of agent data; `agentKeys.all` covers every agent query. */
export const agentKeys = {
  all: ['agents'] as const,
  list: (query: AgentQuery) => ['agents', 'list', query] as const,
  detail: (ref: string) => ['agents', 'detail', ref] as const,
};

/** Loads the agents the user may see. */
export function useAgents(query: AgentQuery = {}) {
  const { agents } = useApi();
  return useQuery({
    queryKey: agentKeys.list(query),
    queryFn: () => agents.listAgents(query),
    refetchInterval: PRESENCE_REFRESH_MS,
  });
}

/** Loads one agent by ID or reference. */
export function useAgent(ref: string) {
  const { agents } = useApi();
  return useQuery({
    queryKey: agentKeys.detail(ref),
    queryFn: () => agents.getAgent(ref),
    refetchInterval: PRESENCE_REFRESH_MS,
  });
}

// After a rename or removal the agent's page under the old reference is
// about to close; refetching it would only answer 404.
function exceptDetail(ref: string) {
  return (query: Query) =>
    !(query.queryKey[1] === 'detail' && query.queryKey[2] === ref);
}

/** Edits an agent's name or description. */
export function useUpdateAgent() {
  const { agents } = useApi();
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: ({ ref, patch }: { ref: string; patch: AgentPatch }) =>
      agents.updateAgent(ref, patch),
    onSuccess: (updated, { ref }) => {
      queryClient.setQueryData(agentKeys.detail(updated.ref), updated);
      return queryClient.invalidateQueries({
        queryKey: agentKeys.all,
        predicate: exceptDetail(ref),
      });
    },
  });
}

/** Unregisters an agent. */
export function useRemoveAgent() {
  const { agents } = useApi();
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (ref: string) => agents.removeAgent(ref),
    onSuccess: (_, ref) =>
      queryClient.invalidateQueries({
        queryKey: agentKeys.all,
        predicate: exceptDetail(ref),
      }),
  });
}
