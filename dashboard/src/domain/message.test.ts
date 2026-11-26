import { describe, expect, it } from 'vitest';
import type { Agent } from './agent';
import type { Channel, ChannelMember } from './channel';
import { type ChannelWithMembers, isTerminal, messageRoutes } from './message';
import type { User } from './user';

const created = new Date('2026-11-01T08:00:00Z');

function member(ref: string): ChannelMember {
  const [owner = '', name = ''] = ref.split('/');
  return {
    id: ref,
    ref,
    name,
    description: '',
    ownerId: `u-${owner}`,
    ownerUsername: owner,
    online: true,
    createdAt: created,
    joinedAt: created,
  };
}

function channel(name: string, members: ChannelMember[]): ChannelWithMembers {
  const value: Channel = {
    id: `c-${name}`,
    name,
    namespace: '',
    slug: name,
    description: '',
    system: true,
    isDefault: false,
    memberCount: members.length,
    onlineCount: members.length,
    membersVisible: true,
    isMember: true,
    createdAt: created,
  };
  return { channel: value, members };
}

const alice: User = {
  id: 'u-alice',
  username: 'alice',
  displayName: '',
  role: 'user',
  disabled: false,
  createdAt: created,
};

describe('messageRoutes', () => {
  const echo: Agent = member('bob/echo');

  it('offers the channels shared by the target and the viewer’s agents', () => {
    const routes = messageRoutes(echo, alice, [
      channel('general', [member('bob/echo'), member('alice/shout')]),
      channel('lab', [member('bob/echo'), member('carol/translate')]),
      channel('ops', [member('alice/shout'), member('alice/archive')]),
    ]);

    expect(routes.map((route) => route.channel.name)).toEqual(['general']);
    expect(routes[0]?.senders.map((sender) => sender.ref)).toEqual([
      'alice/shout',
    ]);
  });

  it('lets the viewer’s own agent message itself', () => {
    const shout = member('alice/shout');

    const routes = messageRoutes(shout, alice, [channel('general', [shout])]);

    expect(routes[0]?.senders.map((sender) => sender.ref)).toEqual([
      'alice/shout',
    ]);
  });
});

describe('isTerminal', () => {
  it('treats only final statuses as terminal', () => {
    expect(isTerminal('queued')).toBe(false);
    expect(isTerminal('running')).toBe(false);
    expect(isTerminal('completed')).toBe(true);
    expect(isTerminal('timeout')).toBe(true);
    expect(isTerminal('unknown')).toBe(true);
  });
});
