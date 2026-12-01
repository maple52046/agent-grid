import {
  Alert,
  Badge,
  Button,
  Flex,
  Stack,
  Table,
  Text,
} from '@chakra-ui/react';
import { ErrorAlert } from '../../components/ErrorAlert';
import { LoadingState } from '../../components/LoadingState';
import { PageHeader } from '../../components/PageHeader';
import { formatDateTime } from '../../components/relativeTime';
import { toaster } from '../../components/ui/toaster';
import { problemMessage } from '../../domain/problem';
import { displayNameOf, isAdmin, type User } from '../../domain/user';
import { useCurrentUser } from '../session/currentUser';
import { CreateUserDialog } from './CreateUserDialog';
import { ResetPasswordDialog } from './ResetPasswordDialog';
import { SignupCard } from './SignupCard';
import { useUpdateUser, useUsers } from './userQueries';

interface UserRowProps {
  user: User;
  /** The signed-in admin, who cannot disable themselves. */
  viewer: User;
}

function UserRow({ user, viewer }: UserRowProps) {
  const update = useUpdateUser();
  const self = user.id === viewer.id;

  function setDisabled(disabled: boolean) {
    update.mutate(
      { id: user.id, patch: { disabled } },
      {
        onSuccess: () => {
          toaster.create({
            type: 'success',
            title: `${user.username} ${disabled ? 'disabled' : 'enabled'}`,
          });
        },
        onError: (error) => {
          toaster.create({
            type: 'error',
            title: `Cannot update ${user.username}`,
            description: problemMessage(error),
          });
        },
      },
    );
  }

  return (
    <Table.Row>
      <Table.Cell>
        <Stack gap="0.5">
          <Text fontWeight="medium">{displayNameOf(user)}</Text>
          <Text color="fg.muted" textStyle="xs">
            {user.username}
            {self && ' (you)'}
          </Text>
        </Stack>
      </Table.Cell>
      <Table.Cell>
        <Badge
          colorPalette={user.role === 'admin' ? 'purple' : 'gray'}
          variant="subtle"
        >
          {user.role === 'admin' ? 'Admin' : 'User'}
        </Badge>
      </Table.Cell>
      <Table.Cell>
        <Badge colorPalette={user.disabled ? 'red' : 'green'} variant="subtle">
          {user.disabled ? 'Disabled' : 'Active'}
        </Badge>
      </Table.Cell>
      <Table.Cell display={{ base: 'none', md: 'table-cell' }}>
        {formatDateTime(user.createdAt)}
      </Table.Cell>
      <Table.Cell>
        <Flex gap="2" justify="flex-end" wrap="wrap">
          <Button
            size="xs"
            variant="outline"
            colorPalette={user.disabled ? 'green' : 'red'}
            loading={update.isPending}
            disabled={self}
            onClick={() => {
              setDisabled(!user.disabled);
            }}
          >
            {user.disabled ? 'Enable' : 'Disable'}
          </Button>
          <ResetPasswordDialog user={user} self={self} />
        </Flex>
      </Table.Cell>
    </Table.Row>
  );
}

/** Lists and administers user accounts; admins only. */
export function UsersPage() {
  const viewer = useCurrentUser();
  const admin = isAdmin(viewer);
  const users = useUsers(admin);

  if (!admin) {
    return (
      <>
        <PageHeader title="Users" />
        <Alert.Root status="warning">
          <Alert.Indicator />
          <Alert.Description>Only admins can manage users.</Alert.Description>
        </Alert.Root>
      </>
    );
  }

  return (
    <>
      <PageHeader
        title="Users"
        description="Accounts that can sign in to the dashboard and connect clients."
        actions={<CreateUserDialog />}
      />
      <Stack gap="6">
        <SignupCard />
        <UserList users={users} viewer={viewer} />
      </Stack>
    </>
  );
}

interface UserListProps {
  users: ReturnType<typeof useUsers>;
  viewer: User;
}

function UserList({ users, viewer }: UserListProps) {
  return (
    <>
      {users.data !== undefined ? (
        <Table.ScrollArea borderWidth="1px" borderRadius="l2" bg="bg">
          <Table.Root size="sm">
            <Table.Header>
              <Table.Row>
                <Table.ColumnHeader>User</Table.ColumnHeader>
                <Table.ColumnHeader>Role</Table.ColumnHeader>
                <Table.ColumnHeader>Status</Table.ColumnHeader>
                <Table.ColumnHeader
                  display={{ base: 'none', md: 'table-cell' }}
                >
                  Created
                </Table.ColumnHeader>
                <Table.ColumnHeader />
              </Table.Row>
            </Table.Header>
            <Table.Body>
              {users.data.map((user) => (
                <UserRow key={user.id} user={user} viewer={viewer} />
              ))}
            </Table.Body>
          </Table.Root>
        </Table.ScrollArea>
      ) : users.isError ? (
        <ErrorAlert title="Cannot load users" error={users.error} />
      ) : (
        <LoadingState />
      )}
    </>
  );
}
