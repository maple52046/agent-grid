import { Button, Container, Stack } from '@chakra-ui/react';
import { useRouteError } from 'react-router';
import { ErrorAlert } from '../../components/ErrorAlert';

/**
 * Replaces a page that failed to render or to load its code, typically
 * after a new dashboard version was deployed while the page was open.
 */
export function RouteError() {
  const error = useRouteError();
  return (
    <Container maxW="lg" py="16">
      <Stack gap="4">
        <ErrorAlert title="This page failed to load" error={error} />
        <Button
          alignSelf="flex-start"
          variant="outline"
          onClick={() => {
            window.location.reload();
          }}
        >
          Reload
        </Button>
      </Stack>
    </Container>
  );
}
