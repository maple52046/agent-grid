import { SimpleGrid, Stack } from '@chakra-ui/react';
import { PageHeader } from '../../components/PageHeader';
import { useCurrentUser } from '../session/currentUser';
import { ClientsCard } from './ClientsCard';
import { PairingTokenCard } from './PairingTokenCard';
import { PasswordCard } from './PasswordCard';
import { ProfileCard } from './ProfileCard';
import { ServerInfoCard } from './ServerInfoCard';

/** The user's profile, password, client machines, and server information. */
export function SettingsPage() {
  const user = useCurrentUser();
  return (
    <>
      <PageHeader title="Settings" />
      <SimpleGrid columns={{ base: 1, lg: 2 }} gap="6" alignItems="start">
        <Stack gap="6">
          <ProfileCard user={user} />
          <PasswordCard />
          <ServerInfoCard />
        </Stack>
        <Stack gap="6">
          <ClientsCard />
          <PairingTokenCard serverUrl={window.location.origin} />
        </Stack>
      </SimpleGrid>
    </>
  );
}
