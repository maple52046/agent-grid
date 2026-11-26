import {
  Button,
  Dialog,
  Field,
  Input,
  Stack,
  Textarea,
} from '@chakra-ui/react';
import { Pencil } from 'lucide-react';
import { type SubmitEvent, useState } from 'react';
import { ErrorAlert } from '../../components/ErrorAlert';
import { FormDialog, FormDialogFooter } from '../../components/FormDialog';
import { toaster } from '../../components/ui/toaster';
import {
  AGENT_LIMITS,
  type Agent,
  type AgentPatch,
  agentNameProblem,
} from '../../domain/agent';
import { utf8Length } from '../../domain/text';
import { useUpdateAgent } from './agentQueries';

interface EditAgentFormProps {
  agent: Agent;
  onSaved: (agent: Agent) => void;
}

function EditAgentForm({ agent, onSaved }: EditAgentFormProps) {
  const update = useUpdateAgent();
  const [name, setName] = useState(agent.name);
  const [description, setDescription] = useState(agent.description);
  const nameProblem = agentNameProblem(name);
  const descriptionTooLong =
    utf8Length(description) > AGENT_LIMITS.maxDescriptionBytes;

  function submit(event: SubmitEvent<HTMLFormElement>) {
    event.preventDefault();
    const patch: AgentPatch = {};
    if (name !== agent.name) patch.name = name;
    if (description !== agent.description) patch.description = description;
    update.mutate(
      { ref: agent.ref, patch },
      {
        onSuccess: (updated) => {
          onSaved(updated);
        },
      },
    );
  }

  return (
    <form onSubmit={submit} noValidate>
      <Dialog.Body>
        <Stack gap="4">
          {update.error !== null && <ErrorAlert error={update.error} />}
          <Field.Root invalid={nameProblem !== undefined} required>
            <Field.Label>Name</Field.Label>
            <Input
              value={name}
              autoCapitalize="none"
              spellCheck={false}
              onChange={(e) => {
                setName(e.target.value);
              }}
            />
            {nameProblem === undefined ? (
              <Field.HelperText>
                Renaming changes the reference to {agent.ownerUsername}/{name}.
              </Field.HelperText>
            ) : (
              <Field.ErrorText>{nameProblem}</Field.ErrorText>
            )}
          </Field.Root>
          <Field.Root invalid={descriptionTooLong}>
            <Field.Label>Description</Field.Label>
            <Textarea
              rows={3}
              value={description}
              onChange={(e) => {
                setDescription(e.target.value);
              }}
            />
            {descriptionTooLong && (
              <Field.ErrorText>
                Use at most {AGENT_LIMITS.maxDescriptionBytes} bytes.
              </Field.ErrorText>
            )}
          </Field.Root>
        </Stack>
      </Dialog.Body>
      <FormDialogFooter
        submitLabel="Save"
        pending={update.isPending}
        disabled={nameProblem !== undefined || descriptionTooLong}
      />
    </form>
  );
}

interface EditAgentDialogProps {
  agent: Agent;
  /** Called with the saved agent, whose reference changes on rename. */
  onSaved: (agent: Agent) => void;
}

/** Edits an agent's name and description. */
export function EditAgentDialog({ agent, onSaved }: EditAgentDialogProps) {
  const [open, setOpen] = useState(false);
  return (
    <FormDialog
      title="Edit agent"
      open={open}
      onOpenChange={setOpen}
      trigger={
        <Button size="sm" variant="outline">
          <Pencil />
          Edit
        </Button>
      }
    >
      <EditAgentForm
        agent={agent}
        onSaved={(updated) => {
          setOpen(false);
          toaster.create({ type: 'success', title: 'Agent updated' });
          onSaved(updated);
        }}
      />
    </FormDialog>
  );
}
