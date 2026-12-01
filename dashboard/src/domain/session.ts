import type { User } from './user';

/** The signed-in user, with what only that user sees about the account. */
export interface SessionUser extends User {
  /** Set while the password is one an admin chose. */
  passwordChangeSuggested: boolean;
}

/** The fields a person supplies to create their own account. */
export interface NewAccount {
  username: string;
  password: string;
  displayName: string;
}

/** The dashboard session and the signed-in user's own account. */
export interface SessionApi {
  /** Fetches the signed-in user, or `undefined` when no session is active. */
  currentUser(): Promise<SessionUser | undefined>;
  /** Starts a session and returns its user. */
  login(username: string, password: string): Promise<SessionUser>;
  /** Creates an account for the visitor and starts a session for it. */
  signUp(account: NewAccount): Promise<SessionUser>;
  /** Ends the current session. */
  logout(): Promise<void>;
  /** Changes the signed-in user's display name and returns the user. */
  updateProfile(displayName: string): Promise<User>;
  /** Changes the signed-in user's password. */
  changePassword(currentPassword: string, newPassword: string): Promise<void>;
  /** Stops suggesting that the user replace a password an admin chose. */
  dismissPasswordSuggestion(): Promise<void>;
}
