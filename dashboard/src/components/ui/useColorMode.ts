import { useTheme } from 'next-themes';

/** The two color schemes the dashboard renders. */
export type ColorMode = 'light' | 'dark';

/** The current color mode and a way to flip it. */
export interface ColorModeControls {
  colorMode: ColorMode;
  toggleColorMode: () => void;
}

/**
 * Returns the resolved color mode. Before next-themes has read the stored
 * preference (or the system setting), it reports `light`.
 */
export function useColorMode(): ColorModeControls {
  const { resolvedTheme, forcedTheme, setTheme } = useTheme();
  const colorMode: ColorMode =
    (forcedTheme ?? resolvedTheme) === 'dark' ? 'dark' : 'light';
  return {
    colorMode,
    toggleColorMode: () => {
      setTheme(colorMode === 'dark' ? 'light' : 'dark');
    },
  };
}
