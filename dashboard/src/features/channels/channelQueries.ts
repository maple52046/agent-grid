import {
  type Query,
  useMutation,
  useQuery,
  useQueryClient,
} from '@tanstack/react-query';
import { useApi } from '../../components/apiContext';
import type { ChannelQuery, NewChannel } from '../../domain/channel';
import { agentKeys } from '../agents/agentQueries';

const MEMBERSHIP_REFRESH_MS = 30_000;

/** Query keys of channel data; `channelKeys.all` covers every channel query. */
export const channelKeys = {
  all: ['channels'] as const,
  list: (query: ChannelQuery) => ['channels', 'list', query] as const,
  detail: (ref: string) => ['channels', 'detail', ref] as const,
  members: (ref: string) => ['channels', 'members', ref] as const,
};

/** Query keys of invitations. */
export const invitationKeys = {
  all: ['invitations'] as const,
  pending: ['invitations', 'pending'] as const,
};

/** Loads every channel's basic information. */
export function useChannels(query: ChannelQuery = {}) {
  const { channels } = useApi();
  return useQuery({
    queryKey: channelKeys.list(query),
    queryFn: () => channels.listChannels(query),
    refetchInterval: MEMBERSHIP_REFRESH_MS,
  });
}

/** Loads one channel by ID or name. */
export function useChannel(ref: string) {
  const { channels } = useApi();
  return useQuery({
    queryKey: channelKeys.detail(ref),
    queryFn: () => channels.getChannel(ref),
    refetchInterval: MEMBERSHIP_REFRESH_MS,
  });
}

/** Loads a channel's members when the user may see them. */
export function useChannelMembers(ref: string, enabled: boolean) {
  const { channels } = useApi();
  return useQuery({
    queryKey: channelKeys.members(ref),
    queryFn: () => channels.listMembers(ref),
    enabled,
    refetchInterval: MEMBERSHIP_REFRESH_MS,
  });
}

/** Loads the pending invitations sent by or addressed to the user. */
export function usePendingInvitations() {
  const { invitations } = useApi();
  return useQuery({
    queryKey: invitationKeys.pending,
    queryFn: () => invitations.listInvitations('pending'),
    refetchInterval: MEMBERSHIP_REFRESH_MS,
  });
}

// Membership changes move counts on channels, the agent list's
// shared-channel visibility, and invitations, so all of them refresh. The
// queries of a deleted channel are skipped: its page is about to close, and
// refetching them would only answer 404.
function useInvalidateMemberships() {
  const queryClient = useQueryClient();
  return (deletedRef?: string) =>
    Promise.all([
      queryClient.invalidateQueries({
        queryKey: channelKeys.all,
        predicate: (query: Query) =>
          deletedRef === undefined || query.queryKey[2] !== deletedRef,
      }),
      queryClient.invalidateQueries({ queryKey: agentKeys.all }),
      queryClient.invalidateQueries({ queryKey: invitationKeys.all }),
    ]);
}

/** Creates a channel. */
export function useCreateChannel() {
  const { channels } = useApi();
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (channel: NewChannel) => channels.createChannel(channel),
    onSuccess: () =>
      queryClient.invalidateQueries({ queryKey: channelKeys.all }),
  });
}

/** Replaces a channel's description. */
export function useUpdateChannel() {
  const { channels } = useApi();
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: ({ ref, description }: { ref: string; description: string }) =>
      channels.updateChannel(ref, description),
    onSuccess: () =>
      queryClient.invalidateQueries({ queryKey: channelKeys.all }),
  });
}

/** Deletes a channel. */
export function useDeleteChannel() {
  const { channels } = useApi();
  const invalidate = useInvalidateMemberships();
  return useMutation({
    mutationFn: (ref: string) => channels.deleteChannel(ref),
    onSuccess: (_, ref) => invalidate(ref),
  });
}

/** Adds an agent to a channel, or invites it. */
export function useAddMember() {
  const { channels } = useApi();
  const invalidate = useInvalidateMemberships();
  return useMutation({
    mutationFn: ({ ref, agentRef }: { ref: string; agentRef: string }) =>
      channels.addMember(ref, agentRef),
    onSuccess: () => invalidate(),
  });
}

/** Removes an agent from a channel. */
export function useRemoveMember() {
  const { channels } = useApi();
  const invalidate = useInvalidateMemberships();
  return useMutation({
    mutationFn: ({ ref, agentId }: { ref: string; agentId: string }) =>
      channels.removeMember(ref, agentId),
    onSuccess: () => invalidate(),
  });
}

/** Accepts, declines, or cancels an invitation. */
export function useDecideInvitation() {
  const { invitations } = useApi();
  const invalidate = useInvalidateMemberships();
  return useMutation({
    mutationFn: ({ id, accept }: { id: string; accept: boolean }) =>
      accept
        ? invitations.acceptInvitation(id)
        : invitations.declineInvitation(id),
    onSuccess: () => invalidate(),
  });
}
