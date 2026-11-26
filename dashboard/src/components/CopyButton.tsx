import { Clipboard, IconButton } from '@chakra-ui/react';

interface CopyButtonProps {
  value: string;
  /** Names what is copied, for assistive technology. */
  label: string;
}

/** Copies `value` to the clipboard and confirms with a check mark. */
export function CopyButton({ value, label }: CopyButtonProps) {
  return (
    <Clipboard.Root value={value}>
      <Clipboard.Trigger asChild>
        <IconButton variant="surface" size="xs" aria-label={label}>
          <Clipboard.Indicator />
        </IconButton>
      </Clipboard.Trigger>
    </Clipboard.Root>
  );
}
