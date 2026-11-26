import { useMutation, useQueryClient } from '@tanstack/react-query';
import { useNavigate } from 'react-router';
import { useApi } from '../../components/apiContext';
import { SESSION_QUERY_KEY } from './sessionQuery';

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
      queryClient.clear();
      queryClient.setQueryData(SESSION_QUERY_KEY, user);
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
      queryClient.setQueryData(SESSION_QUERY_KEY, null);
      void navigate('/login', { replace: true });
    },
  });
}
