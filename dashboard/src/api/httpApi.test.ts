import { describe, expect, it, vi } from 'vitest';
import { isProblem } from '../domain/problem';
import type { FetchFunction } from './httpClient';
import { createHttpApi } from './httpApi';

const wireAgent = {
  id: 'a-1',
  ref: 'alice/shout',
  name: 'shout',
  description: 'uppercases text',
  owner_id: 'u-alice',
  owner_username: 'alice',
  client_id: 'cl-1',
  online: true,
  last_seen_at: null,
  created_at: '2026-11-01T08:00:00Z',
};

const wireMessage = {
  id: 'm-1',
  channel: 'general',
  from: 'alice/shout',
  to: 'bob/echo',
  content: 'hello',
  reply: 'HELLO',
  status: 'completed',
  correlation_id: 'corr-1',
  created_at: '2026-11-01T08:00:00Z',
  deadline_at: '2026-11-01T08:01:00Z',
  finished_at: '2026-11-01T08:00:01Z',
};

function apiAnswering(status: number, body?: unknown) {
  const fetch = vi.fn<FetchFunction>(() =>
    Promise.resolve(
      new Response(body === undefined ? null : JSON.stringify(body), {
        status,
      }),
    ),
  );
  return { api: createHttpApi({ fetch }), fetch };
}

function requestedUrl(fetch: ReturnType<typeof apiAnswering>['fetch']) {
  return fetch.mock.calls[0]?.[0];
}

describe('createHttpApi', () => {
  it('encodes the slash of an agent reference and converts the wire agent', async () => {
    const { api, fetch } = apiAnswering(200, wireAgent);

    const agent = await api.agents.getAgent('alice/shout');

    expect(requestedUrl(fetch)).toBe('/api/v1/agents/alice%2Fshout');
    expect(agent).toEqual({
      id: 'a-1',
      ref: 'alice/shout',
      name: 'shout',
      description: 'uppercases text',
      ownerId: 'u-alice',
      ownerUsername: 'alice',
      clientId: 'cl-1',
      online: true,
      lastSeenAt: undefined,
      createdAt: new Date('2026-11-01T08:00:00Z'),
    });
  });

  it('rejects an answer of the wrong shape, naming the field', async () => {
    const { api } = apiAnswering(200, {
      agents: [{ ...wireAgent, online: 'yes' }],
    });

    const error: unknown = await api.agents.listAgents({ mine: true }).then(
      () => undefined,
      (reason: unknown) => reason,
    );

    expect(isProblem(error, 'internal')).toBe(true);
    expect(error).toMatchObject({ code: 'invalid_response' });
    expect(String(error)).toContain('agents[0].online');
  });

  it('reports a missing session as no current user', async () => {
    const { api } = apiAnswering(401, {
      error: {
        kind: 'unauthenticated',
        code: 'unauthenticated',
        message: 'sign in first',
      },
    });

    await expect(api.session.currentUser()).resolves.toBeUndefined();
  });

  it('long-polls a message and keeps an unknown status readable', async () => {
    const { api, fetch } = apiAnswering(200, {
      ...wireMessage,
      status: 'exploded',
    });

    const message = await api.messages.getMessage('m-1', { waitSeconds: 20 });

    expect(requestedUrl(fetch)).toBe('/api/v1/messages/m-1?wait=20');
    expect(message.status).toBe('unknown');
    expect(message.reply).toBe('HELLO');
  });

  it('reports an unknown pairing code as no request', async () => {
    const { api, fetch } = apiAnswering(404, {
      error: { kind: 'not_found', code: 'pairing_not_found', message: 'gone' },
    });

    await expect(api.clients.getPairing('KQ7M-2XWD')).resolves.toBeUndefined();
    expect(requestedUrl(fetch)).toBe('/api/v1/pairings/KQ7M-2XWD');
  });

  it('returns the invitation when adding another owner’s agent', async () => {
    const { api } = apiAnswering(200, {
      joined: false,
      invitation: {
        id: 'i-1',
        channel_id: 'c-1',
        channel_name: 'alice/lab',
        agent_id: 'a-2',
        agent_ref: 'bob/echo',
        invited_by: 'alice',
        status: 'pending',
        incoming: false,
        created_at: '2026-11-01T08:00:00Z',
      },
    });

    const result = await api.channels.addMember('alice/lab', 'bob/echo');

    expect(result).toMatchObject({
      joined: false,
      invitation: { agentRef: 'bob/echo', status: 'pending', incoming: false },
    });
  });
});
