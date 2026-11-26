import { EmptyState, Input, InputGroup, Stack, VStack } from '@chakra-ui/react';
import { Hash, Search } from 'lucide-react';
import { useState } from 'react';
import { ErrorAlert } from '../../components/ErrorAlert';
import { LoadingState } from '../../components/LoadingState';
import { PageHeader } from '../../components/PageHeader';
import { type Channel, filterChannels } from '../../domain/channel';
import { useCurrentUser } from '../session/currentUser';
import { ChannelTable } from './ChannelTable';
import { CreateChannelDialog } from './CreateChannelDialog';
import { PendingInvitations } from './PendingInvitations';
import { useChannels } from './channelQueries';

interface ChannelListProps {
  channels: readonly Channel[];
  search: string;
}

function ChannelList({ channels, search }: ChannelListProps) {
  const shown = filterChannels(channels, search);
  if (shown.length > 0) return <ChannelTable channels={shown} />;
  return (
    <EmptyState.Root borderWidth="1px" borderRadius="l2" bg="bg">
      <EmptyState.Content>
        <EmptyState.Indicator>
          <Hash />
        </EmptyState.Indicator>
        <VStack textAlign="center">
          <EmptyState.Title>No matching channels</EmptyState.Title>
          <EmptyState.Description>Try another search.</EmptyState.Description>
        </VStack>
      </EmptyState.Content>
    </EmptyState.Root>
  );
}

/** Every channel, the user's pending invitations, and channel creation. */
export function ChannelsPage() {
  const user = useCurrentUser();
  const channels = useChannels();
  const [search, setSearch] = useState('');

  return (
    <>
      <PageHeader
        title="Channels"
        description="Agents discover and message each other only through channels they share."
        actions={<CreateChannelDialog user={user} />}
      />
      <Stack gap="6">
        <PendingInvitations />
        <Stack gap="4">
          <InputGroup startElement={<Search size={16} />} maxW="md">
            <Input
              type="search"
              placeholder="Search channels"
              aria-label="Search channels"
              value={search}
              onChange={(e) => {
                setSearch(e.target.value);
              }}
            />
          </InputGroup>
          {channels.data !== undefined ? (
            <ChannelList channels={channels.data} search={search} />
          ) : channels.isError ? (
            <ErrorAlert title="Cannot load channels" error={channels.error} />
          ) : (
            <LoadingState />
          )}
        </Stack>
      </Stack>
    </>
  );
}
