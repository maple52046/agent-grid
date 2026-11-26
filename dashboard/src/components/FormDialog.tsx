import { Button, CloseButton, Dialog, Portal } from '@chakra-ui/react';
import type { ReactElement, ReactNode } from 'react';

interface FormDialogProps {
  /** The button that opens the dialog. */
  trigger: ReactElement;
  title: string;
  open: boolean;
  onOpenChange: (open: boolean) => void;
  /**
   * The form, laid out with `Dialog.Body` and {@link FormDialogFooter}. It
   * unmounts when the dialog closes, so its state starts fresh each time.
   */
  children: ReactNode;
}

/** A dialog that hosts a short form. */
export function FormDialog({
  trigger,
  title,
  open,
  onOpenChange,
  children,
}: FormDialogProps) {
  return (
    <Dialog.Root
      open={open}
      onOpenChange={(details) => {
        onOpenChange(details.open);
      }}
      lazyMount
      unmountOnExit
    >
      <Dialog.Trigger asChild>{trigger}</Dialog.Trigger>
      <Portal>
        <Dialog.Backdrop />
        <Dialog.Positioner>
          <Dialog.Content mx="4">
            <Dialog.Header>
              <Dialog.Title>{title}</Dialog.Title>
            </Dialog.Header>
            {children}
            <Dialog.CloseTrigger asChild>
              <CloseButton size="sm" />
            </Dialog.CloseTrigger>
          </Dialog.Content>
        </Dialog.Positioner>
      </Portal>
    </Dialog.Root>
  );
}

interface FormDialogFooterProps {
  submitLabel: string;
  pending: boolean;
  disabled?: boolean;
}

/** The Cancel and submit buttons at the bottom of a {@link FormDialog}. */
export function FormDialogFooter({
  submitLabel,
  pending,
  disabled = false,
}: FormDialogFooterProps) {
  return (
    <Dialog.Footer>
      <Dialog.ActionTrigger asChild>
        <Button variant="outline">Cancel</Button>
      </Dialog.ActionTrigger>
      <Button
        type="submit"
        colorPalette="teal"
        loading={pending}
        disabled={disabled}
      >
        {submitLabel}
      </Button>
    </Dialog.Footer>
  );
}
