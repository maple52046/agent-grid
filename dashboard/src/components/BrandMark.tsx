import { Flex, Icon, Text } from '@chakra-ui/react';
import { Network } from 'lucide-react';

/** The AgentGrid logo and name. */
export function BrandMark() {
  return (
    <Flex align="center" gap="2">
      <Flex
        align="center"
        justify="center"
        boxSize="8"
        borderRadius="md"
        bg="teal.solid"
        color="teal.contrast"
      >
        <Icon size="sm">
          <Network />
        </Icon>
      </Flex>
      <Text fontWeight="semibold" textStyle="lg" letterSpacing="tight">
        AgentGrid
      </Text>
    </Flex>
  );
}
