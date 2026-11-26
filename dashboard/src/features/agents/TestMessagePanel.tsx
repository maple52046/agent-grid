import {
  Alert,
  Box,
  Button,
  Field,
  Flex,
  NativeSelect,
  Spinner,
  Stack,
  Text,
  Textarea,
} from '@chakra-ui/react';
import { Send } from 'lucide-react';
import { type SubmitEvent, type ReactNode, useState } from 'react';
import { ErrorAlert } from '../../components/ErrorAlert';
import { LoadingState } from '../../components/LoadingState';
import { SectionCard } from '../../components/SectionCard';
import type { Agent } from '../../domain/agent';
import type { ChannelMember } from '../../domain/channel';
import {
  MAX_MESSAGE_BYTES,
  type Message,
  type MessageRoute,
} from '../../domain/message';
import { utf8Length } from '../../domain/text';
import { MessageStatusBadge } from './MessageStatusBadge';
import { useMessageRoutes } from './useMessageRoutes';
import { type TestMessageState, useTestMessage } from './useTestMessage';

// Sending from another agent exercises the real path between two agents, so
// it is preferred; the target itself sends only when it is the user's sole
// agent in the channel.
function defaultSender(
  route: MessageRoute,
  target: Agent,
): ChannelMember | undefined {
  return (
    route.senders.find((sender) => sender.id !== target.id) ?? route.senders[0]
  );
}

interface MessageDetailsProps {
  message: Message;
}

function MessageDetails({ message }: MessageDetailsProps) {
  return (
    <Stack gap="3">
      <Flex gap="2" align="center" wrap="wrap">
        <MessageStatusBadge status={message.status} />
        <Text color="fg.muted" textStyle="xs" wordBreak="break-all">
          {message.from} → {message.to} in {message.channel} · {message.id}
        </Text>
      </Flex>
      {message.reply !== undefined && (
        <Box>
          <Text textStyle="sm" fontWeight="medium" mb="1">
            Reply
          </Text>
          <Box
            as="pre"
            aria-label="Reply"
            p="3"
            borderRadius="l2"
            bg="bg.muted"
            fontFamily="mono"
            textStyle="sm"
            whiteSpace="pre-wrap"
            wordBreak="break-word"
            maxH="80"
            overflow="auto"
          >
            {message.reply}
          </Box>
        </Box>
      )}
      {(message.errorCode !== undefined ||
        message.errorMessage !== undefined) && (
        <Alert.Root status="error">
          <Alert.Indicator />
          <Alert.Content>
            <Alert.Title>{message.errorCode ?? message.status}</Alert.Title>
            {message.errorMessage !== undefined && (
              <Alert.Description>{message.errorMessage}</Alert.Description>
            )}
          </Alert.Content>
        </Alert.Root>
      )}
    </Stack>
  );
}

interface MessageOutcomeProps {
  state: TestMessageState;
}

function MessageOutcome({ state }: MessageOutcomeProps) {
  switch (state.phase) {
    case 'idle':
      return null;
    case 'sending':
      return (
        <Flex gap="2" align="center" color="fg.muted">
          <Spinner size="sm" />
          <Text textStyle="sm">Sending…</Text>
        </Flex>
      );
    case 'waiting':
      return (
        <Stack gap="3">
          <Flex gap="2" align="center" color="fg.muted">
            <Spinner size="sm" />
            <Text textStyle="sm">Waiting for the reply…</Text>
          </Flex>
          <MessageDetails message={state.message} />
        </Stack>
      );
    case 'finished':
      return <MessageDetails message={state.message} />;
    case 'failed':
      return (
        <Stack gap="3">
          <ErrorAlert
            title="The message could not be sent"
            error={state.error}
          />
          {state.message !== undefined && (
            <MessageDetails message={state.message} />
          )}
        </Stack>
      );
    default:
      return null;
  }
}

interface TestMessagePanelProps {
  target: Agent;
}

/**
 * Sends a message to `target` from one of the user's own agents in a shared
 * channel, then waits for and shows the reply.
 */
