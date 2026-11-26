import { Button, Dialog, Field, Stack, Textarea } from '@chakra-ui/react';
import { Pencil } from 'lucide-react';
import { type SubmitEvent, useState } from 'react';
import { ErrorAlert } from '../../components/ErrorAlert';
import { FormDialog, FormDialogFooter } from '../../components/FormDialog';
import { toaster } from '../../components/ui/toaster';
import { CHANNEL_LIMITS, type Channel } from '../../domain/channel';
import { utf8Length } from '../../domain/text';
import { useUpdateChannel } from './channelQueries';

interface EditChannelFormProps {
  channel: Channel;
  onSaved: () => void;
}

function EditChannelForm({ channel, onSaved }: EditChannelFormProps) {
  const update = useUpdateChannel();
  const [description, setDescription] = useState(channel.description);
  const tooLong = utf8Length(description) > CHANNEL_LIMITS.maxDescriptionBytes;

  function submit(event: SubmitEvent<HTMLFormElement>) {
    event.preventDefault();
    update.mutate(
      { ref: channel.name, description },
      {
        onSuccess: () => {
          onSaved();
        },
      },
    );
  }

  return (
    <form onSubmit={submit} noValidate>
      <Dialog.Body>
        <Stack gap="4">
          {update.error !== null && <ErrorAlert error={update.error} />}
          <Field.Root invalid={tooLong}>
            <Field.Label>Description</Field.Label>
            <Textarea
              rows={4}
              value={description}
              onChange={(e) => {
                setDescription(e.target.value);
              }}
            />
            {tooLong && (
              <Field.ErrorText>
                Use at most {CHANNEL_LIMITS.maxDescriptionBytes} bytes.
              </Field.ErrorText>
            )}
          </Field.Root>
        </Stack>
      </Dialog.Body>
      <FormDialogFooter
        submitLabel="Save"
        pending={update.isPending}
        disabled={tooLong}
      />
    </form>
  );
}

interface EditChannelDialogProps {
  channel: Channel;
}

/** Edits a channel's description. */
export function EditChannelDialog({ channel }: EditChannelDialogProps) {
  const [open, setOpen] = useState(false);
  return (
    <FormDialog
      title={`Edit ${channel.name}`}
      open={open}
      onOpenChange={setOpen}
      trigger={
        <Button size="sm" variant="outline">
          <Pencil />
          Edit
        </Button>
      }
    >
      <EditChannelForm
        channel={channel}
        onSaved={() => {
          setOpen(false);
          toaster.create({ type: 'success', title: 'Channel updated' });
        }}
      />
    </FormDialog>
  );
}
