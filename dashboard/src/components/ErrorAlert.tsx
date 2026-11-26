import { Alert } from '@chakra-ui/react';
import { problemMessage } from '../domain/problem';

interface ErrorAlertProps {
  error: unknown;
  title?: string;
}

/** Shows why an operation failed. */
export function ErrorAlert({ error, title }: ErrorAlertProps) {
  return (
    <Alert.Root status="error" role="alert">
      <Alert.Indicator />
      <Alert.Content>
        {title !== undefined && <Alert.Title>{title}</Alert.Title>}
        <Alert.Description>{problemMessage(error)}</Alert.Description>
      </Alert.Content>
    </Alert.Root>
  );
}
