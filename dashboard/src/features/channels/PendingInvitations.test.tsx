import { screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';
import type { Invitation, InvitationsApi } from '../../domain/invitation';
import { createFakeApi } from '../../testing/fakeApi';
import { makeInvitation, makeUser } from '../../testing/fixtures';
import { renderApp } from '../../testing/renderApp';

describe('PendingInvitations', () => {
  it('reports an accepted invitation after its row disappears', async () => {
    let pending: Invitation[] = [makeInvitation()];
    let channelReads = 0;
    const acceptInvitation = vi.fn<InvitationsApi['acceptInvitation']>(() => {
      pending = [];
      return Promise.resolve();
    });
    const api = createFakeApi({
      session: { currentUser: () => Promise.resolve(makeUser()) },
      agents: { listAgents: () => Promise.resolve([]) },
      channels: {
        // The refreshed channel list arrives after the invitation list, so
        // the row is gone before the accept settles, as over a network.
        listChannels: () => {
          channelReads += 1;
          return new Promise((resolve) => {
            setTimeout(
              () => {
                resolve([]);
              },
              channelReads === 1 ? 0 : 100,
            );
          });
        },
      },
      invitations: {
        listInvitations: () => Promise.resolve(pending),
        acceptInvitation,
      },
    });
    const { user } = renderApp(api, '/channels');

    expect(await screen.findByText('For your agent')).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Accept' }));

    expect(
      await screen.findByText('alice/shout joined bob/lab'),
    ).toBeInTheDocument();
    expect(screen.queryByText('For your agent')).not.toBeInTheDocument();
    expect(acceptInvitation).toHaveBeenCalledWith('i-1');
  });
});
