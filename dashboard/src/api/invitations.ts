import {
  INVITATION_STATUSES,
  type Invitation,
  type InvitationsApi,
} from '../domain/invitation';
import type { HttpClient } from './httpClient';
import { JsonReader } from './jsonReader';

/** Converts a wire `Invitation` object. */
export function readInvitation(r: JsonReader): Invitation {
  return {
    id: r.string('id'),
    channelId: r.string('channel_id'),
    channelName: r.string('channel_name'),
    agentId: r.string('agent_id'),
    agentRef: r.string('agent_ref'),
    invitedBy: r.string('invited_by'),
    status: r.oneOf('status', INVITATION_STATUSES),
    incoming: r.boolean('incoming'),
    createdAt: r.date('created_at'),
    decidedAt: r.optionalDate('decided_at'),
  };
}

function invitationPath(id: string, action: 'accept' | 'decline'): string {
  return `/api/v1/invitations/${encodeURIComponent(id)}/${action}`;
}

/** Returns the HTTP implementation of {@link InvitationsApi}. */
export function createInvitationsApi(http: HttpClient): InvitationsApi {
  return {
    async listInvitations(status) {
      const body = await http.request('GET', '/api/v1/invitations', {
        query: { status },
      });
      return new JsonReader(body, 'invitations response').array(
        'invitations',
        (item) => readInvitation(item),
      );
    },
    async acceptInvitation(id) {
      await http.request('POST', invitationPath(id, 'accept'));
    },
    async declineInvitation(id) {
      await http.request('POST', invitationPath(id, 'decline'));
    },
  };
}
