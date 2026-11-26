import '@testing-library/jest-dom/vitest';
import { cleanup } from '@testing-library/react';
import { afterEach, vi } from 'vitest';

// Vitest runs without globals, so Testing Library cannot register its own
// cleanup hook.
afterEach(() => {
  cleanup();
});

// jsdom lacks the layout and media APIs that Chakra UI's components and
// next-themes query; these stand-ins report a static, light-mode screen.
Object.defineProperty(window, 'matchMedia', {
  writable: true,
  value: vi.fn((query: string) => ({
    matches: false,
    media: query,
    onchange: null,
    addListener: vi.fn(),
    removeListener: vi.fn(),
    addEventListener: vi.fn(),
    removeEventListener: vi.fn(),
    dispatchEvent: vi.fn(),
  })),
});

class ResizeObserverStub {
  observe() {
    // Layout never changes in jsdom.
  }
  unobserve() {
    // Layout never changes in jsdom.
  }
  disconnect() {
    // Layout never changes in jsdom.
  }
}

window.ResizeObserver = ResizeObserverStub;
window.scrollTo = vi.fn();
Element.prototype.scrollTo = vi.fn();
Element.prototype.scrollIntoView = vi.fn();
