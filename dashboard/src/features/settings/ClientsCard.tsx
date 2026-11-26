import { Badge, Flex, Stack, Text } from '@chakra-ui/react';
import { ConfirmButton } from '../../components/ConfirmButton';
import { ErrorAlert } from '../../components/ErrorAlert';
import { LoadingState } from '../../components/LoadingState';
import { PresenceBadge } from '../../components/PresenceBadge';
import { RelativeTime } from '../../components/RelativeTime';
import { SectionCard } from '../../components/SectionCard';
import { toaster } from '../../components/ui/toaster';
import type { ClientMachine } from '../../domain/clientMachine';
import { useClients, useRevokeClient } from './settingsQueries';

interface ClientRowProps {
  client: ClientMachine;
}

function ClientRow({ client }: ClientRowProps) {
  const revoke = useRevokeClient();
  return (
    <Flex
      gap="3"
      py="3"
      justify="space-between"
      align={{ base: 'flex-start', sm: 'center' }}
      direction={{ base: 'column', sm: 'row' }}
      borderBottomWidth="1px"
      _last={{ borderBottomWidth: 0 }}
    >
      <Stack gap="1" minW="0">
        <Flex gap="2" align="center" wrap="wrap">
          <Text fontWeight="medium" wordBreak="break-all">
            {client.name}
          </Text>
          {client.revoked ? (
            <Badge colorPalette="red" variant="subtle">
              Revoked
            </Badge>
          ) : (
            <PresenceBadge online={client.online} />
          )}
        </Flex>
        <Text color="fg.muted" textStyle="xs">
          {client.os}/{client.arch} · agentgrid {client.version} · added{' '}
          <RelativeTime date={client.createdAt} /> ·{' '}
          {client.online ? (
            'connected now'
          ) : (
            <>
              last seen{' '}
              <RelativeTime date={client.lastSeenAt} fallback="never" />
            </>
          )}
        </Text>
        <Text color="fg.subtle" textStyle="xs" fontFamily="mono">
          {client.id}
        </Text>
      </Stack>
      {!client.revoked && (
        <ConfirmButton
          title={`Revoke ${client.name}?`}
          description="The machine is disconnected and its agents go offline. Connecting it again requires a new sign-in or pairing."
          confirmLabel="Revoke"
          buttonProps={{ size: 'xs' }}
          onConfirm={async () => {
            await revoke.mutateAsync(client.id);
            toaster.create({
              type: 'success',
              title: `Revoked ${client.name}`,
            });
          }}
        >
          Revoke
        </ConfirmButton>
      )}
    </Flex>
  );
}

/** Lists the user's connected machines and revokes their credentials. */
export function ClientsCard() {
  const clients = useClients();
  return (
    <SectionCard
      title="Connected clients"
      description="Machines that run your agents with an AgentGrid client."
    >
      {clients.data !== undefined ? (
        clients.data.length === 0 ? (
          <Text color="fg.muted" textStyle="sm">
            No machines are connected yet.
          </Text>
        ) : (
          <Stack gap="0">
            {clients.data.map((client) => (
              <ClientRow key={client.id} client={client} />
            ))}
          </Stack>
        )
      ) : clients.isError ? (
        <ErrorAlert error={clients.error} />
      ) : (
        <LoadingState />
      )}
    </SectionCard>
  );
}
