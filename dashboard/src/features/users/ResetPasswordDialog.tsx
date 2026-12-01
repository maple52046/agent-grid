import { Button, Dialog, Field, Input, Stack } from '@chakra-ui/react';
import { KeyRound } from 'lucide-react';
import { type SubmitEvent, useState } from 'react';
import { ErrorAlert } from '../../components/ErrorAlert';
import { FormDialog, FormDialogFooter } from '../../components/FormDialog';
import { toaster } from '../../components/ui/toaster';
import { PASSWORD_HINT, passwordProblem, type User } from '../../domain/user';
import { useResetPassword } from './userQueries';

interface ResetPasswordFormProps {
  user: User;
  /** Set when admins reset their own password, which needs no follow-up. */
  self: boolean;
  onDone: () => void;
}

function ResetPasswordForm({ user, self, onDone }: ResetPasswordFormProps) {
  const reset = useResetPassword();
  const [password, setPassword] = useState('');
  const problem = password === '' ? undefined : passwordProblem(password);

  function submit(event: SubmitEvent<HTMLFormElement>) {
    event.preventDefault();
    reset.mutate(
      { id: user.id, password },
      {
        onSuccess: () => {
          onDone();
          toaster.create({
            type: 'success',
            title: `Password of ${user.username} reset`,
          });
        },
      },
    );
  }

  return (
    <form onSubmit={submit} noValidate>
      <Dialog.Body>
        <Stack gap="4">
          {reset.error !== null && <ErrorAlert error={reset.error} />}
          <Field.Root invalid={problem !== undefined} required>
            <Field.Label>New password</Field.Label>
            <Input
              type="password"
              value={password}
              autoComplete="new-password"
              onChange={(e) => {
                setPassword(e.target.value);
              }}
            />
            {problem === undefined ? (
              <Field.HelperText>
                {PASSWORD_HINT}
                {!self &&
                  ` Share it with ${user.username} over a safe channel; they are asked to change it at the next sign-in.`}
              </Field.HelperText>
            ) : (
              <Field.ErrorText>{problem}</Field.ErrorText>
            )}
          </Field.Root>
        </Stack>
      </Dialog.Body>
      <FormDialogFooter
        submitLabel="Reset password"
        pending={reset.isPending}
        disabled={password === '' || problem !== undefined}
      />
    </form>
  );
}

interface ResetPasswordDialogProps {
  user: User;
  /** Set when `user` is the signed-in admin. */
  self: boolean;
}

/** Sets a new password for `user`. */
export function ResetPasswordDialog({ user, self }: ResetPasswordDialogProps) {
  const [open, setOpen] = useState(false);
  return (
    <FormDialog
      title={`Reset password of ${user.username}`}
      open={open}
      onOpenChange={setOpen}
      trigger={
        <Button size="xs" variant="outline">
          <KeyRound />
          Reset password
        </Button>
      }
    >
      <ResetPasswordForm
        user={user}
        self={self}
        onDone={() => {
          setOpen(false);
        }}
      />
    </FormDialog>
  );
}
