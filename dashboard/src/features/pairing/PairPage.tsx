import {
  Alert,
  Button,
  DataList,
  Field,
  Flex,
  Input,
  Stack,
  Text,
} from '@chakra-ui/react';
import { Check, X } from 'lucide-react';
import { type SubmitEvent, useState } from 'react';
import { useSearchParams } from 'react-router';
import { ErrorAlert } from '../../components/ErrorAlert';
import { LoadingState } from '../../components/LoadingState';
import { PageHeader } from '../../components/PageHeader';
import { RelativeTime } from '../../components/RelativeTime';
import { SectionCard } from '../../components/SectionCard';
import {
  type PairingRequest,
  normalizePairingCode,
} from '../../domain/clientMachine';
import type { User } from '../../domain/user';
import { useCurrentUser } from '../session/currentUser';
import { useDecidePairing, usePairing } from './pairingQueries';

interface PairingDecisionProps {
  code: string;
  request: PairingRequest;
  user: User;
}

function PairingDecision({ code, request, user }: PairingDecisionProps) {
  const decide = useDecidePairing();

  if (decide.isSuccess) {
    return decide.variables.approve ? (
      <Alert.Root status="success">
        <Alert.Indicator />
        <Alert.Content>
          <Alert.Title>Approved</Alert.Title>
          <Alert.Description>
            {request.client.name} finishes connecting as {user.username} within
            a few seconds. You can close this page.
          </Alert.Description>
        </Alert.Content>
      </Alert.Root>
    ) : (
      <Alert.Root status="info">
        <Alert.Indicator />
        <Alert.Content>
          <Alert.Title>Denied</Alert.Title>
          <Alert.Description>
            {request.client.name} was not connected.
          </Alert.Description>
        </Alert.Content>
      </Alert.Root>
    );
  }

  return (
    <Stack gap="4">
      <DataList.Root orientation="horizontal" size="sm">
        <DataList.Item>
          <DataList.ItemLabel>Machine</DataList.ItemLabel>
          <DataList.ItemValue>{request.client.name}</DataList.ItemValue>
        </DataList.Item>
        <DataList.Item>
          <DataList.ItemLabel>System</DataList.ItemLabel>
          <DataList.ItemValue>
            {request.client.os}/{request.client.arch}
          </DataList.ItemValue>
        </DataList.Item>
        <DataList.Item>
          <DataList.ItemLabel>Client version</DataList.ItemLabel>
          <DataList.ItemValue>{request.client.version}</DataList.ItemValue>
        </DataList.Item>
        <DataList.Item>
          <DataList.ItemLabel>Expires</DataList.ItemLabel>
          <DataList.ItemValue>
            <RelativeTime date={request.expiresAt} />
          </DataList.ItemValue>
        </DataList.Item>
      </DataList.Root>
      <Text textStyle="sm" color="fg.muted">
        Approve only if you started this request. The machine will run agents as{' '}
        {user.username}.
      </Text>
      {decide.error !== null && <ErrorAlert error={decide.error} />}
      <Flex gap="3" wrap="wrap">
        <Button
          colorPalette="teal"
          loading={decide.isPending && decide.variables.approve}
          disabled={decide.isPending}
          onClick={() => {
            decide.mutate({ code, approve: true });
          }}
        >
          <Check />
          Approve
        </Button>
        <Button
          variant="outline"
          colorPalette="red"
          loading={decide.isPending && !decide.variables.approve}
          disabled={decide.isPending}
          onClick={() => {
            decide.mutate({ code, approve: false });
          }}
        >
          <X />
          Deny
        </Button>
      </Flex>
    </Stack>
  );
}

interface PairingLookupProps {
  code: string;
  user: User;
}

function PairingLookup({ code, user }: PairingLookupProps) {
  const pairing = usePairing(code);
  if (pairing.isPending) return <LoadingState label="Looking up the code…" />;
  if (pairing.isError) return <ErrorAlert error={pairing.error} />;
  if (pairing.data === null) {
    return (
      <Alert.Root status="warning">
        <Alert.Indicator />
        <Alert.Content>
          <Alert.Title>No pending request for {code}</Alert.Title>
          <Alert.Description>
            The code may have expired or already been used. Run{' '}
            <code>agentgrid connect</code> again to get a new one.
          </Alert.Description>
        </Alert.Content>
      </Alert.Root>
    );
  }
  return (
    // A new code mounts a fresh decision, so an earlier outcome never shows
    // against a different request.
    <PairingDecision
      key={code}
      code={code}
      request={pairing.data}
      user={user}
    />
  );
}

/**
 * Approves or denies a machine's request to connect, identified by the code
 * its CLI shows. The CLI links here as `/pair?code=…`.
 */
export function PairPage() {
  const user = useCurrentUser();
  const [searchParams, setSearchParams] = useSearchParams();
  const code = normalizePairingCode(searchParams.get('code') ?? '');
  const [input, setInput] = useState(code);

  function submit(event: SubmitEvent<HTMLFormElement>) {
    event.preventDefault();
    setSearchParams({ code: normalizePairingCode(input) });
  }

  return (
    <>
      <PageHeader
        title="Connect a machine"
        description="Enter the code shown by agentgrid connect."
      />
      <Stack gap="6" maxW="xl">
        <SectionCard title="Pairing code">
          <form onSubmit={submit}>
            <Field.Root>
              <Field.Label>Code</Field.Label>
              <Flex gap="2" w="full">
                <Input
                  value={input}
                  placeholder="ABCD-1234"
                  autoCapitalize="characters"
                  autoComplete="off"
                  spellCheck={false}
                  fontFamily="mono"
                  letterSpacing="widest"
                  onChange={(e) => {
                    setInput(e.target.value);
                  }}
                />
                <Button
                  type="submit"
                  variant="outline"
                  disabled={input.trim() === ''}
                >
                  Look up
                </Button>
              </Flex>
            </Field.Root>
          </form>
        </SectionCard>
        {code !== '' && (
          <SectionCard title="Request">
            <PairingLookup code={code} user={user} />
          </SectionCard>
        )}
      </Stack>
    </>
  );
}
