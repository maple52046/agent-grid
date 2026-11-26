import { screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';
import type { MessagesApi } from '../../domain/message';
import { createFakeApi } from '../../testing/fakeApi';
import {
  makeAgent,
  makeChannel,
  makeMember,
  makeMessage,
  makeUser,
} from '../../testing/fixtures';
import { renderApp } from '../../testing/renderApp';

const echo = makeAgent({ ownerUsername: 'bob', name: 'echo' });
const shout = makeAgent({ name: 'shout' });

function renderDetails(messages: MessagesApi) {
  const api = createFakeApi({
    session: { currentUser: () => Promise.resolve(makeUser()) },
    agents: { getAgent: () => Promise.resolve(echo) },
    channels: {
      listChannels: () => Promise.resolve([makeChannel()]),
      listMembers: () => Promise.resolve([makeMember(echo), makeMember(shout)]),
    },
    messages,
  });
  return renderApp(api, '/agents/bob/echo');
}

describe('TestMessagePanel', () => {
  it('sends from the user’s agent in a shared channel and shows the reply', async () => {
    const queued = makeMessage({ content: 'hello' });
    const sendMessage = vi.fn<MessagesApi['sendMessage']>(() =>
      Promise.resolve(queued),
    );
    const getMessage = vi.fn<MessagesApi['getMessage']>(() =>
      Promise.resolve({ ...queued, status: 'completed', reply: 'HELLO' }),
    );
    const { user } = renderDetails({ sendMessage, getMessage });

    expect(
      await screen.findByRole('heading', { name: 'bob/echo' }),
    ).toBeInTheDocument();
    const channel = await screen.findByLabelText('Channel');
    expect(channel).toHaveValue('general');
    expect(screen.getByLabelText('From')).toHaveValue('alice/shout');

    await user.type(screen.getByLabelText('Message'), 'hello');
    await user.click(screen.getByRole('button', { name: 'Send' }));

    expect(await screen.findByLabelText('Reply')).toHaveTextContent('HELLO');
    expect(screen.getByText('completed')).toBeInTheDocument();
    expect(sendMessage).toHaveBeenCalledWith({
      channel: 'general',
      from: 'alice/shout',
      to: 'bob/echo',
      content: 'hello',
    });
    expect(getMessage).toHaveBeenCalledWith(
      'm-1',
      expect.objectContaining({ waitSeconds: 20 }),
    );
  });

  it('shows the server’s refusal', async () => {
    const { user } = renderDetails({
      sendMessage: () => Promise.reject(new Error('agent bob/echo is offline')),
      getMessage: () => Promise.reject(new Error('not expected')),
    });

    await user.type(await screen.findByLabelText('Message'), 'hello');
    await user.click(screen.getByRole('button', { name: 'Send' }));

    expect(
      await screen.findByText('The message could not be sent'),
    ).toBeInTheDocument();
    expect(screen.getByText('agent bob/echo is offline')).toBeInTheDocument();
  });
});
