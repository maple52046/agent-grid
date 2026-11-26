import { utf8Length } from './text';

/** A user's role: admins manage every user, agent, and channel. */
export type Role = 'user' | 'admin';

/** Every {@link Role}. */
export const ROLES: readonly Role[] = ['user', 'admin'];

/** A user account. */
export interface User {
  id: string;
  username: string;
  /** May be empty; see {@link displayNameOf}. */
  displayName: string;
  role: Role;
  disabled: boolean;
  createdAt: Date;
}

/** The fields an admin supplies to create a user. */
export interface NewUser {
  username: string;
  password: string;
  displayName: string;
  role: Role;
}

/** A change to a user; absent fields stay as they are. */
export interface UserPatch {
  displayName?: string;
  disabled?: boolean;
  role?: Role;
}

/** User administration, available to admins only. */
export interface UsersApi {
  /** Fetches every user account. */
  listUsers(): Promise<User[]>;
  /** Creates a user and returns it. */
  createUser(user: NewUser): Promise<User>;
  /** Applies `patch` to the user `id` and returns the result. */
  updateUser(id: string, patch: UserPatch): Promise<User>;
  /** Replaces the password of the user `id`. */
  resetPassword(id: string, password: string): Promise<void>;
}

/** Inclusive bounds of a password's length in UTF-8 bytes. */
export const PASSWORD_BYTES = { min: 8, max: 256 } as const;

const USERNAME_PATTERN = /^[a-z0-9][a-z0-9_-]{1,31}$/;

// System channels share the namespace of usernames, so these stay free for
// them and for future namespace kinds.
const RESERVED_USERNAMES: ReadonlySet<string> = new Set([
  'general',
  'admin',
  'system',
  'api',
  'team',
  'project',
]);

/** Reports whether `user` has the admin role. */
export function isAdmin(user: User): boolean {
  return user.role === 'admin';
}

/** Returns the name to show for `user`: its display name or username. */
export function displayNameOf(user: User): string {
  return user.displayName.trim() === '' ? user.username : user.displayName;
}

/**
 * Explains why `username` would be rejected by the server, or returns
 * `undefined` when it is acceptable.
 */
export function usernameProblem(username: string): string | undefined {
  if (!USERNAME_PATTERN.test(username)) {
    return 'Use 2–32 characters: lowercase letters, digits, "-" or "_", starting with a letter or digit.';
  }
  if (RESERVED_USERNAMES.has(username)) {
    return `"${username}" is reserved.`;
  }
  return undefined;
}

/**
 * Explains why `password` would be rejected by the server, or returns
 * `undefined` when it is acceptable.
 */
export function passwordProblem(password: string): string | undefined {
  const bytes = utf8Length(password);
  if (bytes < PASSWORD_BYTES.min) {
    return `Use at least ${PASSWORD_BYTES.min} characters.`;
  }
  if (bytes > PASSWORD_BYTES.max) {
    return `Use at most ${PASSWORD_BYTES.max} bytes.`;
  }
  return undefined;
}
