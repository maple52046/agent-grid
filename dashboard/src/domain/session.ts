import type { User } from './user';

/** The dashboard session and the signed-in user's own account. */
export interface SessionApi {
  /** Fetches the signed-in user, or `undefined` when no session is active. */
  currentUser(): Promise<User | undefined>;
  /** Starts a session and returns its user. */
  login(username: string, password: string): Promise<User>;
  /** Ends the current session. */
  logout(): Promise<void>;
  /** Changes the signed-in user's display name and returns the user. */
  updateProfile(displayName: string): Promise<User>;
  /** Changes the signed-in user's password. */
  changePassword(currentPassword: string, newPassword: string): Promise<void>;
}
