import {
  DataList,
  Flex,
  Link,
  Separator,
  SimpleGrid,
  Stack,
  Text,
} from '@chakra-ui/react';
import { ArrowLeft, Trash2 } from 'lucide-react';
import { Link as RouterLink, useNavigate, useParams } from 'react-router';
import { ConfirmButton } from '../../components/ConfirmButton';
import { ErrorAlert } from '../../components/ErrorAlert';
import { LoadingState } from '../../components/LoadingState';
import { PageHeader } from '../../components/PageHeader';
import { SectionCard } from '../../components/SectionCard';
import { formatDateTime } from '../../components/relativeTime';
import { toaster } from '../../components/ui/toaster';
import {
  type Channel,
  canAddMembers,
  canDeleteChannel,
  canManageChannel,
} from '../../domain/channel';
import { isProblem } from '../../domain/problem';
import { useAgents } from '../agents/agentQueries';
import { useCurrentUser } from '../session/currentUser';
import { AddMemberForm } from './AddMemberForm';
import { ChannelBadges } from './ChannelBadges';
import { ChannelMembers } from './ChannelMembers';
import { EditChannelDialog } from './EditChannelDialog';
import { PendingInvitations } from './PendingInvitations';
import { useChannel, useDeleteChannel } from './channelQueries';

function BackLink() {
  return (
    <Link asChild textStyle="sm" color="fg.muted" mb="3">
      <RouterLink to="/channels">
        <ArrowLeft size={14} />
        Channels
      </RouterLink>
    </Link>
  );
}

interface ChannelFactsProps {
  channel: Channel;
}

function ChannelFacts({ channel }: ChannelFactsProps) {
  return (
    <SectionCard title="About">
      <DataList.Root orientation="horizontal" size="sm">
        <DataList.Item>
          <DataList.ItemLabel>Owner</DataList.ItemLabel>
          <DataList.ItemValue>
            {channel.ownerUsername ?? <Text color="fg.muted">System</Text>}
          </DataList.ItemValue>
        </DataList.Item>
        <DataList.Item>
          <DataList.ItemLabel>Members</DataList.ItemLabel>
          <DataList.ItemValue>
            {channel.memberCount} ({channel.onlineCount} online)
          </DataList.ItemValue>
        </DataList.Item>
        <DataList.Item>
          <DataList.ItemLabel>Created</DataList.ItemLabel>
          <DataList.ItemValue>
            {formatDateTime(channel.createdAt)}
          </DataList.ItemValue>
        </DataList.Item>
        <DataList.Item>
          <DataList.ItemLabel>Description</DataList.ItemLabel>
          <DataList.ItemValue>
            {channel.description === '' ? (
              <Text color="fg.muted">None</Text>
            ) : (
              <Text whiteSpace="pre-wrap">{channel.description}</Text>
            )}
          </DataList.ItemValue>
        </DataList.Item>
      </DataList.Root>
    </SectionCard>
  );
}

/** One channel: its description, members, and invitations. */
export function ChannelDetailsPage() {
  const ref = useParams()['*'] ?? '';
  const user = useCurrentUser();
  const navigate = useNavigate();
  const channel = useChannel(ref);
  const agents = useAgents();
  const deleteChannel = useDeleteChannel();

  // A channel deleted elsewhere keeps its last data in the cache; the next
  // refresh answering 404 closes the page.
  if (channel.data === undefined || isProblem(channel.error, 'not_found')) {
    return (
      <>
        <BackLink />
        {channel.isError ? (
          <ErrorAlert
            title={
              isProblem(channel.error, 'not_found')
                ? 'Channel not found'
                : 'Cannot load the channel'
            }
            error={channel.error}
          />
        ) : (
          <LoadingState />
        )}
      </>
    );
  }

  const current = channel.data;
  return (
    <>
      <BackLink />
      <PageHeader
        title={
          <Flex as="span" gap="3" align="center" wrap="wrap">
            {current.name}
            <ChannelBadges channel={current} />
          </Flex>
        }
        description={
          current.description === '' ? undefined : current.description
        }
        actions={
          <>
            {canManageChannel(current, user) && (
              <EditChannelDialog channel={current} />
            )}
            {canDeleteChannel(current, user) && (
              <ConfirmButton
                title={`Delete ${current.name}?`}
                description="Every member agent leaves the channel. This cannot be undone."
                confirmLabel="Delete"
                onConfirm={async () => {
                  await deleteChannel.mutateAsync(current.name);
                  toaster.create({
                    type: 'success',
                    title: `Deleted ${current.name}`,
                  });
                  await navigate('/channels', { replace: true });
                }}
              >
                <Trash2 />
                Delete
              </ConfirmButton>
            )}
          </>
        }
      />
      <SimpleGrid columns={{ base: 1, lg: 2 }} gap="6" alignItems="start">
        <SectionCard
          title="Members"
          description={`${current.memberCount} ${current.memberCount === 1 ? 'agent' : 'agents'} · ${current.onlineCount} online`}
        >
          <Stack gap="5">
            <ChannelMembers channel={current} user={user} />
            {canAddMembers(current, user) && (
              <>
                <Separator />
                <AddMemberForm
                  channel={current}
                  suggestions={agents.data ?? []}
                />
              </>
            )}
          </Stack>
        </SectionCard>
        <Stack gap="6">
          <ChannelFacts channel={current} />
          <PendingInvitations
            channelId={current.id}
            emptyText="No pending invitations for this channel."
          />
        </Stack>
      </SimpleGrid>
    </>
  );
}
