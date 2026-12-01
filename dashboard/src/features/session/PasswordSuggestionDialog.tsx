import {
  Button,
  Dialog,
  Field,
  Input,
  Portal,
  Stack,
  Text,
} from '@chakra-ui/react';
import { type SubmitEvent, useState } from 'react';
import { ErrorAlert } from '../../components/ErrorAlert';
import { toaster } from '../../components/ui/toaster';
import { PASSWORD_HINT, passwordProblem } from '../../domain/user';
import {
  useChangePassword,
  useDismissPasswordSuggestion,
} from './sessionMutations';

function SuggestionForm() {
  const change = useChangePassword();
  const dismiss = useDismissPasswordSuggestion();
  const [current, setCurrent] = useState('');
  const [next, setNext] = useState('');
  const [confirmation, setConfirmation] = useState('');
  const nextProblem = next === '' ? undefined : passwordProblem(next);
  const mismatch = confirmation !== '' && confirmation !== next;
  const error = change.error ?? dismiss.error;

  function submit(event: SubmitEvent<HTMLFormElement>) {
    event.preventDefault();
    change.mutate(
      { current, next },
      {
        onSuccess: () => {
          toaster.create({ type: 'success', title: 'Password changed' });
        },
      },
    );
  }

  return (
    <form onSubmit={submit} noValidate>
      <Dialog.Body>
        <Stack gap="4">
          <Text>
            An admin set your password. Choose one only you know; you can also
            do it later in Settings.
          </Text>
          {error !== null && <ErrorAlert error={error} />}
          <Field.Root required>
            <Field.Label>Current password</Field.Label>
            <Input
              type="password"
              autoComplete="current-password"
              value={current}
              onChange={(e) => {
                setCurrent(e.target.value);
              }}
            />
          </Field.Root>
          <Field.Root invalid={nextProblem !== undefined} required>
            <Field.Label>New password</Field.Label>
            <Input
              type="password"
              autoComplete="new-password"
              value={next}
              onChange={(e) => {
                setNext(e.target.value);
              }}
            />
            {nextProblem === undefined ? (
              <Field.HelperText>{PASSWORD_HINT}</Field.HelperText>
            ) : (
              <Field.ErrorText>{nextProblem}</Field.ErrorText>
            )}
          </Field.Root>
          <Field.Root invalid={mismatch} required>
            <Field.Label>Confirm new password</Field.Label>
            <Input
              type="password"
              autoComplete="new-password"
              value={confirmation}
              onChange={(e) => {
                setConfirmation(e.target.value);
              }}
            />
            {mismatch && (
              <Field.ErrorText>The passwords do not match.</Field.ErrorText>
            )}
          </Field.Root>
        </Stack>
      </Dialog.Body>
      <Dialog.Footer>
        <Button
          variant="outline"
          loading={dismiss.isPending}
          disabled={change.isPending}
          onClick={() => {
            dismiss.mutate();
          }}
        >
          Not now
        </Button>
        <Button
          type="submit"
          colorPalette="teal"
          loading={change.isPending}
          disabled={
            dismiss.isPending ||
            current === '' ||
            next === '' ||
            nextProblem !== undefined ||
            confirmation !== next
          }
        >
          Change password
        </Button>
      </Dialog.Footer>
    </form>
  );
}

interface PasswordSuggestionDialogProps {
  /** Whether the signed-in user's password is one an admin chose. */
  open: boolean;
}

/**
 * Suggests replacing a password an admin chose. It asks without insisting:
 * "Not now" ends the suggestion, and the dialog closes only through either
 * choice so that it is not dismissed by accident.
 */
export function PasswordSuggestionDialog({
  open,
}: PasswordSuggestionDialogProps) {
  return (
    <Dialog.Root
      open={open}
      closeOnEscape={false}
      closeOnInteractOutside={false}
      lazyMount
      unmountOnExit
    >
      <Portal>
        <Dialog.Backdrop />
        <Dialog.Positioner>
          <Dialog.Content mx="4">
            <Dialog.Header>
              <Dialog.Title>Change your password?</Dialog.Title>
            </Dialog.Header>
            <SuggestionForm />
          </Dialog.Content>
        </Dialog.Positioner>
      </Portal>
    </Dialog.Root>
  );
}
