import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useApi } from '../../components/apiContext';
import type { NewUser, UserPatch } from '../../domain/user';

const USERS_KEY = ['users'] as const;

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
