import { useSyncExternalStore } from 'react';

const TICK_MS = 15_000;

// One shared clock for every relative timestamp on screen, so they all move
// together and only one interval runs however many are mounted.
let now = Date.now();
let timer: ReturnType<typeof setInterval> | undefined;
const listeners = new Set<() => void>();

function subscribe(listener: () => void): () => void {
  listeners.add(listener);
  if (timer === undefined) {
    now = Date.now();
    timer = setInterval(() => {
      now = Date.now();
      for (const notify of listeners) notify();
    }, TICK_MS);
  }
  return () => {
    listeners.delete(listener);
    if (listeners.size === 0) {
      clearInterval(timer);
      timer = undefined;
    }
  };
}

function getSnapshot(): number {
  return now;
}

/**
 * Returns the current time in epoch milliseconds, refreshed every few
 * seconds while any component uses it. Reading the clock through this hook
 * keeps rendering pure.
 */
export function useNow(): number {
  return useSyncExternalStore(subscribe, getSnapshot);
}
