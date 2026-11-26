import { createContext, use } from 'react';
import type { User } from '../../domain/user';

/** Carries the signed-in user below `RequireSession`. */
export const CurrentUserContext = createContext<User | null>(null);

/**
 * Returns the signed-in user. Only screens rendered below `RequireSession`
 * may call it.
 */
export function useCurrentUser(): User {
  const user = use(CurrentUserContext);
  if (user === null) {
    throw new Error('useCurrentUser must be used below RequireSession');
  }
  return user;
}
