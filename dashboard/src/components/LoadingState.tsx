import { Center, Spinner, Text, VStack } from '@chakra-ui/react';

interface LoadingStateProps {
  label?: string;
}

/** Fills a region while its data loads. */
export function LoadingState({ label = 'Loading…' }: LoadingStateProps) {
  return (
    <Center py="10">
      <VStack gap="3">
        <Spinner size="lg" color="colorPalette.solid" />
        <Text color="fg.muted" textStyle="sm">
          {label}
        </Text>
      </VStack>
    </Center>
  );
}
