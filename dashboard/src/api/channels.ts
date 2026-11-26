import type { Channel, ChannelMember, ChannelsApi } from '../domain/channel';
import { readAgent } from './agents';
import type { HttpClient } from './httpClient';
import { readInvitation } from './invitations';
import { JsonReader } from './jsonReader';

/** Converts a wire `Channel` object. */
export function readChannel(r: JsonReader): Channel {
  return {
    id: r.string('id'),
    name: r.string('name'),
    namespace: r.string('namespace'),
    slug: r.string('slug'),
    description: r.string('description'),
    ownerUsername: r.optionalString('owner_username'),
    system: r.boolean('system'),
    isDefault: r.boolean('is_default'),
    memberCount: r.number('member_count'),
    onlineCount: r.number('online_count'),
    membersVisible: r.boolean('members_visible'),
    isMember: r.boolean('is_member'),
    createdAt: r.date('created_at'),
  };
}

function readMember(r: JsonReader): ChannelMember {
  return { ...readAgent(r), joinedAt: r.date('joined_at') };
}

// A user channel's name is "<username>/<slug>"; the server decodes %2F
// inside the path segment back to the slash.
function channelPath(ref: string): string {
  return `/api/v1/channels/${encodeURIComponent(ref)}`;
}

/** Returns the HTTP implementation of {@link ChannelsApi}. */
export function createChannelsApi(http: HttpClient): ChannelsApi {
  return {
    async listChannels(query = {}) {
      const body = await http.request('GET', '/api/v1/channels', {
        query: { related: query.related === true ? 'true' : undefined },
      });
      return new JsonReader(body, 'channels response').array(
        'channels',
        (item) => readChannel(item),
      );
    },
    async getChannel(ref) {
      const body = await http.request('GET', channelPath(ref));
      return readChannel(new JsonReader(body, 'channel'));
    },
    async createChannel(channel) {
      const body = await http.request('POST', '/api/v1/channels', {
        body: {
          slug: channel.slug,
          description: channel.description,
          system: channel.system,
        },
      });
      return readChannel(new JsonReader(body, 'channel'));
    },
    async updateChannel(ref, description) {
      const body = await http.request('PATCH', channelPath(ref), {
        body: { description },
      });
      return readChannel(new JsonReader(body, 'channel'));
    },
    async deleteChannel(ref) {
      await http.request('DELETE', channelPath(ref));
    },
    async listMembers(ref) {
      const body = await http.request('GET', `${channelPath(ref)}/members`);
      return new JsonReader(body, 'members response').array('members', (item) =>
        readMember(item),
      );
    },
    async addMember(ref, agentRef) {
      const body = await http.request('POST', `${channelPath(ref)}/members`, {
        body: { agent: agentRef },
      });
      const r = new JsonReader(body, 'add member response');
      if (r.boolean('joined')) return { joined: true };
      return {
        joined: false,
        invitation: readInvitation(r.object('invitation')),
      };
    },
    async removeMember(ref, agentId) {
      await http.request(
        'DELETE',
        `${channelPath(ref)}/members/${encodeURIComponent(agentId)}`,
      );
    },
  };
}
