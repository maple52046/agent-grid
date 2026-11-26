/**
 * Categories of failure. They mirror the server's error kinds, plus
 * `network` for requests that never got an answer.
 */
export type ProblemKind =
  | 'invalid'
  | 'unauthenticated'
  | 'forbidden'
  | 'not_found'
  | 'conflict'
  | 'unavailable'
  | 'busy'
  | 'too_large'
  | 'internal'
  | 'network';

/**
 * A failure the UI tells apart by `kind` and `code` rather than by message
 * text. Port implementations reject with it (or a subclass).
 */
export class Problem extends Error {
  /** The failure category. */
  readonly kind: ProblemKind;
  /** A stable, machine-readable reason such as `agent_offline`. */
  readonly code: string;

  constructor(kind: ProblemKind, code: string, message: string) {
    super(message);
    this.name = 'Problem';
    this.kind = kind;
    this.code = code;
  }
}

/** Reports whether `error` is a {@link Problem}, optionally of one `kind`. */
export function isProblem(
  error: unknown,
  kind?: ProblemKind,
): error is Problem {
  return (
    error instanceof Problem && (kind === undefined || error.kind === kind)
  );
}

/** Returns a message fit to show a person for any rejected value. */
export function problemMessage(error: unknown): string {
  if (error instanceof Error && error.message !== '') {
    return error.message;
  }
  return 'Something went wrong.';
}
