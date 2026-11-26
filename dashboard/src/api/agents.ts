import type { Agent, AgentsApi } from '../domain/agent';
import type { HttpClient } from './httpClient';
import { JsonReader } from './jsonReader';

/** Converts a wire `Agent` object. */
export function readAgent(r: JsonReader): Agent {
  return {
    id: r.string('id'),
    ref: r.string('ref'),
    name: r.string('name'),
    description: r.string('description'),
    ownerId: r.string('owner_id'),
    ownerUsername: r.string('owner_username'),
    clientId: r.optionalString('client_id'),
    online: r.boolean('online'),
    lastSeenAt: r.optionalDate('last_seen_at'),
    createdAt: r.date('created_at'),
  };
}

// A reference may be "<username>/<name>"; the server decodes %2F inside the
// path segment back to the slash.
function agentPath(ref: string): string {
  return `/api/v1/agents/${encodeURIComponent(ref)}`;
}

/** Returns the HTTP implementation of {@link AgentsApi}. */
export function createAgentsApi(http: HttpClient): AgentsApi {
  return {
    async listAgents(query = {}) {
      const body = await http.request('GET', '/api/v1/agents', {
        query: {
          mine: query.mine === true ? 'true' : undefined,
          channel: query.channel,
        },
      });
      return new JsonReader(body, 'agents response').array('agents', (item) =>
        readAgent(item),
      );
    },
    async getAgent(ref) {
      const body = await http.request('GET', agentPath(ref));
      return readAgent(new JsonReader(body, 'agent'));
    },
    async updateAgent(ref, patch) {
      const body = await http.request('PATCH', agentPath(ref), {
        body: { name: patch.name, description: patch.description },
      });
      return readAgent(new JsonReader(body, 'agent'));
    },
    async removeAgent(ref) {
      await http.request('DELETE', agentPath(ref));
    },
  };
}
