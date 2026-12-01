import type { Agent } from '../domain/agent';
import type { Channel, ChannelMember } from '../domain/channel';
import type { Invitation } from '../domain/invitation';
import type { Message } from '../domain/message';
import type { ServerInfo } from '../domain/serverInfo';
import type { SessionUser } from '../domain/session';

const CREATED_AT = new Date('2026-11-01T08:00:00Z');

/** Returns the default server information, with `overrides` applied. */
export function makeServerInfo(
  overrides: Partial<ServerInfo> = {},
): ServerInfo {
  return {
    version: 'test',
    time: CREATED_AT,
    limits: {
      concurrencyPerAgent: 2,
      pendingPerAgent: 16,
      defaultTimeoutSeconds: 300,
      maxTimeoutSeconds: 1800,
      longPollSeconds: 20,
      heartbeatSeconds: 15,
      offlineAfterSeconds: 45,
      maxRequestBytes: 65536,
      maxResultBytes: 1048576,
    },
    signupEnabled: false,
    ...overrides,
  };
}

/**
 * Returns a regular, enabled user named alice, with `overrides` applied. It
 * serves both as a listed user and as the signed-in user.
 */
export function makeUser(overrides: Partial<SessionUser> = {}): SessionUser {
  return {
    id: 'u-alice',
    username: 'alice',
    displayName: '',
    role: 'user',
    disabled: false,
    createdAt: CREATED_AT,
    passwordChangeSuggested: false,
    ...overrides,
  };
}

/**
 * Returns an online agent alice/shout, with `overrides` applied. The
 * reference follows the owner and name unless `overrides` sets it.
 */
export function makeAgent(overrides: Partial<Agent> = {}): Agent {
  const name = overrides.name ?? 'shout';
  const ownerUsername = overrides.ownerUsername ?? 'alice';
  return {
    id: `a-${ownerUsername}-${name}`,
    ref: `${ownerUsername}/${name}`,
    name,
    description: '',
    ownerId: `u-${ownerUsername}`,
    ownerUsername,
    online: true,
    lastSeenAt: CREATED_AT,
    createdAt: CREATED_AT,
    ...overrides,
  };
}

/** Returns `agent` as a channel member. */
export function makeMember(agent: Agent): ChannelMember {
  return { ...agent, joinedAt: CREATED_AT };
}

/** Returns the default system channel `general`, with `overrides` applied. */
export function makeChannel(overrides: Partial<Channel> = {}): Channel {
  return {
    id: 'c-general',
    name: 'general',
    namespace: '',
    slug: 'general',
    description: '',
    system: true,
    isDefault: true,
    memberCount: 0,
    onlineCount: 0,
    membersVisible: true,
    isMember: true,
    createdAt: CREATED_AT,
    ...overrides,
  };
}

/** Returns a queued message from alice/shout to bob/echo, with `overrides` applied. */
export function makeMessage(overrides: Partial<Message> = {}): Message {
  return {
    id: 'm-1',
    channel: 'general',
    from: 'alice/shout',
    to: 'bob/echo',
    content: 'hello',
    status: 'queued',
    correlationId: 'corr-1',
    createdAt: CREATED_AT,
    deadlineAt: new Date(CREATED_AT.getTime() + 60_000),
    ...overrides,
  };
}

/** Returns a pending invitation sent to alice, with `overrides` applied. */
export function makeInvitation(
  overrides: Partial<Invitation> = {},
): Invitation {
  return {
    id: 'i-1',
    channelId: 'c-bob-lab',
    channelName: 'bob/lab',
    agentId: 'a-alice-shout',
    agentRef: 'alice/shout',
    invitedBy: 'bob',
    status: 'pending',
    incoming: true,
    createdAt: CREATED_AT,
    ...overrides,
  };
}
