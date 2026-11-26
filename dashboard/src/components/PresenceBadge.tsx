import { Badge, Box } from '@chakra-ui/react';

interface PresenceBadgeProps {
  online: boolean;
}

/** Labels something as Online or Offline. */
export function PresenceBadge({ online }: PresenceBadgeProps) {
  return (
    <Badge colorPalette={online ? 'green' : 'gray'} variant="subtle">
      <Box
        as="span"
        boxSize="2"
        borderRadius="full"
        bg={online ? 'green.solid' : 'gray.solid'}
        aria-hidden
      />
      {online ? 'Online' : 'Offline'}
    </Badge>
  );
}
