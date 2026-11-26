import { Code, EmptyState, SimpleGrid, VStack } from '@chakra-ui/react';
import { Bot } from 'lucide-react';
import { useState } from 'react';
import { ErrorAlert } from '../../components/ErrorAlert';
import { LoadingState } from '../../components/LoadingState';
import { PageHeader } from '../../components/PageHeader';
import { StatCard } from '../../components/StatCard';
import {
  type Agent,
  type AgentFilter,
  countOnline,
  filterAgents,
} from '../../domain/agent';
import { useCurrentUser } from '../session/currentUser';
import { AgentFilterBar } from './AgentFilterBar';
import { AgentTable } from './AgentTable';
import { useAgents } from './agentQueries';

const NO_FILTER: AgentFilter = { text: '', presence: 'all', mineOnly: false };

interface AgentListProps {
  agents: readonly Agent[];
  filter: AgentFilter;
  viewerId: string;
}

function AgentList({ agents, filter, viewerId }: AgentListProps) {
  const visible = filterAgents(agents, filter, viewerId);
  if (visible.length > 0) {
    return <AgentTable agents={visible} viewerId={viewerId} />;
  }
  return (
    <EmptyState.Root borderWidth="1px" borderRadius="l2" bg="bg">
      <EmptyState.Content>
        <EmptyState.Indicator>
          <Bot />
        </EmptyState.Indicator>
        <VStack textAlign="center">
          <EmptyState.Title>
            {agents.length === 0 ? 'No agents yet' : 'No matching agents'}
          </EmptyState.Title>
          <EmptyState.Description>
            {agents.length === 0 ? (
              <>
                Register one from a connected machine with{' '}
                <Code>agentgrid agent add</Code>.
              </>
            ) : (
              'Try another search or filter.'
            )}
          </EmptyState.Description>
        </VStack>
      </EmptyState.Content>
    </EmptyState.Root>
  );
}

/** The default page: every agent the user may see, with search and filters. */
export function AgentsPage() {
  const user = useCurrentUser();
  const agents = useAgents();
  const [filter, setFilter] = useState<AgentFilter>(NO_FILTER);

  return (
    <>
      <PageHeader
        title="Agents"
        description="Your agents and the agents that share a channel with them."
      />
      <SimpleGrid columns={2} gap="4" mb="6" maxW="md">
        <StatCard
          label="Online"
          value={agents.data === undefined ? '–' : countOnline(agents.data)}
        />
        <StatCard label="Registered" value={agents.data?.length ?? '–'} />
      </SimpleGrid>
      <AgentFilterBar filter={filter} onChange={setFilter} />
      {agents.data !== undefined ? (
        <AgentList agents={agents.data} filter={filter} viewerId={user.id} />
      ) : agents.isError ? (
        <ErrorAlert title="Cannot load agents" error={agents.error} />
      ) : (
        <LoadingState />
      )}
    </>
  );
}
