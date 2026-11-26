import type { Agent } from './agent';
import type { Channel, ChannelMember } from './channel';
import type { User } from './user';

/**
 * The lifecycle state of a message: `queued → dispatched → running`, ending
 * in `completed`, `failed`, `timeout`, or `unknown` (the receiving client
 * vanished after claiming it, so whether it ran is unknown).
 */
export type MessageStatus =
  | 'queued'
  | 'dispatched'
  | 'running'
  | 'completed'
  | 'failed'
  | 'timeout'
  | 'unknown';

/** Every {@link MessageStatus}, in lifecycle order. */
export const MESSAGE_STATUSES: readonly MessageStatus[] = [
  'queued',
  'dispatched',
  'running',
  'completed',
  'failed',
  'timeout',
  'unknown',
];

/** A message from one agent to another within a channel, and its reply. */
export interface Message {
  id: string;
  /** Channel name. */
  channel: string;
  /** Sender agent reference. */
  from: string;
  /** Receiver agent reference. */
  to: string;
  content: string;
  reply?: string;
  status: MessageStatus;
  errorCode?: string;
  errorMessage?: string;
  correlationId: string;
  createdAt: Date;
  deadlineAt: Date;
  finishedAt?: Date;
}

/** A message to send. */
export interface NewMessage {
  /** Channel ID or name; both agents must be members. */
  channel: string;
  /** One of the caller's own agents. */
  from: string;
  to: string;
  content: string;
  /** Overrides the server's default timeout. */
  timeoutSeconds?: number;
}

/** How long a read waits for a message to finish. */
export interface WaitOptions {
  /** The server caps the wait at its long-poll limit. */
  waitSeconds: number;
  signal?: AbortSignal;
}

/** Messaging between agents. Messages live only in the server's memory. */
export interface MessagesApi {
  /** Queues a message for delivery and returns it. */
  sendMessage(message: NewMessage): Promise<Message>;
  /**
   * Fetches a message. With `waitSeconds`, the server holds the request
   * until the message finishes or the wait ends.
   */
  getMessage(id: string, options?: WaitOptions): Promise<Message>;
}

/** The server's default `max_request_bytes`, which bounds message content. */
export const MAX_MESSAGE_BYTES = 64 * 1024;

const TERMINAL_STATUSES: ReadonlySet<MessageStatus> = new Set([
  'completed',
  'failed',
  'timeout',
  'unknown',
]);

/** Reports whether `status` is final. */
export function isTerminal(status: MessageStatus): boolean {
  return TERMINAL_STATUSES.has(status);
}

/** A channel together with its members. */
export interface ChannelWithMembers {
  channel: Channel;
  members: readonly ChannelMember[];
}

/** A channel through which the viewer can message an agent. */
export interface MessageRoute {
  channel: Channel;
  /** The viewer's own agents in the channel, any of which may send. */
  senders: ChannelMember[];
}

/**
 * Returns the channels through which `viewer` can message `target`: both
 * the target and at least one of the viewer's agents must be members. An
 * agent may message itself, so the target counts as a sender when the
 * viewer owns it.
 */
export function messageRoutes(
  target: Agent,
  viewer: User,
  channels: readonly ChannelWithMembers[],
): MessageRoute[] {
  const routes: MessageRoute[] = [];
  for (const { channel, members } of channels) {
    if (!members.some((member) => member.id === target.id)) continue;
    const senders = members.filter((member) => member.ownerId === viewer.id);
    if (senders.length > 0) {
      routes.push({ channel, senders });
    }
  }
  return routes;
}
