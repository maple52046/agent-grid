import { useQueries } from '@tanstack/react-query';
import { useApi } from '../../components/apiContext';
import type { Agent } from '../../domain/agent';
import {
  type ChannelWithMembers,
  type MessageRoute,
  messageRoutes,
} from '../../domain/message';
import { channelKeys, useChannels } from '../channels/channelQueries';
import { useCurrentUser } from '../session/currentUser';

/** The channels through which the user can message an agent. */
export interface MessageRoutes {
  routes: MessageRoute[];
  isPending: boolean;
  error: unknown;
}

/**
 * Finds the channels the user can message `target` through, by reading the
 * members of every channel the user takes part in. A channel whose members
 * cannot be read is left out.
 */
export function useMessageRoutes(target: Agent): MessageRoutes {
  const user = useCurrentUser();
  const { channels } = useApi();
  const related = useChannels({ related: true });
  const memberLists = useQueries({
    queries: (related.data ?? []).map((channel) => ({
      queryKey: channelKeys.members(channel.name),
      queryFn: () => channels.listMembers(channel.name),
    })),
  });

  const withMembers: ChannelWithMembers[] = [];
  (related.data ?? []).forEach((channel, index) => {
    const members = memberLists[index]?.data;
    if (members !== undefined) withMembers.push({ channel, members });
  });

  return {
    routes: messageRoutes(target, user, withMembers),
    isPending: related.isPending || memberLists.some((list) => list.isPending),
    error: related.data === undefined ? related.error : null,
  };
}
