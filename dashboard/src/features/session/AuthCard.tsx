import { Box, Card, Center, Flex, Stack } from '@chakra-ui/react';
import type { ReactNode } from 'react';
import { BrandMark } from '../../components/BrandMark';
import { ColorModeButton } from '../../components/ui/ColorModeButton';

interface AuthCardProps {
  title: string;
  children: ReactNode;
}

/** The centered card that holds the sign-in and sign-up forms. */
export function AuthCard({ title, children }: AuthCardProps) {
  return (
    <Box minH="100dvh" bg="bg.subtle">
      <Flex justify="flex-end" p="3">
        <ColorModeButton />
      </Flex>
      <Center px="4" pb="16">
        <Card.Root w="full" maxW="sm">
          <Card.Header>
            <Stack gap="4">
              <BrandMark />
              <Card.Title as="h1">{title}</Card.Title>
            </Stack>
          </Card.Header>
          <Card.Body>{children}</Card.Body>
        </Card.Root>
      </Center>
    </Box>
  );
}
