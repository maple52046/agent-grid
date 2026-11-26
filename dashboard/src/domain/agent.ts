import { includesText } from './text';
import type { User } from './user';

/** A registered agent. */
export interface Agent {
  id: string;
  /** The human-readable reference `<owner username>/<name>`. */
  ref: string;
  name: string;
  description: string;
  ownerId: string;
  ownerUsername: string;
  /** The client machine serving the agent; shown to its owner and admins only. */
  clientId?: string;
  online: boolean;
  lastSeenAt?: Date;
  createdAt: Date;
}

/** A change to an agent; absent fields stay as they are. */
export interface AgentPatch {
  name?: string;
  description?: string;
}

/** Server-side restrictions on an agent listing. */
export interface AgentQuery {
  /** Only the caller's own agents. */
  mine?: boolean;
  /** Only members of this channel, given by ID or name. */
  channel?: string;
}

/**
 * The agent registry. Agents are registered by the CLI; the dashboard reads,
 * edits, and unregisters them.
 */
export interface AgentsApi {
  /** Fetches the agents the caller may see. */
  listAgents(query?: AgentQuery): Promise<Agent[]>;
  /** Fetches one agent by ID or `<username>/<name>` reference. */
  getAgent(ref: string): Promise<Agent>;
  /** Applies `patch` to an agent and returns the result. */
  updateAgent(ref: string, patch: AgentPatch): Promise<Agent>;
  /** Unregisters an agent. */
  removeAgent(ref: string): Promise<void>;
}

/** Which agents a list shows by connection status. */
export type PresenceFilter = 'all' | 'online' | 'offline';

/** The criteria of the agent list's search box and filters. */
export interface AgentFilter {
  /** Matched against name, reference, description, and owner. */
  text: string;
  presence: PresenceFilter;
  /** Only agents owned by the viewer. */
  mineOnly: boolean;
}

/** Limits of agent fields, as the server enforces them. */
export const AGENT_LIMITS = { maxDescriptionBytes: 1024 } as const;

const AGENT_NAME_PATTERN = /^[a-z0-9][a-z0-9-]{0,62}$/;

/**
 * Returns the agents that match `filter`, online agents first and then by
 * reference. `viewerId` decides which agents are the viewer's own.
 */
export function filterAgents(
  agents: readonly Agent[],
  filter: AgentFilter,
  viewerId: string,
): Agent[] {
  const text = filter.text.trim();
  return agents
    .filter((agent) => {
      if (filter.presence === 'online' && !agent.online) return false;
      if (filter.presence === 'offline' && agent.online) return false;
      if (filter.mineOnly && agent.ownerId !== viewerId) return false;
      if (text === '') return true;
      return [agent.ref, agent.description, agent.ownerUsername].some((field) =>
        includesText(field, text),
      );
    })
    .sort(compareAgents);
}

/** Orders online agents before offline ones, then by reference. */
export function compareAgents(a: Agent, b: Agent): number {
  if (a.online !== b.online) {
    return a.online ? -1 : 1;
  }
  return a.ref.localeCompare(b.ref);
}

/** Returns how many of `agents` are online. */
export function countOnline(agents: readonly Agent[]): number {
  return agents.filter((agent) => agent.online).length;
}

/** Reports whether `user` may edit or unregister `agent`. */
export function canManageAgent(agent: Agent, user: User): boolean {
  return user.role === 'admin' || agent.ownerId === user.id;
}

/**
 * Explains why `name` would be rejected as an agent name, or returns
 * `undefined` when it is acceptable.
 */
export function agentNameProblem(name: string): string | undefined {
  if (!AGENT_NAME_PATTERN.test(name)) {
    return 'Use 1–63 characters: lowercase letters, digits, or "-", starting with a letter or digit.';
  }
  return undefined;
}
