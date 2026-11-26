import { ChakraProvider, defaultSystem } from '@chakra-ui/react';
import { ThemeProvider } from 'next-themes';
import type { ReactNode } from 'react';

interface UiProviderProps {
  children: ReactNode;
}

/**
 * Provides the Chakra UI design system and the light/dark color mode, which
 * next-themes stores per browser and applies as a class on `<html>`.
 */
export function UiProvider({ children }: UiProviderProps) {
  return (
    <ChakraProvider value={defaultSystem}>
      {/* next-themes renders an inline script for server-rendered pages. React
          never runs scripts it renders in the browser, so in this
          client-rendered app the script is marked as data, which also keeps
          React from warning about it. */}
      <ThemeProvider
        attribute="class"
        disableTransitionOnChange
        scriptProps={{ type: 'application/json' }}
      >
        {children}
      </ThemeProvider>
    </ChakraProvider>
  );
}
