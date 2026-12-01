import { Button, Field, Input, Link, Stack, Text } from '@chakra-ui/react';
import { type SubmitEvent, useState } from 'react';
import { Navigate, Link as RouterLink, useSearchParams } from 'react-router';
import { ErrorAlert } from '../../components/ErrorAlert';
import { LoadingState } from '../../components/LoadingState';
import { safeNextPath } from '../../components/paths';
import { useServerInfo } from '../../components/useServerInfo';
import { AuthCard } from './AuthCard';
import { useLogin } from './sessionMutations';
import { useSessionQuery } from './sessionQuery';

/** Signs a user in, then returns to the page named by `?next=`. */
export function LoginPage() {
  const [searchParams] = useSearchParams();
  const next = safeNextPath(searchParams.get('next'));
  const session = useSessionQuery();
  const info = useServerInfo();
  const login = useLogin();
  const [username, setUsername] = useState('');
  const [password, setPassword] = useState('');

  function submit(event: SubmitEvent<HTMLFormElement>) {
    event.preventDefault();
    login.mutate({ username: username.trim(), password });
  }

  if (session.isPending) {
    return <LoadingState />;
  }
  // A successful sign-in stores the user in the session query, which lands
  // here as well.
  if (session.data != null) {
    return <Navigate to={next} replace />;
  }

  return (
    <AuthCard title="Sign in">
      <form onSubmit={submit} noValidate>
        <Stack gap="4">
          {login.error !== null && (
            <ErrorAlert title="Sign-in failed" error={login.error} />
          )}
          <Field.Root required>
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
          </Field.Root>
          <Field.Root required>
            <Field.Label>Password</Field.Label>
            <Input
              name="password"
              type="password"
              autoComplete="current-password"
              value={password}
              onChange={(e) => {
                setPassword(e.target.value);
              }}
            />
          </Field.Root>
          <Button
            type="submit"
            colorPalette="teal"
            loading={login.isPending}
            disabled={username.trim() === '' || password === ''}
          >
            Sign in
          </Button>
          {info.data?.signupEnabled === true && (
            <Text textStyle="sm" color="fg.muted" textAlign="center">
              New here?{' '}
              <Link asChild colorPalette="teal">
                <RouterLink to="/signup">Create an account</RouterLink>
              </Link>
            </Text>
          )}
        </Stack>
      </form>
    </AuthCard>
  );
}
