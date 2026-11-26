import { ClientOnly, IconButton, Skeleton } from '@chakra-ui/react';
import { Moon, Sun } from 'lucide-react';
import { useColorMode } from './useColorMode';

/** Switches between the light and dark color modes. */
export function ColorModeButton() {
  const { colorMode, toggleColorMode } = useColorMode();
  const next = colorMode === 'dark' ? 'light' : 'dark';
  return (
    <ClientOnly fallback={<Skeleton boxSize="8" />}>
      <IconButton
        aria-label={`Switch to ${next} mode`}
        variant="ghost"
        size="sm"
        onClick={toggleColorMode}
      >
        {colorMode === 'dark' ? <Moon /> : <Sun />}
      </IconButton>
    </ClientOnly>
  );
}
