import {
  Button,
  Dialog,
  Field,
  Input,
  InputGroup,
  Stack,
  Switch,
  Textarea,
} from '@chakra-ui/react';
import { Plus } from 'lucide-react';
import { type SubmitEvent, useState } from 'react';
import { useNavigate } from 'react-router';
import { ErrorAlert } from '../../components/ErrorAlert';
import { FormDialog, FormDialogFooter } from '../../components/FormDialog';
import { channelPath } from '../../components/paths';
import { toaster } from '../../components/ui/toaster';
import { CHANNEL_LIMITS, channelSlugProblem } from '../../domain/channel';
import { utf8Length } from '../../domain/text';
import { isAdmin, type User } from '../../domain/user';
import { useCreateChannel } from './channelQueries';

interface CreateChannelFormProps {
  user: User;
  onCreated: () => void;
}

function CreateChannelForm({ user, onCreated }: CreateChannelFormProps) {
  const navigate = useNavigate();
  const create = useCreateChannel();
  const [slug, setSlug] = useState('');
  const [description, setDescription] = useState('');
  const [system, setSystem] = useState(false);
  const slugProblem = slug === '' ? undefined : channelSlugProblem(slug);
  const descriptionTooLong =
    utf8Length(description) > CHANNEL_LIMITS.maxDescriptionBytes;

  function submit(event: SubmitEvent<HTMLFormElement>) {
    event.preventDefault();
    create.mutate(
      { slug, description, system },
      {
        onSuccess: (channel) => {
          onCreated();
          toaster.create({ type: 'success', title: `Created ${channel.name}` });
          void navigate(channelPath(channel.name));
        },
      },
    );
  }

  return (
    <form onSubmit={submit} noValidate>
      <Dialog.Body>
        <Stack gap="4">
          {create.error !== null && <ErrorAlert error={create.error} />}
          <Field.Root invalid={slugProblem !== undefined} required>
            <Field.Label>Name</Field.Label>
            <InputGroup startAddon={system ? undefined : `${user.username}/`}>
              <Input
                value={slug}
                placeholder="research"
                autoCapitalize="none"
                spellCheck={false}
                onChange={(e) => {
                  setSlug(e.target.value);
                }}
              />
            </InputGroup>
            {slugProblem === undefined ? (
              <Field.HelperText>
                {system
                  ? 'System channels have no owner prefix and are managed by admins.'
                  : 'Your username prefixes the name, so it is unique across users.'}
              </Field.HelperText>
            ) : (
              <Field.ErrorText>{slugProblem}</Field.ErrorText>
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
                Use at most {CHANNEL_LIMITS.maxDescriptionBytes} bytes.
              </Field.ErrorText>
            )}
          </Field.Root>
          {isAdmin(user) && (
            <Switch.Root
              checked={system}
              onCheckedChange={(details) => {
                setSystem(details.checked);
              }}
            >
              <Switch.HiddenInput />
              <Switch.Control />
              <Switch.Label>System channel</Switch.Label>
            </Switch.Root>
          )}
        </Stack>
      </Dialog.Body>
      <FormDialogFooter
        submitLabel="Create"
        pending={create.isPending}
        disabled={
          slug === '' || slugProblem !== undefined || descriptionTooLong
        }
      />
    </form>
  );
}

interface CreateChannelDialogProps {
  user: User;
}

/** Creates a channel owned by `user`, or a system channel for admins. */
export function CreateChannelDialog({ user }: CreateChannelDialogProps) {
  const [open, setOpen] = useState(false);
  return (
    <FormDialog
      title="Create channel"
      open={open}
      onOpenChange={setOpen}
      trigger={
        <Button size="sm" colorPalette="teal">
          <Plus />
          New channel
        </Button>
      }
    >
      <CreateChannelForm
        user={user}
        onCreated={() => {
          setOpen(false);
        }}
      />
    </FormDialog>
  );
}
