import { Text } from '@chakra-ui/react';
import { formatDateTime, formatRelativeTime } from './relativeTime';
import { useNow } from './useNow';

interface RelativeTimeProps {
  date?: Date;
  /** Shown when `date` is absent. */
  fallback?: string;
}

/** Shows `date` relative to now, with the exact time on hover. */
export function RelativeTime({ date, fallback = 'Never' }: RelativeTimeProps) {
  const now = useNow();
  if (date === undefined) {
    return (
      <Text as="span" color="fg.muted">
        {fallback}
      </Text>
    );
  }
  return (
    <time dateTime={date.toISOString()} title={formatDateTime(date)}>
      {formatRelativeTime(date, now)}
    </time>
  );
}
