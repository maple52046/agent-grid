import { useMutation, useQueryClient } from '@tanstack/react-query';
import { useNavigate } from 'react-router';
import { useApi } from '../../components/apiContext';
import type { NewAccount, SessionUser } from '../../domain/session';
import {
  clearPasswordSuggestion,
  replaceSession,
  SESSION_QUERY_KEY,
} from './sessionQuery';

/** Credentials typed into the login form. */
export interface Credentials {
  username: string;
  password: string;
}

/**
 * Signs in. Success drops every cached response, which may belong to the
 * previous user, and records the new user as signed in.
 */
export function useLogin() {
  const { session } = useApi();
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: ({ username, password }: Credentials) =>
      session.login(username, password),
    onSuccess: (user) => {
      replaceSession(queryClient, user);
    },
  });
}

/**
 * Creates the visitor's account, which also signs them in, and records the
 * new user as signed in.
 */
export function useSignUp() {
  const { session } = useApi();
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (account: NewAccount) => session.signUp(account),
    onSuccess: (user) => {
      replaceSession(queryClient, user);
    },
  });
}

/**
 * Changes the signed-in user's password, which also ends any suggestion to
 * replace one an admin chose.
 */
export function useChangePassword() {
  const { session } = useApi();
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: ({ current, next }: { current: string; next: string }) =>
      session.changePassword(current, next),
    onSuccess: () => {
      clearPasswordSuggestion(queryClient);
    },
  });
}

/** Declines the suggestion to replace a password an admin chose. */
export function useDismissPasswordSuggestion() {
  const { session } = useApi();
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: () => session.dismissPasswordSuggestion(),
    onSuccess: () => {
      clearPasswordSuggestion(queryClient);
    },
  });
}

/**
 * Signs out, forgets every cached response, and opens the login page. The
 * local session ends even when the request fails, so a dead server cannot
 * keep a user signed in on screen.
 */
export function useLogout() {
  const { session } = useApi();
  const queryClient = useQueryClient();
  const navigate = useNavigate();
  return useMutation({
    mutationFn: () => session.logout(),
    onSettled: () => {
      queryClient.clear();
      queryClient.setQueryData<SessionUser | null>(SESSION_QUERY_KEY, null);
      void navigate('/login', { replace: true });
    },
  });
}
