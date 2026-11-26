import {
  MESSAGE_STATUSES,
  type Message,
  type MessageStatus,
  type MessagesApi,
} from '../domain/message';
import type { HttpClient } from './httpClient';
import { JsonReader } from './jsonReader';

// A status this dashboard does not know yet is shown as unknown rather than
// failing the whole read: the message still exists and may carry a reply.
function readStatus(r: JsonReader): MessageStatus {
  const status = r.string('status');
  return MESSAGE_STATUSES.find((known) => known === status) ?? 'unknown';
}

/** Converts a wire `Message` object. */
export function readMessage(r: JsonReader): Message {
  return {
    id: r.string('id'),
    channel: r.string('channel'),
    from: r.string('from'),
    to: r.string('to'),
    content: r.string('content'),
    reply: r.optionalString('reply'),
    status: readStatus(r),
    errorCode: r.optionalString('error_code'),
    errorMessage: r.optionalString('error_message'),
    correlationId: r.string('correlation_id'),
    createdAt: r.date('created_at'),
    deadlineAt: r.date('deadline_at'),
    finishedAt: r.optionalDate('finished_at'),
  };
}

/** Returns the HTTP implementation of {@link MessagesApi}. */
export function createMessagesApi(http: HttpClient): MessagesApi {
  return {
    async sendMessage(message) {
      const body = await http.request('POST', '/api/v1/messages', {
        body: {
          channel: message.channel,
          from: message.from,
          to: message.to,
          content: message.content,
          timeout_seconds: message.timeoutSeconds,
        },
      });
      return readMessage(new JsonReader(body, 'message'));
    },
    async getMessage(id, options) {
      const body = await http.request(
        'GET',
        `/api/v1/messages/${encodeURIComponent(id)}`,
        {
          query: {
            wait:
              options === undefined
                ? undefined
                : String(Math.max(0, Math.floor(options.waitSeconds))),
          },
          signal: options?.signal,
        },
      );
      return readMessage(new JsonReader(body, 'message'));
    },
  };
}
