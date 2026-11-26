import { Badge } from '@chakra-ui/react';
import type { MessageStatus } from '../../domain/message';

const PALETTES: Record<MessageStatus, string> = {
  queued: 'gray',
  dispatched: 'blue',
  running: 'blue',
  completed: 'green',
  failed: 'red',
  timeout: 'orange',
  unknown: 'purple',
};

interface MessageStatusBadgeProps {
  status: MessageStatus;
}

/** Shows a message's lifecycle state. */
export function MessageStatusBadge({ status }: MessageStatusBadgeProps) {
  return (
    <Badge colorPalette={PALETTES[status]} variant="subtle">
      {status}
    </Badge>
  );
}
