import { useEffect, useRef, useState } from 'react';
import { useApi } from '../../components/apiContext';
import {
  isTerminal,
  type Message,
  type NewMessage,
} from '../../domain/message';

/** Where a test message is in its round trip. */
export type TestMessageState =
  | { phase: 'idle' }
  | { phase: 'sending' }
  | { phase: 'waiting'; message: Message }
  | { phase: 'finished'; message: Message }
  | { phase: 'failed'; error: unknown; message?: Message };

/** The state of the current test message and the way to send one. */
export interface TestMessage {
  state: TestMessageState;
  /** Sends `message`, abandoning any message still being waited on. */
  send: (message: NewMessage) => void;
}

// The server caps each wait at its long-poll limit (20 s by default).
const WAIT_SECONDS = 20;

// A server configured with a very short long-poll limit answers at once;
// pausing keeps the loop from hammering it.
const MIN_POLL_INTERVAL_MS = 1_000;

function delay(ms: number, signal: AbortSignal): Promise<void> {
  return new Promise((resolve) => {
    const timer = setTimeout(resolve, ms);
    signal.addEventListener(
      'abort',
      () => {
        clearTimeout(timer);
        resolve();
      },
      { once: true },
    );
  });
}

/**
 * Sends a message and long-polls it until it finishes. Leaving the page
 * stops the polling; the message itself keeps running on the server.
 */
export function useTestMessage(): TestMessage {
  const { messages } = useApi();
  const [state, setState] = useState<TestMessageState>({ phase: 'idle' });
  const controllerRef = useRef<AbortController | null>(null);

  useEffect(() => {
    const controllers = controllerRef;
    return () => {
      controllers.current?.abort();
    };
  }, []);

  async function run(input: NewMessage, signal: AbortSignal) {
    // A newer send or unmounting aborts the signal; from then on this run
    // must not touch the state. A function call, unlike a property read,
    // is re-evaluated after every await.
    function isCurrent() {
      return !signal.aborted;
    }

    setState({ phase: 'sending' });
    let message: Message;
    try {
      message = await messages.sendMessage(input);
    } catch (error) {
      if (isCurrent()) setState({ phase: 'failed', error });
      return;
    }
    while (!isTerminal(message.status)) {
      if (!isCurrent()) return;
      setState({ phase: 'waiting', message });
      const started = Date.now();
      try {
        message = await messages.getMessage(message.id, {
          waitSeconds: WAIT_SECONDS,
          signal,
        });
      } catch (error) {
        if (isCurrent()) setState({ phase: 'failed', error, message });
        return;
      }
      const elapsed = Date.now() - started;
      if (!isTerminal(message.status) && elapsed < MIN_POLL_INTERVAL_MS) {
        await delay(MIN_POLL_INTERVAL_MS - elapsed, signal);
      }
    }
    if (isCurrent()) setState({ phase: 'finished', message });
  }

  function send(input: NewMessage) {
    controllerRef.current?.abort();
    const controller = new AbortController();
    controllerRef.current = controller;
    void run(input, controller.signal);
  }

  return { state, send };
}
