import { Button, Field, Input, Stack } from '@chakra-ui/react';
import { type SubmitEvent, useState } from 'react';
import { ErrorAlert } from '../../components/ErrorAlert';
import { SectionCard } from '../../components/SectionCard';
import { toaster } from '../../components/ui/toaster';
import type { User } from '../../domain/user';
import { useUpdateProfile } from './settingsQueries';

interface ProfileCardProps {
  user: User;
}

/** Shows the user's account and edits the display name. */
export function ProfileCard({ user }: ProfileCardProps) {
  const update = useUpdateProfile();
  const [displayName, setDisplayName] = useState(user.displayName);

  function submit(event: SubmitEvent<HTMLFormElement>) {
    event.preventDefault();
    update.mutate(displayName.trim(), {
      onSuccess: () => {
        toaster.create({ type: 'success', title: 'Profile saved' });
      },
    });
  }

  return (
    <SectionCard title="Profile">
      <form onSubmit={submit}>
        <Stack gap="4">
          {update.error !== null && <ErrorAlert error={update.error} />}
          <Field.Root disabled>
            <Field.Label>Username</Field.Label>
            <Input value={user.username} readOnly />
            <Field.HelperText>Role: {user.role}</Field.HelperText>
          </Field.Root>
          <Field.Root>
            <Field.Label>Display name</Field.Label>
            <Input
              value={displayName}
              autoComplete="name"
              onChange={(e) => {
                setDisplayName(e.target.value);
              }}
            />
          </Field.Root>
          <Button
            type="submit"
            alignSelf="flex-start"
            colorPalette="teal"
            loading={update.isPending}
            disabled={displayName.trim() === user.displayName}
          >
            Save
          </Button>
        </Stack>
      </form>
    </SectionCard>
  );
}