export function TestMessagePanel({ target }: TestMessagePanelProps) {
  const { routes, isPending, error } = useMessageRoutes(target);
  const { state, send } = useTestMessage();
  const [channelName, setChannelName] = useState('');
  const [senderRef, setSenderRef] = useState('');
  const [content, setContent] = useState('');

  const route =
    routes.find((candidate) => candidate.channel.name === channelName) ??
    routes[0];
  const sender =
    route === undefined
      ? undefined
      : (route.senders.find((candidate) => candidate.ref === senderRef) ??
        defaultSender(route, target));
  const bytes = utf8Length(content);
  const tooLong = bytes > MAX_MESSAGE_BYTES;
  const busy = state.phase === 'sending' || state.phase === 'waiting';

  function submit(event: SubmitEvent<HTMLFormElement>) {
    event.preventDefault();
    if (route === undefined || sender === undefined) return;
    send({
      channel: route.channel.name,
      from: sender.ref,
      to: target.ref,
      content,
    });
  }

  let body: ReactNode;
  if (isPending) {
    body = <LoadingState label="Finding shared channels…" />;
  } else if (error !== null) {
    body = <ErrorAlert title="Cannot load your channels" error={error} />;
  } else if (route === undefined || sender === undefined) {
    body = (
      <Alert.Root status="info">
        <Alert.Indicator />
        <Alert.Description>
          None of your agents shares a channel with {target.ref}. Add one of
          your agents to a channel that {target.ref} is in to test it.
        </Alert.Description>
      </Alert.Root>
    );
  } else {
    body = (
      <form onSubmit={submit}>
        <Stack gap="4">
          {!target.online && (
            <Alert.Root status="warning">
              <Alert.Indicator />
              <Alert.Description>
                {target.ref} is offline, so the server will refuse the message.
              </Alert.Description>
            </Alert.Root>
          )}
          <Flex gap="4" direction={{ base: 'column', sm: 'row' }}>
            <Field.Root>
              <Field.Label>Channel</Field.Label>
              <NativeSelect.Root>
                <NativeSelect.Field
                  value={route.channel.name}
                  onChange={(e) => {
                    setChannelName(e.target.value);
                    setSenderRef('');
                  }}
                >
                  {routes.map((candidate) => (
                    <option
                      key={candidate.channel.id}
                      value={candidate.channel.name}
                    >
                      {candidate.channel.name}
                    </option>
                  ))}
                </NativeSelect.Field>
                <NativeSelect.Indicator />
              </NativeSelect.Root>
            </Field.Root>
            <Field.Root>
              <Field.Label>From</Field.Label>
              <NativeSelect.Root>
                <NativeSelect.Field
                  value={sender.ref}
                  onChange={(e) => {
                    setSenderRef(e.target.value);
                  }}
                >
                  {route.senders.map((candidate) => (
                    <option key={candidate.id} value={candidate.ref}>
                      {candidate.ref}
                      {candidate.online ? '' : ' (offline)'}
                    </option>
                  ))}
                </NativeSelect.Field>
                <NativeSelect.Indicator />
              </NativeSelect.Root>
            </Field.Root>
          </Flex>
          <Field.Root invalid={tooLong}>
            <Field.Label>Message</Field.Label>
            <Textarea
              rows={4}
              value={content}
              placeholder={`Write a message for ${target.name}`}
              onChange={(e) => {
                setContent(e.target.value);
              }}
            />
            {tooLong ? (
              <Field.ErrorText>
                The message exceeds {MAX_MESSAGE_BYTES / 1024} KiB.
              </Field.ErrorText>
            ) : (
              <Field.HelperText>Plain text, up to 64 KiB.</Field.HelperText>
            )}
          </Field.Root>
          <Button
            type="submit"
            colorPalette="teal"
            alignSelf="flex-start"
            loading={busy}
            loadingText={state.phase === 'waiting' ? 'Waiting…' : 'Sending…'}
            disabled={content.trim() === '' || tooLong}
          >
            <Send />
            Send
          </Button>
          <MessageOutcome state={state} />
        </Stack>
      </form>
    );
  }

  return (
    <SectionCard
      title="Test message"
      description="Send a message from one of your agents and wait for the reply."
    >
      {body}
    </SectionCard>
  );
}
