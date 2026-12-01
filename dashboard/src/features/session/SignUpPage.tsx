import {
  Alert,
  Button,
  Code,
  Field,
  Input,
  Link,
  Stack,
  Text,
} from '@chakra-ui/react';
import { type SubmitEvent, useState } from 'react';
import { Navigate, Link as RouterLink } from 'react-router';
import { ErrorAlert } from '../../components/ErrorAlert';
import { LoadingState } from '../../components/LoadingState';
import { useServerInfo } from '../../components/useServerInfo';
import {
  normalizeUsername,
  PASSWORD_HINT,
  passwordProblem,
  USERNAME_HINT,
  usernameProblem,
} from '../../domain/user';
import { AuthCard } from './AuthCard';
import { useSignUp } from './sessionMutations';
import { useSessionQuery } from './sessionQuery';

function SignInLink({ prompt }: { prompt: string }) {
  return (
    <Text textStyle="sm" color="fg.muted" textAlign="center">
      {prompt}{' '}
      <Link asChild colorPalette="teal">
        <RouterLink to="/login">Sign in</RouterLink>
      </Link>
    </Text>
  );
}

function SignUpForm() {
  const signUp = useSignUp();
  const [username, setUsername] = useState('');
  const [displayName, setDisplayName] = useState('');
  const [password, setPassword] = useState('');
  const [confirmation, setConfirmation] = useState('');
  const name = normalizeUsername(username);
  const nameProblem = name === '' ? undefined : usernameProblem(username);
  const secretProblem = password === '' ? undefined : passwordProblem(password);
  const mismatch = confirmation !== '' && confirmation !== password;

  function submit(event: SubmitEvent<HTMLFormElement>) {
    event.preventDefault();
    signUp.mutate({
      username: name,
      password,
      displayName: displayName.trim(),
    });
  }

  return (
    <form onSubmit={submit} noValidate>
      <Stack gap="4">
        {signUp.error !== null && (
          <ErrorAlert title="Cannot create the account" error={signUp.error} />
        )}
        <Field.Root invalid={nameProblem !== undefined} required>
          <Field.Label>Username</Field.Label>
          <Input
            name="username"
            autoComplete="username"
            autoCapitalize="none"
            spellCheck={false}
            value={username}
            onChange={(e) => {
              setUsername(e.target.value);
            }}
          />
          {nameProblem === undefined ? (
            <Field.HelperText>
              {USERNAME_HINT} Your agents will be named{' '}
              <Code size="sm">{name === '' ? 'yourname' : name}/agent</Code>.
            </Field.HelperText>
          ) : (
            <Field.ErrorText>{nameProblem}</Field.ErrorText>
          )}
        </Field.Root>
        <Field.Root>
          <Field.Label>Display name</Field.Label>
          <Input
            name="display_name"
            autoComplete="name"
            value={displayName}
            onChange={(e) => {
              setDisplayName(e.target.value);
            }}
          />
          <Field.HelperText>
            Optional; you can change it later.
          </Field.HelperText>
        </Field.Root>
        <Field.Root invalid={secretProblem !== undefined} required>
          <Field.Label>Password</Field.Label>
          <Input
            name="password"
            type="password"
            autoComplete="new-password"
            value={password}
            onChange={(e) => {
              setPassword(e.target.value);
            }}
          />
          {secretProblem === undefined ? (
            <Field.HelperText>{PASSWORD_HINT}</Field.HelperText>
          ) : (
            <Field.ErrorText>{secretProblem}</Field.ErrorText>
          )}
        </Field.Root>
        <Field.Root invalid={mismatch} required>
          <Field.Label>Confirm password</Field.Label>
          <Input
            name="confirm_password"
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
          colorPalette="teal"
          loading={signUp.isPending}
          disabled={
            name === '' ||
            nameProblem !== undefined ||
            password === '' ||
            secretProblem !== undefined ||
            confirmation !== password
          }
        >
          Create account
        </Button>
        <SignInLink prompt="Already have an account?" />
      </Stack>
    </form>
  );
}

/**
 * Lets a visitor create their own account when an admin or the deployment
 * opened self sign-up, and signs them in.
 */
export function SignUpPage() {
  const session = useSessionQuery();
  const info = useServerInfo();

  if (session.isPending) {
    return <LoadingState />;
  }
  // A successful sign-up stores the user in the session query. It also
  // clears every other cached response, so this check precedes the wait for
  // the server information.
  if (session.data != null) {
    return <Navigate to="/" replace />;
  }
  if (info.isPending) {
    return <LoadingState />;
  }

  return (
    <AuthCard title="Create an account">
      {info.data?.signupEnabled === true ? (
        <SignUpForm />
      ) : (
        <Stack gap="4">
          {info.isError ? (
            <ErrorAlert title="Cannot reach the server" error={info.error} />
          ) : (
            <Alert.Root status="info">
              <Alert.Indicator />
              <Alert.Description>
                Self sign-up is turned off on this server. Ask an admin for an
                account.
              </Alert.Description>
            </Alert.Root>
          )}
          <SignInLink prompt="Have an account?" />
        </Stack>
      )}
    </AuthCard>
  );
}
