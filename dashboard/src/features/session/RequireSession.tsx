import { Container } from '@chakra-ui/react';
import { Navigate, Outlet, useLocation } from 'react-router';
import { ErrorAlert } from '../../components/ErrorAlert';
import { LoadingState } from '../../components/LoadingState';
import { loginPath } from '../../components/paths';
import { CurrentUserContext } from './currentUser';
import { PasswordSuggestionDialog } from './PasswordSuggestionDialog';
import { useSessionQuery } from './sessionQuery';

/**
 * Renders the nested routes for a signed-in user and sends everyone else to
 * the login page, which returns here afterwards.
 */
export function RequireSession() {
  const location = useLocation();
  const { data: user, error, isPending } = useSessionQuery();

  if (isPending) {
    return <LoadingState label="Checking your session…" />;
  }
  if (user == null) {
    if (error !== null) {
      return (
        <Container maxW="lg" py="16">
          <ErrorAlert title="Cannot load the dashboard" error={error} />
        </Container>
      );
    }
    const next = `${location.pathname}${location.search}`;
    return <Navigate to={loginPath(next)} replace />;
  }
  return (
    <CurrentUserContext value={user}>
      <Outlet />
      <PasswordSuggestionDialog open={user.passwordChangeSuggested} />
    </CurrentUserContext>
  );
}
