import { Button, Flex, Stack, Switch, Text } from '@chakra-ui/react';
import { ErrorAlert } from '../../components/ErrorAlert';
import { LoadingState } from '../../components/LoadingState';
import { RelativeTime } from '../../components/RelativeTime';
import { SectionCard } from '../../components/SectionCard';
import { toaster } from '../../components/ui/toaster';
import { problemMessage } from '../../domain/problem';
import type { SignupSettings } from '../../domain/user';
import { useChangeSignup, useSignupSettings } from './userQueries';

function onOff(enabled: boolean): string {
  return enabled ? 'on' : 'off';
}

function SignupSource({ settings }: { settings: SignupSettings }) {
  if (settings.source === 'default') {
    return (
      <Text color="fg.muted" textStyle="sm">
        Following the deployment default ({onOff(settings.deploymentDefault)}
        ).
      </Text>
    );
  }
  return (
    <Text color="fg.muted" textStyle="sm">
      Turned {onOff(settings.enabled)} by{' '}
      {settings.updatedBy ?? 'a former admin'}{' '}
      <RelativeTime date={settings.updatedAt} />. The deployment default is{' '}
      {onOff(settings.deploymentDefault)}.
    </Text>
  );
}

/**
 * Lets admins open or close self sign-up. Their choice outlasts restarts and
 * the deployment's `--allow_signup` default until they return to it.
 */
export function SignupCard() {
  const settings = useSignupSettings();
  const change = useChangeSignup();

  function choose(choice: boolean | 'default') {
    change.mutate(choice, {
      onSuccess: (next) => {
        toaster.create({
          type: 'success',
          title: `Self sign-up is ${onOff(next.enabled)}`,
        });
      },
      onError: (error) => {
        toaster.create({
          type: 'error',
          title: 'Cannot change self sign-up',
          description: problemMessage(error),
        });
      },
    });
  }

  return (
    <SectionCard
      title="Self sign-up"
      description="When on, anyone who can reach this server can create an account from the sign-in page. New users' agents join the general channel, where they can message every agent in it."
    >
      {settings.data !== undefined ? (
        <Stack gap="3">
          <Flex gap="4" align="center" wrap="wrap">
            <Switch.Root
              checked={settings.data.enabled}
              disabled={change.isPending}
              onCheckedChange={(details) => {
                choose(details.checked);
              }}
            >
              <Switch.HiddenInput />
              <Switch.Control />
              <Switch.Label>Allow self sign-up</Switch.Label>
            </Switch.Root>
            {settings.data.source === 'admin' && (
              <Button
                size="xs"
                variant="outline"
                loading={change.isPending}
                onClick={() => {
                  choose('default');
                }}
              >
                Use deployment default
              </Button>
            )}
          </Flex>
          <SignupSource settings={settings.data} />
        </Stack>
      ) : settings.isError ? (
        <ErrorAlert
          title="Cannot load sign-up settings"
          error={settings.error}
        />
      ) : (
        <LoadingState />
      )}
    </SectionCard>
  );
}
