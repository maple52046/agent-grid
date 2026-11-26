import { Alert, Link, Table, Text } from '@chakra-ui/react';
import { Link as RouterLink } from 'react-router';
import { ConfirmButton } from '../../components/ConfirmButton';
import { ErrorAlert } from '../../components/ErrorAlert';
import { LoadingState } from '../../components/LoadingState';
import { PresenceBadge } from '../../components/PresenceBadge';
import { RelativeTime } from '../../components/RelativeTime';
import { agentPath } from '../../components/paths';
import { toaster } from '../../components/ui/toaster';
import {
  type Channel,
  type ChannelMember,
  canRemoveMember,
  canManageChannel,
} from '../../domain/channel';
import { isProblem } from '../../domain/problem';
import type { User } from '../../domain/user';
import { useChannelMembers, useRemoveMember } from './channelQueries';

function MembersHidden() {
  return (
    <Alert.Root status="info">
      <Alert.Indicator />
      <Alert.Description>
        Members are visible to members only: the channel's owner, owners of
        member agents, and admins.
      </Alert.Description>
    </Alert.Root>
  );
}

interface MemberTableProps {
  channel: Channel;
  members: readonly ChannelMember[];
  user: User;
}

function MemberTable({ channel, members, user }: MemberTableProps) {
  const remove = useRemoveMember();
  if (members.length === 0) {
    return (
      <Text color="fg.muted" textStyle="sm">
        No agents have joined yet.
      </Text>
    );
  }
  return (
    <Table.ScrollArea>
      <Table.Root size="sm">
        <Table.Header>
          <Table.Row>
            <Table.ColumnHeader>Agent</Table.ColumnHeader>
            <Table.ColumnHeader>Status</Table.ColumnHeader>
            <Table.ColumnHeader display={{ base: 'none', md: 'table-cell' }}>
              Joined
            </Table.ColumnHeader>
            <Table.ColumnHeader />
          </Table.Row>
        </Table.Header>
        <Table.Body>
          {members.map((member) => {
            const own = member.ownerId === user.id;
            const leave = own && !canManageChannel(channel, user);
            return (
              <Table.Row key={member.id}>
                <Table.Cell>
                  <Link asChild colorPalette="teal" fontWeight="medium">
                    <RouterLink to={agentPath(member.ref)}>
                      {member.ref}
                    </RouterLink>
                  </Link>
                </Table.Cell>
                <Table.Cell>
                  <PresenceBadge online={member.online} />
                </Table.Cell>
                <Table.Cell display={{ base: 'none', md: 'table-cell' }}>
                  <RelativeTime date={member.joinedAt} />
                </Table.Cell>
                <Table.Cell textAlign="end">
                  {canRemoveMember(channel, member, user) && (
                    <ConfirmButton
                      title={
                        leave
                          ? `Take ${member.ref} out of ${channel.name}?`
                          : `Remove ${member.ref} from ${channel.name}?`
                      }
                      description="The agent can no longer discover or message the channel's members through it."
                      confirmLabel={leave ? 'Leave' : 'Remove'}
                      buttonProps={{ size: 'xs', variant: 'ghost' }}
                      onConfirm={async () => {
                        await remove.mutateAsync({
                          ref: channel.name,
                          agentId: member.id,
                        });
                        toaster.create({
                          type: 'success',
                          title: `${member.ref} left ${channel.name}`,
                        });
                      }}
                    >
                      {leave ? 'Leave' : 'Remove'}
                    </ConfirmButton>
                  )}
                </Table.Cell>
              </Table.Row>
            );
          })}
        </Table.Body>
      </Table.Root>
    </Table.ScrollArea>
  );
}

interface ChannelMembersProps {
  channel: Channel;
  user: User;
}

/** The members of `channel`, when the user may see them. */
export function ChannelMembers({ channel, user }: ChannelMembersProps) {
  const members = useChannelMembers(channel.name, channel.membersVisible);

  if (!channel.membersVisible) return <MembersHidden />;
  if (members.data !== undefined) {
    return <MemberTable channel={channel} members={members.data} user={user} />;
  }
  if (members.isError) {
    return isProblem(members.error, 'forbidden') ? (
      <MembersHidden />
    ) : (
      <ErrorAlert title="Cannot load members" error={members.error} />
    );
  }
  return <LoadingState />;
}
