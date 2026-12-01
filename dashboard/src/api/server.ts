import type { ServerApi, ServerInfo } from '../domain/serverInfo';
import type { HttpClient } from './httpClient';
import { JsonReader } from './jsonReader';

/** Converts a wire `ServerInfo` object. */
export function readServerInfo(r: JsonReader): ServerInfo {
  const limits = r.object('limits');
  return {
    version: r.string('version'),
    time: r.date('time'),
    limits: {
      concurrencyPerAgent: limits.number('concurrency_per_agent'),
      pendingPerAgent: limits.number('pending_per_agent'),
      defaultTimeoutSeconds: limits.number('default_timeout_seconds'),
      maxTimeoutSeconds: limits.number('max_timeout_seconds'),
      longPollSeconds: limits.number('long_poll_seconds'),
      heartbeatSeconds: limits.number('heartbeat_seconds'),
      offlineAfterSeconds: limits.number('offline_after_seconds'),
      maxRequestBytes: limits.number('max_request_bytes'),
      maxResultBytes: limits.number('max_result_bytes'),
    },
    signupEnabled: r.boolean('signup_enabled'),
  };
}

/** Returns the HTTP implementation of {@link ServerApi}. */
export function createServerApi(http: HttpClient): ServerApi {
  return {
    async getServerInfo() {
      const body = await http.request('GET', '/api/v1/server-info');
      return readServerInfo(new JsonReader(body, 'server info'));
    },
  };
}
