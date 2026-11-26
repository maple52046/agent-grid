import { Flex, Heading, Stack, Text } from '@chakra-ui/react';
import type { ReactNode } from 'react';

interface PageHeaderProps {
  title: ReactNode;
  description?: ReactNode;
  /** Buttons placed beside the title, or below it on narrow screens. */
  actions?: ReactNode;
}

/** The title row at the top of a page. */
export function PageHeader({ title, description, actions }: PageHeaderProps) {
  return (
    <Flex
      direction={{ base: 'column', sm: 'row' }}
      align={{ base: 'stretch', sm: 'flex-start' }}
      justify="space-between"
      gap="3"
      mb="6"
    >
      <Stack gap="1" minW="0">
        <Heading as="h1" size="2xl" wordBreak="break-word">
          {title}
        </Heading>
        {description !== undefined && (
          <Text color="fg.muted" textStyle="sm">
            {description}
          </Text>
        )}
      </Stack>
      {actions !== undefined && (
        <Flex gap="2" wrap="wrap" flexShrink={0}>
          {actions}
        </Flex>
      )}
    </Flex>
  );
}
