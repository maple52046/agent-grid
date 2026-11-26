import { ApiError, errorFromResponse } from './apiError';

/** The signature of `fetch`, injectable so tests never reach the network. */
export type FetchFunction = (
  url: string,
  init: RequestInit,
) => Promise<Response>;

/** Options of {@link HttpClient}. */
export interface HttpClientOptions {
  /** Prefixed to every path; empty for the page's own origin. */
  baseUrl?: string;
  fetch?: FetchFunction;
}

/** Options of one request. */
export interface RequestOptions {
  /** Query parameters; `undefined` values are left out. */
  query?: Record<string, string | undefined>;
  /** Sent as JSON. */
  body?: unknown;
  signal?: AbortSignal;
}

/**
 * Sends JSON requests to the AgentGrid API with the dashboard's session
 * cookie, and turns every failure into an {@link ApiError}.
 */
export class HttpClient {
  private readonly baseUrl: string;
  private readonly fetchFunction: FetchFunction;

  constructor(options: HttpClientOptions = {}) {
    this.baseUrl = options.baseUrl ?? '';
    this.fetchFunction =
      options.fetch ?? ((url, init) => globalThis.fetch(url, init));
  }

  /**
   * Sends a request and returns the parsed JSON body, or `undefined` when the
   * server answers 204 No Content. An aborted request rejects with the
   * signal's `AbortError` unchanged.
   */
  async request(
    method: string,
    path: string,
    options: RequestOptions = {},
  ): Promise<unknown> {
    const headers = new Headers({ Accept: 'application/json' });
    const init: RequestInit = {
      method,
      headers,
      // The server issues the session cookie for its own origin, which also
      // serves the dashboard; nothing is sent to other origins.
      credentials: 'same-origin',
      signal: options.signal ?? null,
    };
    if (options.body !== undefined) {
      headers.set('Content-Type', 'application/json');
      init.body = JSON.stringify(options.body);
    }

    let response: Response;
    try {
      response = await this.fetchFunction(this.url(path, options.query), init);
    } catch (error) {
      if (options.signal?.aborted === true) {
        throw error;
      }
      throw new ApiError(
        0,
        'network',
        'network_error',
        'Cannot reach the AgentGrid server.',
      );
    }

    if (response.status === 204) return undefined;
    const body = await readJson(response);
    if (!response.ok) {
      throw errorFromResponse(response.status, body);
    }
    if (body === undefined) {
      throw new ApiError(
        response.status,
        'internal',
        'invalid_response',
        'The server sent a response that is not JSON.',
      );
    }
    return body;
  }

  private url(path: string, query?: Record<string, string | undefined>) {
    const params = new URLSearchParams();
    for (const [key, value] of Object.entries(query ?? {})) {
      if (value !== undefined) params.set(key, value);
    }
    const search = params.toString();
    return `${this.baseUrl}${path}${search === '' ? '' : `?${search}`}`;
  }
}

/** Returns the parsed JSON body of `response`, or `undefined` when it is not JSON. */
async function readJson(response: Response): Promise<unknown> {
  const text = await response.text();
  if (text === '') return undefined;
  try {
    const body: unknown = JSON.parse(text);
    return body;
  } catch {
    // A non-JSON body (an HTML error page from a proxy, for example) is
    // reported through the status instead.
    return undefined;
  }
}
