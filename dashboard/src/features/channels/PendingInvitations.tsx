import { Badge, Button, Flex, Link, Stack, Text } from '@chakra-ui/react';
import { Link as RouterLink } from 'react-router';
import { ErrorAlert } from '../../components/ErrorAlert';
import { RelativeTime } from '../../components/RelativeTime';
import { SectionCard } from '../../components/SectionCard';
import { agentPath, channelPath } from '../../components/paths';
import { toaster } from '../../components/ui/toaster';
import type { Invitation } from '../../domain/invitation';
import { problemMessage } from '../../domain/problem';
import { useDecideInvitation, usePendingInvitations } from './channelQueries';

interface InvitationRowProps {
  invitation: Invitation;
  /** Leaves out the channel name when the list is already about one channel. */
  showChannel: boolean;
}

function InvitationRow({ invitation, showChannel }: InvitationRowProps) {
  const decide = useDecideInvitation();

  // The refreshed list drops this row as soon as the decision lands, and
  // callbacks passed to `mutate` never run once the row has unmounted, so
  // the outcome is reported from the awaited promise instead.
  async function act(accept: boolean, done: string) {
    try {
      await decide.mutateAsync({ id: invitation.id, accept });
      toaster.create({ type: 'success', title: done });
    } catch (error) {
      toaster.create({
        type: 'error',
        title: 'The invitation could not be updated',
        description: problemMessage(error),
      });
    }
  }

  return (
    <Flex
      gap="3"
      py="2"
      align={{ base: 'flex-start', sm: 'center' }}
      direction={{ base: 'column', sm: 'row' }}
      justify="space-between"
      borderBottomWidth="1px"
      _last={{ borderBottomWidth: 0 }}
    >
      <Stack gap="0.5" minW="0">
        <Flex gap="2" align="center" wrap="wrap">
          <Badge colorPalette={invitation.incoming ? 'orange' : 'gray'}>
            {invitation.incoming ? 'For your agent' : 'Sent'}
          </Badge>
          <Text textStyle="sm" wordBreak="break-word">
            <Link asChild colorPalette="teal">
              <RouterLink to={agentPath(invitation.agentRef)}>
                {invitation.agentRef}
              </RouterLink>
            </Link>
            {showChannel && (
              <>
                {' → '}
                <Link asChild colorPalette="teal">
                  <RouterLink to={channelPath(invitation.channelName)}>
                    {invitation.channelName}
                  </RouterLink>
                </Link>
              </>
            )}
          </Text>
        </Flex>
        <Text color="fg.muted" textStyle="xs">
          Invited by {invitation.invitedBy} ·{' '}
          <RelativeTime date={invitation.createdAt} />
        </Text>
      </Stack>
      <Flex gap="2" flexShrink={0}>
        {invitation.incoming ? (
          <>
            <Button
              size="xs"
              colorPalette="teal"
              loading={decide.isPending && decide.variables.accept}
              disabled={decide.isPending}
              onClick={() => {
                void act(
                  true,
                  `${invitation.agentRef} joined ${invitation.channelName}`,
                );
              }}
            >
              Accept
            </Button>
            <Button
              size="xs"
              variant="outline"
              loading={decide.isPending && !decide.variables.accept}
              disabled={decide.isPending}
              onClick={() => {
                void act(false, 'Invitation declined');
              }}
            >
              Decline
            </Button>
          </>
        ) : (
          <Button
            size="xs"
            variant="outline"
            loading={decide.isPending}
            onClick={() => {
              void act(false, 'Invitation canceled');
            }}
          >
            Cancel
          </Button>
        )}
      </Flex>
    </Flex>
  );
}

interface PendingInvitationsProps {
  /** Only invitations into this channel; otherwise all of them. */
  channelId?: string;
  /** Rendered when nothing is pending; without it the section disappears. */
  emptyText?: string;
}

/**
 * Lists pending invitations: incoming ones for the user's agents, which the
 * user accepts or declines, and ones the user sent, which the user may
 * cancel.
 */
export function PendingInvitations({
  channelId,
  emptyText,
}: PendingInvitationsProps) {
  const invitations = usePendingInvitations();
  const shown = (invitations.data ?? []).filter(
    (invitation) =>
      channelId === undefined || invitation.channelId === channelId,
  );

  if (invitations.isError && invitations.data === undefined) {
    return (
      <ErrorAlert title="Cannot load invitations" error={invitations.error} />
    );
  }
  if (shown.length === 0 && emptyText === undefined) return null;

  return (
    <SectionCard title="Pending invitations">
      {shown.length === 0 ? (
        <Text color="fg.muted" textStyle="sm">
          {emptyText}
        </Text>
      ) : (
        <Stack gap="0">
          {shown.map((invitation) => (
            <InvitationRow
              key={invitation.id}
              invitation={invitation}
              showChannel={channelId === undefined}
            />
          ))}
        </Stack>
      )}
    </SectionCard>
  );
}
