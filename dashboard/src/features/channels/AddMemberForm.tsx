import { Button, Field, Flex, Input } from '@chakra-ui/react';
import { UserPlus } from 'lucide-react';
import { type SubmitEvent, useId, useState } from 'react';
import { ErrorAlert } from '../../components/ErrorAlert';
import { toaster } from '../../components/ui/toaster';
import type { Agent } from '../../domain/agent';
import type { Channel } from '../../domain/channel';
import { useAddMember } from './channelQueries';

interface AddMemberFormProps {
  channel: Channel;
  /** Offered as suggestions while typing. */
  suggestions: readonly Agent[];
}

/**
 * Adds an agent by reference. The user's own agents join at once; another
 * owner's agent gets an invitation that its owner must accept.
 */
export function AddMemberForm({ channel, suggestions }: AddMemberFormProps) {
  const listId = useId();
  const add = useAddMember();
  const [agentRef, setAgentRef] = useState('');

  function submit(event: SubmitEvent<HTMLFormElement>) {
    event.preventDefault();
    const ref = agentRef.trim();
    add.mutate(
      { ref: channel.name, agentRef: ref },
      {
        onSuccess: (result) => {
          setAgentRef('');
          toaster.create(
            result.joined
              ? { type: 'success', title: `${ref} joined ${channel.name}` }
              : {
                  type: 'info',
                  title: 'Invitation sent',
                  description: `${result.invitation.agentRef} joins once its owner accepts.`,
                },
          );
        },
      },
    );
  }

  return (
    <form onSubmit={submit}>
      <Field.Root>
        <Field.Label>Add or invite an agent</Field.Label>
        <Flex gap="2" w="full" direction={{ base: 'column', sm: 'row' }}>
          <Input
            list={listId}
            placeholder="username/agent"
            autoCapitalize="none"
            spellCheck={false}
            value={agentRef}
            onChange={(e) => {
              setAgentRef(e.target.value);
            }}
          />
          <datalist id={listId}>
            {suggestions.map((agent) => (
              <option key={agent.id} value={agent.ref} />
            ))}
          </datalist>
          <Button
            type="submit"
            variant="outline"
            flexShrink={0}
            loading={add.isPending}
            disabled={agentRef.trim() === ''}
          >
            <UserPlus />
            Add
          </Button>
        </Flex>
        <Field.HelperText>
          Your own agents join directly; other owners must accept an invitation.
        </Field.HelperText>
      </Field.Root>
      {add.error !== null && (
        <Flex mt="3">
          <ErrorAlert error={add.error} />
        </Flex>
      )}
    </form>
  );
}
