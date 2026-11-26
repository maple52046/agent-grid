import { Card, Flex, Stack } from '@chakra-ui/react';
import type { ReactNode } from 'react';

interface SectionCardProps {
  title: ReactNode;
  description?: ReactNode;
  actions?: ReactNode;
  children: ReactNode;
}

/** A titled card that groups one part of a page. */
export function SectionCard({
  title,
  description,
  actions,
  children,
}: SectionCardProps) {
  return (
    <Card.Root as="section" size="sm" variant="outline">
      <Card.Header>
        <Flex justify="space-between" align="flex-start" gap="3" wrap="wrap">
          <Stack gap="1">
            <Card.Title as="h2">{title}</Card.Title>
            {description !== undefined && (
              <Card.Description>{description}</Card.Description>
            )}
          </Stack>
          {actions}
        </Flex>
      </Card.Header>
      <Card.Body>{children}</Card.Body>
    </Card.Root>
  );
}
