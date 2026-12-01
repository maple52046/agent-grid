import {
  Button,
  Dialog,
  Field,
  Input,
  NativeSelect,
  Stack,
} from '@chakra-ui/react';
import { UserPlus } from 'lucide-react';
import { type SubmitEvent, useState } from 'react';
import { ErrorAlert } from '../../components/ErrorAlert';
import { FormDialog, FormDialogFooter } from '../../components/FormDialog';
import { toaster } from '../../components/ui/toaster';
import {
  PASSWORD_HINT,
  type Role,
  passwordProblem,
  usernameProblem,
} from '../../domain/user';
import { useCreateUser } from './userQueries';

interface CreateUserFormProps {
  onCreated: () => void;
}

function CreateUserForm({ onCreated }: CreateUserFormProps) {
  const create = useCreateUser();
  const [username, setUsername] = useState('');
  const [displayName, setDisplayName] = useState('');
  const [password, setPassword] = useState('');
  const [role, setRole] = useState<Role>('user');
  const nameProblem = username === '' ? undefined : usernameProblem(username);
  const secretProblem = password === '' ? undefined : passwordProblem(password);

  function submit(event: SubmitEvent<HTMLFormElement>) {
    event.preventDefault();
    create.mutate(
      { username, displayName: displayName.trim(), password, role },
      {
        onSuccess: (user) => {
          onCreated();
          toaster.create({
            type: 'success',
            title: `Created ${user.username}`,
          });
        },
      },
    );
  }

  return (
    <form onSubmit={submit} noValidate>
      <Dialog.Body>
        <Stack gap="4">
          {create.error !== null && <ErrorAlert error={create.error} />}
          <Field.Root invalid={nameProblem !== undefined} required>
            <Field.Label>Username</Field.Label>
            <Input
              value={username}
              autoComplete="off"
              autoCapitalize="none"
              spellCheck={false}
              onChange={(e) => {
                setUsername(e.target.value);
              }}
            />
            {nameProblem === undefined ? (
              <Field.HelperText>
                2–12 letters or digits, saved in lowercase. It prefixes the
                user&apos;s agents and channels and cannot be changed later.
              </Field.HelperText>
            ) : (
              <Field.ErrorText>{nameProblem}</Field.ErrorText>
            )}
          </Field.Root>
          <Field.Root>
            <Field.Label>Display name</Field.Label>
            <Input
              value={displayName}
              autoComplete="off"
              onChange={(e) => {
                setDisplayName(e.target.value);
              }}
            />
          </Field.Root>
          <Field.Root invalid={secretProblem !== undefined} required>
            <Field.Label>Initial password</Field.Label>
            <Input
              type="password"
              value={password}
              autoComplete="new-password"
              onChange={(e) => {
                setPassword(e.target.value);
              }}
            />
            {secretProblem === undefined ? (
              <Field.HelperText>
                {PASSWORD_HINT} The user is asked to change it at the first
                sign-in.
              </Field.HelperText>
            ) : (
              <Field.ErrorText>{secretProblem}</Field.ErrorText>
            )}
          </Field.Root>
          <Field.Root>
            <Field.Label>Role</Field.Label>
            <NativeSelect.Root>
              <NativeSelect.Field
                value={role}
                onChange={(e) => {
                  setRole(e.target.value === 'admin' ? 'admin' : 'user');
                }}
              >
                <option value="user">User</option>
                <option value="admin">Admin</option>
              </NativeSelect.Field>
              <NativeSelect.Indicator />
            </NativeSelect.Root>
          </Field.Root>
        </Stack>
      </Dialog.Body>
      <FormDialogFooter
        submitLabel="Create"
        pending={create.isPending}
        disabled={
          username === '' ||
          password === '' ||
          nameProblem !== undefined ||
          secretProblem !== undefined
        }
      />
    </form>
  );
}

/** Creates a user account. */
export function CreateUserDialog() {
  const [open, setOpen] = useState(false);
  return (
    <FormDialog
      title="Create user"
      open={open}
      onOpenChange={setOpen}
      trigger={
        <Button size="sm" colorPalette="teal">
          <UserPlus />
          New user
        </Button>
      }
    >
      <CreateUserForm
        onCreated={() => {
          setOpen(false);
        }}
      />
    </FormDialog>
  );
}
