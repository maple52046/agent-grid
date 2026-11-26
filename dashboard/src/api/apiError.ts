import { Problem, type ProblemKind } from '../domain/problem';

/** A failed API request, carrying the HTTP status. */
export class ApiError extends Problem {
  /** The HTTP status, or 0 when no response arrived. */
  readonly status: number;

  constructor(
    status: number,
    kind: ProblemKind,
    code: string,
    message: string,
  ) {
    super(kind, code, message);
    this.name = 'ApiError';
    this.status = status;
  }
}

const SERVER_KINDS: ReadonlySet<string> = new Set<ProblemKind>([
  'invalid',
  'unauthenticated',
  'forbidden',
  'not_found',
  'conflict',
  'unavailable',
  'busy',
  'too_large',
  'internal',
]);

/** Returns the problem kind of an HTTP status, for answers without an error body. */
function kindOfStatus(status: number): ProblemKind {
  switch (status) {
    case 400:
      return 'invalid';
    case 401:
      return 'unauthenticated';
    case 403:
      return 'forbidden';
    case 404:
      return 'not_found';
    case 409:
      return 'conflict';
    case 413:
      return 'too_large';
    case 429:
      return 'busy';
    // A proxy in front of the server (the Vite dev server, a load balancer)
    // answers these when the server itself is down.
    case 502:
    case 503:
    case 504:
      return 'network';
    default:
      return 'internal';
  }
}

function isServerKind(kind: string): kind is ProblemKind {
  return SERVER_KINDS.has(kind);
}

/**
 * Builds the error for a non-2xx answer from its status and parsed body. The
 * server's body is `{"error": {"kind", "code", "message"}}`; anything else
 * falls back to the status.
 */
export function errorFromResponse(status: number, body: unknown): ApiError {
  const detail: unknown =
    typeof body === 'object' && body !== null
      ? Reflect.get(body, 'error')
      : undefined;
  if (typeof detail === 'object' && detail !== null) {
    const kind: unknown = Reflect.get(detail, 'kind');
    const code: unknown = Reflect.get(detail, 'code');
    const message: unknown = Reflect.get(detail, 'message');
    if (
      typeof kind === 'string' &&
      typeof code === 'string' &&
      typeof message === 'string'
    ) {
      return new ApiError(
        status,
        isServerKind(kind) ? kind : kindOfStatus(status),
        code,
        message,
      );
    }
  }
  const kind = kindOfStatus(status);
  const message =
    kind === 'network'
      ? `Cannot reach the AgentGrid server (HTTP ${status}).`
      : `The server answered with HTTP ${status}.`;
  return new ApiError(status, kind, `http_${status}`, message);
}
