import { codePointLength } from './text';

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
  /** Fetches whether self sign-up is open and who decided. */
  getSignupSettings(): Promise<SignupSettings>;
  /** Opens or closes self sign-up, overriding the deployment's default. */
  setSignup(enabled: boolean): Promise<SignupSettings>;
  /** Drops the admins' choice so the deployment's default applies again. */
  resetSignup(): Promise<SignupSettings>;
}

/**
 * The policy for new passwords: a length in characters and how many of
 * digits, uppercase letters, lowercase letters, and symbols they must mix.
 */
export const PASSWORD_RULES = {
  minChars: 6,
  maxChars: 36,
  minKinds: 2,
} as const;

/** Describes {@link PASSWORD_RULES} for a form's helper text. */
export const PASSWORD_HINT = `${PASSWORD_RULES.minChars}–${PASSWORD_RULES.maxChars} characters, mixing at least ${PASSWORD_RULES.minKinds} of digits, uppercase, lowercase, and symbols.`;

/** Describes the username rules for a form's helper text. */
export const USERNAME_HINT =
  '2–12 letters or digits, saved in lowercase. It prefixes the names of your agents and channels and cannot be changed later.';

// Applies after normalizeUsername.
const USERNAME_PATTERN = /^[a-z0-9]{2,12}$/;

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
 * Returns the form in which the server stores `username`: trimmed and
 * lowercase, so "Alice" and "alice" name the same user.
 */
export function normalizeUsername(username: string): string {
  return username.trim().toLowerCase();
}

/**
 * Explains why `username`, as typed, would be rejected by the server, or
 * returns `undefined` when it is acceptable.
 */
export function usernameProblem(username: string): string | undefined {
  const name = normalizeUsername(username);
  if (!USERNAME_PATTERN.test(name)) {
    return 'Use 2–12 letters or digits.';
  }
  if (RESERVED_USERNAMES.has(name)) {
    return `"${name}" is reserved.`;
  }
  return undefined;
}

function passwordKinds(password: string): number {
  const kinds = new Set<string>();
  for (const ch of password) {
    if (ch >= '0' && ch <= '9') kinds.add('digit');
    else if (ch >= 'A' && ch <= 'Z') kinds.add('upper');
    else if (ch >= 'a' && ch <= 'z') kinds.add('lower');
    else kinds.add('symbol');
  }
  return kinds.size;
}

/**
 * Explains why the new password `password` would be rejected by the server,
 * or returns `undefined` when it is acceptable. Length counts characters, as
 * the server does, not UTF-16 code units.
 */
export function passwordProblem(password: string): string | undefined {
  const chars = codePointLength(password);
  if (chars < PASSWORD_RULES.minChars) {
    return `Use at least ${PASSWORD_RULES.minChars} characters.`;
  }
  if (chars > PASSWORD_RULES.maxChars) {
    return `Use at most ${PASSWORD_RULES.maxChars} characters.`;
  }
  if (passwordKinds(password) < PASSWORD_RULES.minKinds) {
    return `Mix at least ${PASSWORD_RULES.minKinds} of digits, uppercase, lowercase, and symbols.`;
  }
  return undefined;
}

/** Whether self sign-up is open, and who decided. */
export interface SignupSettings {
  enabled: boolean;
  /** The deployment's setting, which applies while `source` is `default`. */
  deploymentDefault: boolean;
  source: 'default' | 'admin';
  /** The admin who chose, while `source` is `admin`. */
  updatedBy?: string;
  updatedAt?: Date;
}
