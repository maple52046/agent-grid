import { Problem } from '../domain/problem';

function shapeError(path: string, expected: string): Problem {
  return new Problem(
    'internal',
    'invalid_response',
    `Unexpected server response: ${path} is not ${expected}.`,
  );
}

/**
 * Reads typed fields out of a JSON object received from the server, checking
 * each field's type at runtime. A field of the wrong type throws a
 * {@link Problem} naming its path, so a contract mismatch fails loudly at the
 * boundary instead of as `undefined` deep inside a screen.
 */
export class JsonReader {
  private readonly value: object;
  private readonly path: string;

  /** Wraps `value`, which must be a JSON object; `path` names it in errors. */
  constructor(value: unknown, path: string) {
    if (typeof value !== 'object' || value === null || Array.isArray(value)) {
      throw shapeError(path, 'an object');
    }
    this.value = value;
    this.path = path;
  }

  private field(key: string): unknown {
    const field: unknown = Reflect.get(this.value, key);
    return field;
  }

  private fieldPath(key: string): string {
    return `${this.path}.${key}`;
  }

  /** Returns the string field `key`. */
  string(key: string): string {
    const field = this.field(key);
    if (typeof field !== 'string') {
      throw shapeError(this.fieldPath(key), 'a string');
    }
    return field;
  }

  /** Returns the string field `key`, or `undefined` when absent, null, or empty. */
  optionalString(key: string): string | undefined {
    const field = this.field(key);
    if (field == null || field === '') return undefined;
    if (typeof field !== 'string') {
      throw shapeError(this.fieldPath(key), 'a string');
    }
    return field;
  }

  /** Returns the boolean field `key`. */
  boolean(key: string): boolean {
    const field = this.field(key);
    if (typeof field !== 'boolean') {
      throw shapeError(this.fieldPath(key), 'a boolean');
    }
    return field;
  }

  /** Returns the finite number field `key`. */
  number(key: string): number {
    const field = this.field(key);
    if (typeof field !== 'number' || !Number.isFinite(field)) {
      throw shapeError(this.fieldPath(key), 'a number');
    }
    return field;
  }

  /** Returns the RFC 3339 timestamp field `key` as a `Date`. */
  date(key: string): Date {
    const date = new Date(this.string(key));
    if (Number.isNaN(date.getTime())) {
      throw shapeError(this.fieldPath(key), 'a timestamp');
    }
    return date;
  }

  /** Returns the timestamp field `key`, or `undefined` when absent or null. */
  optionalDate(key: string): Date | undefined {
    return this.field(key) == null ? undefined : this.date(key);
  }

  /** Returns the string field `key`, which must be one of `allowed`. */
  oneOf<T extends string>(key: string, allowed: readonly T[]): T {
    const field = this.string(key);
    const match = allowed.find((value) => value === field);
    if (match === undefined) {
      throw shapeError(this.fieldPath(key), `one of ${allowed.join(', ')}`);
    }
    return match;
  }

  /** Returns a reader of the object field `key`. */
  object(key: string): JsonReader {
    return new JsonReader(this.field(key), this.fieldPath(key));
  }

  /** Reads each object of the array field `key` with `read`. */
  array<T>(key: string, read: (item: JsonReader) => T): T[] {
    const field = this.field(key);
    if (!Array.isArray(field)) {
      throw shapeError(this.fieldPath(key), 'an array');
    }
    return field.map((item: unknown, index) =>
      read(new JsonReader(item, `${this.fieldPath(key)}[${index}]`)),
    );
  }
}
