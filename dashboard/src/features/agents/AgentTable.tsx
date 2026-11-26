import { Link, Stack, Table, Text } from '@chakra-ui/react';
import { Link as RouterLink, useNavigate } from 'react-router';
import { PresenceBadge } from '../../components/PresenceBadge';
import { RelativeTime } from '../../components/RelativeTime';
import { agentPath } from '../../components/paths';
import type { Agent } from '../../domain/agent';

interface AgentTableProps {
  agents: readonly Agent[];
  /** Marks the viewer's own agents. */
  viewerId: string;
}

/** Lists agents in the order given; each row opens the agent's page. */
export function AgentTable({ agents, viewerId }: AgentTableProps) {
  const navigate = useNavigate();
  return (
    <Table.ScrollArea borderWidth="1px" borderRadius="l2" bg="bg">
      <Table.Root size="sm" interactive>
        <Table.Header>
          <Table.Row>
            <Table.ColumnHeader>Agent</Table.ColumnHeader>
            <Table.ColumnHeader display={{ base: 'none', md: 'table-cell' }}>
              Owner
            </Table.ColumnHeader>
            <Table.ColumnHeader>Status</Table.ColumnHeader>
            <Table.ColumnHeader display={{ base: 'none', md: 'table-cell' }}>
              Last seen
            </Table.ColumnHeader>
          </Table.Row>
        </Table.Header>
        <Table.Body>
          {agents.map((agent) => (
            <Table.Row
              key={agent.id}
              cursor="pointer"
              onClick={() => {
                void navigate(agentPath(agent.ref));
              }}
            >
              <Table.Cell maxW="md">
                <Stack gap="0.5">
                  <Link asChild fontWeight="medium" colorPalette="teal">
                    <RouterLink
                      to={agentPath(agent.ref)}
                      onClick={(e) => {
                        e.stopPropagation();
                      }}
                    >
                      {agent.ref}
                    </RouterLink>
                  </Link>
                  {agent.description !== '' && (
                    <Text color="fg.muted" textStyle="xs" lineClamp={2}>
                      {agent.description}
                    </Text>
                  )}
                  <Text
                    color="fg.muted"
                    textStyle="xs"
                    display={{ base: 'block', md: 'none' }}
                  >
                    {agent.ownerId === viewerId ? 'Yours' : agent.ownerUsername}{' '}
                    · <RelativeTime date={agent.lastSeenAt} />
                  </Text>
                </Stack>
              </Table.Cell>
              <Table.Cell display={{ base: 'none', md: 'table-cell' }}>
                {agent.ownerUsername}
                {agent.ownerId === viewerId && (
                  <Text as="span" color="fg.muted">
                    {' '}
                    (you)
                  </Text>
                )}
              </Table.Cell>
              <Table.Cell>
                <PresenceBadge online={agent.online} />
              </Table.Cell>
              <Table.Cell display={{ base: 'none', md: 'table-cell' }}>
                <RelativeTime date={agent.lastSeenAt} />
              </Table.Cell>
            </Table.Row>
          ))}
        </Table.Body>
      </Table.Root>
    </Table.ScrollArea>
  );
}
