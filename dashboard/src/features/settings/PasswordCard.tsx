import { Button, Field, Input, Stack } from '@chakra-ui/react';
import { type SubmitEvent, useState } from 'react';
import { ErrorAlert } from '../../components/ErrorAlert';
import { SectionCard } from '../../components/SectionCard';
import { toaster } from '../../components/ui/toaster';
import { PASSWORD_HINT, passwordProblem } from '../../domain/user';
import { useChangePassword } from '../session/sessionMutations';

/** Changes the signed-in user's password. */
export function PasswordCard() {
  const change = useChangePassword();
  const [current, setCurrent] = useState('');
  const [next, setNext] = useState('');
  const [confirmation, setConfirmation] = useState('');
  const nextProblem = next === '' ? undefined : passwordProblem(next);
  const mismatch = confirmation !== '' && confirmation !== next;

  function submit(event: SubmitEvent<HTMLFormElement>) {
    event.preventDefault();
    change.mutate(
      { current, next },
      {
        onSuccess: () => {
          setCurrent('');
          setNext('');
          setConfirmation('');
          toaster.create({ type: 'success', title: 'Password changed' });
        },
      },
    );
  }

  return (
    <SectionCard title="Change password">
      <form onSubmit={submit} noValidate>
        <Stack gap="4">
          {change.error !== null && <ErrorAlert error={change.error} />}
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
          <Button
            type="submit"
            alignSelf="flex-start"
            colorPalette="teal"
            loading={change.isPending}
            disabled={
              current === '' ||
              next === '' ||
              nextProblem !== undefined ||
              confirmation !== next
            }
          >
            Change password
          </Button>
        </Stack>
      </form>
    </SectionCard>
  );
}
