import { Alert, Box, Button, Code, Flex, Stack, Text } from '@chakra-ui/react';
import { KeySquare } from 'lucide-react';
import { CopyButton } from '../../components/CopyButton';
import { ErrorAlert } from '../../components/ErrorAlert';
import { RelativeTime } from '../../components/RelativeTime';
import { SectionCard } from '../../components/SectionCard';
import { pairingCommand } from '../../domain/clientMachine';
import { useCreatePairingToken } from './settingsQueries';

interface CopyableProps {
  label: string;
  value: string;
}

function Copyable({ label, value }: CopyableProps) {
  return (
    <Box>
      <Text textStyle="xs" color="fg.muted" mb="1">
        {label}
      </Text>
      <Flex gap="2" align="flex-start">
        <Code
          flex="1"
          p="2"
          display="block"
          whiteSpace="pre-wrap"
          wordBreak="break-all"
        >
          {value}
        </Code>
        <CopyButton value={value} label={`Copy ${label.toLowerCase()}`} />
      </Flex>
    </Box>
  );
}

interface PairingTokenCardProps {
  /** The address clients use to reach this server. */
  serverUrl: string;
}

/**
 * Generates a one-time pairing token for machines that cannot complete an
 * interactive sign-in, such as Kubernetes pods. The token is shown once.
 */
export function PairingTokenCard({ serverUrl }: PairingTokenCardProps) {
  const create = useCreatePairingToken();
  const token = create.data;

  return (
    <SectionCard
      title="Pairing token"
      description="Connect a non-interactive machine, such as a container, with a one-time token."
      actions={
        <Button
          size="sm"
          variant="outline"
          loading={create.isPending}
          onClick={() => {
            create.mutate();
          }}
        >
          <KeySquare />
          {token === undefined ? 'Generate token' : 'Generate another'}
        </Button>
      }
    >
      {create.error !== null && <ErrorAlert error={create.error} />}
      {token === undefined ? (
        <Text color="fg.muted" textStyle="sm">
          A token works once and expires soon after it is generated.
        </Text>
      ) : (
        <Stack gap="4">
          <Alert.Root status="warning">
            <Alert.Indicator />
            <Alert.Description>
              Copy the token now; it is not shown again. It expires{' '}
              <RelativeTime date={token.expiresAt} />.
            </Alert.Description>
          </Alert.Root>
          <Copyable label="Token" value={token.token} />
          <Copyable
            label="Command"
            value={pairingCommand(serverUrl, token.token)}
          />
        </Stack>
      )}
    </SectionCard>
  );
}
