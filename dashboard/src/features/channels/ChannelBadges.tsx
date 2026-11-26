import { Badge, HStack } from '@chakra-ui/react';
import type { Channel } from '../../domain/channel';

interface ChannelBadgesProps {
  channel: Channel;
}

/** Marks a channel as default, system, or one the user's agents belong to. */
export function ChannelBadges({ channel }: ChannelBadgesProps) {
  return (
    <HStack gap="1" wrap="wrap">
      {channel.isDefault && (
        <Badge colorPalette="teal" variant="subtle">
          Default
        </Badge>
      )}
      {channel.system && !channel.isDefault && (
        <Badge colorPalette="purple" variant="subtle">
          System
        </Badge>
      )}
      {channel.isMember && (
        <Badge colorPalette="green" variant="outline">
          Member
        </Badge>
      )}
    </HStack>
  );
}
