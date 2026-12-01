import { screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';
import type { ChannelsApi } from '../../domain/channel';
import type { SessionUser } from '../../domain/session';
import { createFakeApi } from '../../testing/fakeApi';
import { makeChannel, makeUser } from '../../testing/fixtures';
import { renderApp } from '../../testing/renderApp';

function renderChannels(viewer: SessionUser) {
  const lab = makeChannel({
    id: 'c-alice-lab',
    name: 'alice/lab',
    namespace: 'alice',
    slug: 'lab',
    system: false,
    isDefault: false,
    ownerUsername: 'alice',
  });
  const createChannel = vi.fn<ChannelsApi['createChannel']>(() =>
    Promise.resolve(lab),
  );
  const api = createFakeApi({
    session: { currentUser: () => Promise.resolve(viewer) },
    agents: { listAgents: () => Promise.resolve([]) },
    channels: {
      listChannels: () => Promise.resolve([makeChannel()]),
      getChannel: () => Promise.resolve(lab),
      listMembers: () => Promise.resolve([]),
      createChannel,
    },
    invitations: { listInvitations: () => Promise.resolve([]) },
  });
  return { ...renderApp(api, '/channels'), createChannel };
}

describe('CreateChannelDialog', () => {
  it('prefixes the name with the username and opens the new channel', async () => {
    const { user, router, createChannel } = renderChannels(makeUser());

    await user.click(
      await screen.findByRole('button', { name: 'New channel' }),
    );
    const dialog = await screen.findByRole('dialog', {
      name: 'Create channel',
    });

    expect(dialog).toHaveTextContent('alice/');
    expect(screen.queryByLabelText('System channel')).not.toBeInTheDocument();

    await user.type(screen.getByLabelText(/Name/), 'lab');
    await user.click(screen.getByRole('button', { name: 'Create' }));

    expect(
      await screen.findByRole('heading', { name: /^alice\/lab/ }),
    ).toBeInTheDocument();
    expect(router.state.location.pathname).toBe('/channels/alice/lab');
    expect(createChannel).toHaveBeenCalledWith({
      slug: 'lab',
      description: '',
      system: false,
    });
  });

  it('rejects a name the server would refuse', async () => {
    const { user } = renderChannels(makeUser());

    await user.click(
      await screen.findByRole('button', { name: 'New channel' }),
    );
    await user.type(await screen.findByLabelText(/Name/), 'Lab');

    expect(screen.getByText(/lowercase letters, digits/)).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Create' })).toBeDisabled();
  });

  it('lets an admin create an unprefixed system channel', async () => {
    const { user } = renderChannels(
      makeUser({ username: 'root', role: 'admin' }),
    );

    await user.click(
      await screen.findByRole('button', { name: 'New channel' }),
    );
    const dialog = await screen.findByRole('dialog', {
      name: 'Create channel',
    });
    expect(dialog).toHaveTextContent('root/');

    await user.click(screen.getByLabelText('System channel'));

    expect(dialog).not.toHaveTextContent('root/');
  });
});
