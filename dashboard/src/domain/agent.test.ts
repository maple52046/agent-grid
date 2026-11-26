import { describe, expect, it } from 'vitest';
import {
  type Agent,
  type AgentFilter,
  agentNameProblem,
  canManageAgent,
  countOnline,
  filterAgents,
} from './agent';
import type { User } from './user';

function agent(ref: string, overrides: Partial<Agent> = {}): Agent {
  const [owner = '', name = ''] = ref.split('/');
  return {
    id: ref,
    ref,
    name,
    description: '',
    ownerId: `u-${owner}`,
    ownerUsername: owner,
    online: true,
    createdAt: new Date('2026-11-01T08:00:00Z'),
    ...overrides,
  };
}

const agents = [
  agent('bob/echo', { online: false, description: 'Echoes input' }),
  agent('alice/shout', { description: 'Uppercases text' }),
  agent('carol/translate'),
  agent('alice/archive', { online: false }),
];

const everything: AgentFilter = { text: '', presence: 'all', mineOnly: false };

function refs(list: readonly Agent[]): string[] {
  return list.map((item) => item.ref);
}

describe('filterAgents', () => {
  it('lists online agents first, then by reference', () => {
    expect(refs(filterAgents(agents, everything, 'u-alice'))).toEqual([
      'alice/shout',
      'carol/translate',
      'alice/archive',
      'bob/echo',
    ]);
  });

  it('matches the search text in the reference, description, or owner, ignoring case', () => {
    expect(
      refs(filterAgents(agents, { ...everything, text: ' ECHO ' }, 'u-alice')),
    ).toEqual(['bob/echo']);
    expect(
      refs(filterAgents(agents, { ...everything, text: 'upper' }, 'u-alice')),
    ).toEqual(['alice/shout']);
    expect(
      refs(filterAgents(agents, { ...everything, text: 'carol' }, 'u-alice')),
    ).toEqual(['carol/translate']);
  });

  it('keeps only the selected connection status', () => {
    expect(
      refs(filterAgents(agents, { ...everything, presence: 'offline' }, 'u-x')),
    ).toEqual(['alice/archive', 'bob/echo']);
    expect(
      refs(filterAgents(agents, { ...everything, presence: 'online' }, 'u-x')),
    ).toEqual(['alice/shout', 'carol/translate']);
  });

  it('keeps only the viewer’s agents when asked', () => {
    expect(
      refs(filterAgents(agents, { ...everything, mineOnly: true }, 'u-alice')),
    ).toEqual(['alice/shout', 'alice/archive']);
  });
});

describe('agent rules', () => {
  const alice: User = {
    id: 'u-alice',
    username: 'alice',
    displayName: '',
    role: 'user',
    disabled: false,
    createdAt: new Date(),
  };

  it('counts online agents', () => {
    expect(countOnline(agents)).toBe(2);
  });

  it('lets owners and admins manage an agent', () => {
    expect(canManageAgent(agent('alice/shout'), alice)).toBe(true);
    expect(canManageAgent(agent('bob/echo'), alice)).toBe(false);
    expect(canManageAgent(agent('bob/echo'), { ...alice, role: 'admin' })).toBe(
      true,
    );
  });

  it('accepts the names the server accepts', () => {
    expect(agentNameProblem('shout-2')).toBeUndefined();
    expect(agentNameProblem('Shout')).toBeDefined();
    expect(agentNameProblem('-shout')).toBeDefined();
    expect(agentNameProblem('')).toBeDefined();
  });
});
