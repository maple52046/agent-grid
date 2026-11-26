import { describe, expect, it, vi } from 'vitest';
import { Problem } from '../domain/problem';
import { ApiError } from './apiError';
import { type FetchFunction, HttpClient } from './httpClient';

function jsonResponse(status: number, body: unknown): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  });
}

function clientAnswering(response: Response) {
  const fetch = vi.fn<FetchFunction>(() => Promise.resolve(response));
  return { http: new HttpClient({ fetch }), fetch };
}

function clientFailing(reason: Error) {
  const fetch = vi.fn<FetchFunction>(() => Promise.reject(reason));
  return { http: new HttpClient({ fetch }), fetch };
}

async function failure(promise: Promise<unknown>): Promise<unknown> {
  try {
    await promise;
  } catch (error) {
    return error;
  }
  throw new Error('expected the request to fail');
}

describe('HttpClient', () => {
  it('sends JSON with the session cookie and leaves out unset query values', async () => {
    const { http, fetch } = clientAnswering(jsonResponse(200, { ok: true }));

    const body = await http.request('POST', '/api/v1/agents', {
      query: { mine: 'true', channel: undefined },
      body: { name: 'shout' },
    });

    expect(body).toEqual({ ok: true });
    const [url, init] = fetch.mock.calls[0] ?? [];
    expect(url).toBe('/api/v1/agents?mine=true');
    expect(init?.method).toBe('POST');
    expect(init?.credentials).toBe('same-origin');
    expect(init?.body).toBe('{"name":"shout"}');
    const headers = new Headers(init?.headers);
    expect(headers.get('Content-Type')).toBe('application/json');
    expect(headers.get('Accept')).toBe('application/json');
  });

  it('turns the server error body into an ApiError with kind, code, and status', async () => {
    const { http } = clientAnswering(
      jsonResponse(409, {
        error: {
          kind: 'unavailable',
          code: 'agent_offline',
          message: 'agent bob/echo is offline',
        },
      }),
    );

    const error = await failure(http.request('POST', '/api/v1/messages'));

    expect(error).toBeInstanceOf(ApiError);
    expect(error).toBeInstanceOf(Problem);
    expect(error).toMatchObject({
      status: 409,
      kind: 'unavailable',
      code: 'agent_offline',
      message: 'agent bob/echo is offline',
    });
  });

  it('falls back to the status when the error body is not the server format', async () => {
    const { http } = clientAnswering(
      new Response('<h1>Forbidden</h1>', { status: 403 }),
    );

    const error = await failure(http.request('GET', '/api/v1/users'));

    expect(error).toMatchObject({
      status: 403,
      kind: 'forbidden',
      code: 'http_403',
    });
  });

  it('reports a proxy answer for a stopped server as a network problem', async () => {
    const { http } = clientAnswering(new Response('', { status: 502 }));

    const error = await failure(http.request('GET', '/api/v1/agents'));

    expect(error).toMatchObject({ status: 502, kind: 'network' });
  });

  it('reports an unreachable server as a network problem', async () => {
    const { http } = clientFailing(new TypeError('Failed to fetch'));

    const error = await failure(http.request('GET', '/api/v1/agents'));

    expect(error).toBeInstanceOf(ApiError);
    expect(error).toMatchObject({
      status: 0,
      kind: 'network',
      code: 'network_error',
    });
  });

  it('rethrows an aborted request unchanged', async () => {
    const abort = new DOMException('The operation was aborted.', 'AbortError');
    const controller = new AbortController();
    controller.abort(abort);
    const { http } = clientFailing(abort);

    const error = await failure(
      http.request('GET', '/api/v1/messages/m-1', {
        signal: controller.signal,
      }),
    );

    expect(error).toBe(abort);
  });

  it('returns undefined for 204 No Content', async () => {
    const { http } = clientAnswering(new Response(null, { status: 204 }));

    await expect(
      http.request('DELETE', '/api/v1/agents/a-1'),
    ).resolves.toBeUndefined();
  });

  it('rejects a successful answer that is not JSON', async () => {
    const { http } = clientAnswering(
      new Response('<!doctype html>', { status: 200 }),
    );

    const error = await failure(http.request('GET', '/api/v1/agents'));

    expect(error).toMatchObject({ kind: 'internal', code: 'invalid_response' });
  });
});
