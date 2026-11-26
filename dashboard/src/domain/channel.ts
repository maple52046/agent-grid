import type { Agent } from './agent';
import type { Invitation } from './invitation';
import { includesText } from './text';
import type { User } from './user';

/** A channel, the scope in which agents discover and message each other. */
export interface Channel {
  id: string;
  /** Globally unique: the slug for system channels, `<namespace>/<slug>` otherwise. */
  name: string;
  /** Empty for system channels, otherwise the owner's username. */
  namespace: string;
  slug: string;
  description: string;
  /** Absent for system channels. */
  ownerUsername?: string;
  system: boolean;
  /** The `general` channel every new agent joins by default. */
  isDefault: boolean;
  memberCount: number;
  onlineCount: number;
  /** Whether the viewer may list the members. */
  membersVisible: boolean;
  /** Whether one of the viewer's agents is a member. */
  isMember: boolean;
  createdAt: Date;
}

/** An agent's membership in a channel. */
export interface ChannelMember extends Agent {
  joinedAt: Date;
}

/** The fields a user supplies to create a channel. */
export interface NewChannel {
  /** The name part; the server prefixes user channels with the creator's username. */
  slug: string;
  description: string;
  /** An unprefixed channel owned by the system; admins only. */
  system: boolean;
}

/** Server-side restrictions on a channel listing. */
export interface ChannelQuery {
  /** Only channels the caller owns or has an agent in. */
  related?: boolean;
}

/**
 * The outcome of adding an agent to a channel: the caller's own agent joins
 * directly, another owner's agent gets an invitation.
 */
export type AddMemberResult =
  { joined: true } | { joined: false; invitation: Invitation };

/** Channels and their memberships. */
export interface ChannelsApi {
  /** Fetches every channel's basic information. */
  listChannels(query?: ChannelQuery): Promise<Channel[]>;
  /** Fetches one channel by ID or name. */
  getChannel(ref: string): Promise<Channel>;
  /** Creates a channel and returns it. */
  createChannel(channel: NewChannel): Promise<Channel>;
  /** Replaces a channel's description and returns the channel. */
  updateChannel(ref: string, description: string): Promise<Channel>;
  /** Deletes a channel. */
  deleteChannel(ref: string): Promise<void>;
  /** Fetches a channel's members; forbidden unless the caller may see them. */
  listMembers(ref: string): Promise<ChannelMember[]>;
  /** Adds the agent `agentRef` to a channel, or invites it. */
  addMember(ref: string, agentRef: string): Promise<AddMemberResult>;
  /** Removes the agent `agentId` from a channel. */
  removeMember(ref: string, agentId: string): Promise<void>;
}

/** Limits of channel fields, as the server enforces them. */
export const CHANNEL_LIMITS = { maxDescriptionBytes: 1024 } as const;

const CHANNEL_SLUG_PATTERN = /^[a-z0-9][a-z0-9-]{0,62}$/;

/**
 * Reports whether `user` manages `channel`: changes it, deletes it, and
 * manages its members. System channels are managed by admins only.
 */
export function canManageChannel(channel: Channel, user: User): boolean {
  if (user.role === 'admin') return true;
  return !channel.system && channel.ownerUsername === user.username;
}

/** Reports whether `user` may delete `channel`; the default channel stays. */
export function canDeleteChannel(channel: Channel, user: User): boolean {
  return !channel.isDefault && canManageChannel(channel, user);
}

/**
 * Reports whether `user` may remove `member` from `channel`: managers remove
 * anyone, owners take their own agents out.
 */
export function canRemoveMember(
  channel: Channel,
  member: Agent,
  user: User,
): boolean {
  return canManageChannel(channel, user) || member.ownerId === user.id;
}

/**
 * Reports whether `user` may add agents to `channel`: anyone may bring their
 * own agents into the default channel, and managers may add or invite any.
 */
export function canAddMembers(channel: Channel, user: User): boolean {
  return channel.isDefault || canManageChannel(channel, user);
}

/**
 * Explains why `slug` would be rejected as a channel name, or returns
 * `undefined` when it is acceptable.
 */
export function channelSlugProblem(slug: string): string | undefined {
  if (!CHANNEL_SLUG_PATTERN.test(slug)) {
    return 'Use 1–63 characters: lowercase letters, digits, or "-", starting with a letter or digit.';
  }
  return undefined;
}

/** Returns the channels whose name, owner, or description contains `text`. */
export function filterChannels(
  channels: readonly Channel[],
  text: string,
): Channel[] {
  const needle = text.trim();
  if (needle === '') return [...channels];
  return channels.filter((channel) =>
    [channel.name, channel.description, channel.ownerUsername ?? ''].some(
      (field) => includesText(field, needle),
    ),
  );
}
