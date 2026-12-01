import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useApi } from '../../components/apiContext';
import { SERVER_INFO_QUERY_KEY } from '../../components/useServerInfo';
import type { NewUser, SignupSettings, UserPatch } from '../../domain/user';

const USERS_KEY = ['users'] as const;
const SIGNUP_KEY = ['signup-settings'] as const;

/** Loads every user account; admins only. */
export function useUsers(enabled: boolean) {
  const { users } = useApi();
  return useQuery({
    queryKey: USERS_KEY,
    queryFn: () => users.listUsers(),
    enabled,
  });
}

/** Creates a user. */
export function useCreateUser() {
  const { users } = useApi();
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (user: NewUser) => users.createUser(user),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: USERS_KEY }),
  });
}

/** Changes a user's display name, role, or disabled state. */
export function useUpdateUser() {
  const { users } = useApi();
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: ({ id, patch }: { id: string; patch: UserPatch }) =>
      users.updateUser(id, patch),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: USERS_KEY }),
  });
}

/** Replaces a user's password. */
export function useResetPassword() {
  const { users } = useApi();
  return useMutation({
    mutationFn: ({ id, password }: { id: string; password: string }) =>
      users.resetPassword(id, password),
  });
}

/** Loads whether self sign-up is open and who decided; admins only. */
export function useSignupSettings() {
  const { users } = useApi();
  return useQuery({
    queryKey: SIGNUP_KEY,
    queryFn: () => users.getSignupSettings(),
  });
}

/**
 * Changes self sign-up: `true` or `false` records an admin's choice, and
 * `'default'` returns to the deployment's default.
 */
export function useChangeSignup() {
  const { users } = useApi();
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (choice: boolean | 'default') =>
      choice === 'default' ? users.resetSignup() : users.setSignup(choice),
    onSuccess: async (settings: SignupSettings) => {
      queryClient.setQueryData(SIGNUP_KEY, settings);
      // The sign-in page reads whether sign-up is open from the server info.
      await queryClient.invalidateQueries({ queryKey: SERVER_INFO_QUERY_KEY });
    },
  });
}
