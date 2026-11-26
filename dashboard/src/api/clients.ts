import type {
  ClientInfo,
  ClientMachine,
  ClientsApi,
  PairingRequest,
} from '../domain/clientMachine';
import { isProblem } from '../domain/problem';
import type { HttpClient } from './httpClient';
import { JsonReader } from './jsonReader';

function readClientInfo(r: JsonReader): ClientInfo {
  return {
    name: r.string('name'),
    os: r.string('os'),
    arch: r.string('arch'),
    version: r.string('version'),
  };
}

/** Converts a wire `Client` object. */
export function readClientMachine(r: JsonReader): ClientMachine {
  return {
    ...readClientInfo(r),
    id: r.string('id'),
    createdAt: r.date('created_at'),
    lastSeenAt: r.optionalDate('last_seen_at'),
    revoked: r.boolean('revoked'),
    online: r.boolean('online'),
  };
}

function readPairing(r: JsonReader): PairingRequest {
  return {
    userCode: r.string('user_code'),
    client: readClientInfo(r.object('client')),
    expiresAt: r.date('expires_at'),
  };
}

/** Returns the HTTP implementation of {@link ClientsApi}. */
export function createClientsApi(http: HttpClient): ClientsApi {
  return {
    async listClients() {
      const body = await http.request('GET', '/api/v1/clients');
      return new JsonReader(body, 'clients response').array('clients', (item) =>
        readClientMachine(item),
      );
    },
    async revokeClient(id) {
      await http.request('DELETE', `/api/v1/clients/${encodeURIComponent(id)}`);
    },
    async createPairingToken() {
      const body = await http.request('POST', '/api/v1/pairing-tokens');
      const r = new JsonReader(body, 'pairing token');
      return { token: r.string('token'), expiresAt: r.date('expires_at') };
    },
    async getPairing(code) {
      let body: unknown;
      try {
        body = await http.request(
          'GET',
          `/api/v1/pairings/${encodeURIComponent(code)}`,
        );
      } catch (error) {
        if (isProblem(error, 'not_found')) return undefined;
        throw error;
      }
      return readPairing(new JsonReader(body, 'pairing'));
    },
    async decidePairing(code, approve) {
      await http.request('POST', '/api/v1/pairings/decide', {
        body: { user_code: code, approve },
      });
    },
  };
}
