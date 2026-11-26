import { Code, DataList, Link, SimpleGrid, Text } from '@chakra-ui/react';
import { ArrowLeft, Trash2 } from 'lucide-react';
import { Link as RouterLink, useNavigate, useParams } from 'react-router';
import { ConfirmButton } from '../../components/ConfirmButton';
import { ErrorAlert } from '../../components/ErrorAlert';
import { LoadingState } from '../../components/LoadingState';
import { PageHeader } from '../../components/PageHeader';
import { PresenceBadge } from '../../components/PresenceBadge';
import { RelativeTime } from '../../components/RelativeTime';
import { SectionCard } from '../../components/SectionCard';
import { agentPath } from '../../components/paths';
import { formatDateTime } from '../../components/relativeTime';
import { toaster } from '../../components/ui/toaster';
import { type Agent, canManageAgent } from '../../domain/agent';
import { isProblem } from '../../domain/problem';
import { useCurrentUser } from '../session/currentUser';
import { EditAgentDialog } from './EditAgentDialog';
import { TestMessagePanel } from './TestMessagePanel';
import { useAgent, useRemoveAgent } from './agentQueries';

function BackLink() {
  return (
    <Link asChild textStyle="sm" color="fg.muted" mb="3">
      <RouterLink to="/">
        <ArrowLeft size={14} />
        Agents
      </RouterLink>
    </Link>
  );
}

interface AgentFactsProps {
  agent: Agent;
}

function AgentFacts({ agent }: AgentFactsProps) {
  return (
    <SectionCard title="Details">
      <DataList.Root orientation="horizontal" size="sm">
        <DataList.Item>
          <DataList.ItemLabel>Reference</DataList.ItemLabel>
          <DataList.ItemValue>
            <Code wordBreak="break-all">{agent.ref}</Code>
          </DataList.ItemValue>
        </DataList.Item>
        <DataList.Item>
          <DataList.ItemLabel>ID</DataList.ItemLabel>
          <DataList.ItemValue>
            <Code wordBreak="break-all">{agent.id}</Code>
          </DataList.ItemValue>
        </DataList.Item>
        <DataList.Item>
          <DataList.ItemLabel>Name</DataList.ItemLabel>
          <DataList.ItemValue>{agent.name}</DataList.ItemValue>
        </DataList.Item>
        <DataList.Item>
          <DataList.ItemLabel>Description</DataList.ItemLabel>
          <DataList.ItemValue>
            {agent.description === '' ? (
              <Text color="fg.muted">None</Text>
            ) : (
              <Text whiteSpace="pre-wrap">{agent.description}</Text>
            )}
          </DataList.ItemValue>
        </DataList.Item>
        <DataList.Item>
          <DataList.ItemLabel>Owner</DataList.ItemLabel>
          <DataList.ItemValue>{agent.ownerUsername}</DataList.ItemValue>
        </DataList.Item>
        <DataList.Item>
          <DataList.ItemLabel>Status</DataList.ItemLabel>
          <DataList.ItemValue>
            <PresenceBadge online={agent.online} />
          </DataList.ItemValue>
        </DataList.Item>
        <DataList.Item>
          <DataList.ItemLabel>Last seen</DataList.ItemLabel>
          <DataList.ItemValue>
            <RelativeTime date={agent.lastSeenAt} />
          </DataList.ItemValue>
        </DataList.Item>
        <DataList.Item>
          <DataList.ItemLabel>Registered</DataList.ItemLabel>
          <DataList.ItemValue>
            {formatDateTime(agent.createdAt)}
          </DataList.ItemValue>
        </DataList.Item>
        {agent.clientId !== undefined && (
          <DataList.Item>
            <DataList.ItemLabel>Client</DataList.ItemLabel>
            <DataList.ItemValue>
              <Code wordBreak="break-all">{agent.clientId}</Code>
            </DataList.ItemValue>
          </DataList.Item>
        )}
      </DataList.Root>
    </SectionCard>
  );
}

/** One agent: its details, management actions, and a test message panel. */
export function AgentDetailsPage() {
  const ref = useParams()['*'] ?? '';
  const user = useCurrentUser();
  const navigate = useNavigate();
  const agent = useAgent(ref);
  const remove = useRemoveAgent();

  // An agent removed elsewhere keeps its last data in the cache; the next
  // refresh answering 404 closes the page.
  if (agent.data === undefined || isProblem(agent.error, 'not_found')) {
    return (
      <>
        <BackLink />
        {agent.isError ? (
          <ErrorAlert
            title={
              isProblem(agent.error, 'not_found')
                ? 'Agent not found'
                : 'Cannot load the agent'
            }
            error={agent.error}
          />
        ) : (
          <LoadingState />
        )}
      </>
    );
  }

  const current = agent.data;
  const manageable = canManageAgent(current, user);
  return (
    <>
      <BackLink />
      <PageHeader
        title={current.ref}
        description={
          current.description === '' ? undefined : current.description
        }
        actions={
          manageable ? (
            <>
              <EditAgentDialog
                agent={current}
                onSaved={(updated) => {
                  if (updated.ref !== current.ref) {
                    void navigate(agentPath(updated.ref), { replace: true });
                  }
                }}
              />
              <ConfirmButton
                title={`Unregister ${current.ref}?`}
                description="The agent is removed from the registry and from every channel it belongs to. This cannot be undone."
                confirmLabel="Unregister"
                onConfirm={async () => {
                  await remove.mutateAsync(current.ref);
                  toaster.create({
                    type: 'success',
                    title: `Unregistered ${current.ref}`,
                  });
                  await navigate('/', { replace: true });
                }}
              >
                <Trash2 />
                Unregister
              </ConfirmButton>
            </>
          ) : undefined
        }
      />
      <SimpleGrid columns={{ base: 1, lg: 2 }} gap="6" alignItems="start">
        <AgentFacts agent={current} />
        <TestMessagePanel target={current} />
      </SimpleGrid>
    </>
  );
}
