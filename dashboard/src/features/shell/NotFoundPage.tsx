import { Button, EmptyState, VStack } from '@chakra-ui/react';
import { SearchX } from 'lucide-react';
import { Link as RouterLink } from 'react-router';

/** Shown for dashboard paths that name no page. */
export function NotFoundPage() {
  return (
    <EmptyState.Root>
      <EmptyState.Content>
        <EmptyState.Indicator>
          <SearchX />
        </EmptyState.Indicator>
        <VStack textAlign="center">
          <EmptyState.Title>Page not found</EmptyState.Title>
          <EmptyState.Description>
            There is nothing at this address.
          </EmptyState.Description>
        </VStack>
        <Button asChild variant="outline">
          <RouterLink to="/">Go to agents</RouterLink>
        </Button>
      </EmptyState.Content>
    </EmptyState.Root>
  );
}
