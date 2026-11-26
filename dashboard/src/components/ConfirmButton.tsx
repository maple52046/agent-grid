import {
  Button,
  type ButtonProps,
  CloseButton,
  Dialog,
  Portal,
  Stack,
  Text,
} from '@chakra-ui/react';
import { type ReactNode, useState } from 'react';
import { ErrorAlert } from './ErrorAlert';

interface ConfirmButtonProps {
  /** The trigger's content. */
  children: ReactNode;
  title: string;
  description: ReactNode;
  confirmLabel: string;
  /**
   * Performs the action. The dialog closes when it resolves and shows the
   * error when it rejects.
   */
  onConfirm: () => Promise<unknown>;
  /** Styles the trigger button. */
  buttonProps?: ButtonProps;
}

/** A button that asks for confirmation before a destructive action. */
export function ConfirmButton({
  children,
  title,
  description,
  confirmLabel,
  onConfirm,
  buttonProps,
}: ConfirmButtonProps) {
  const [open, setOpen] = useState(false);
  const [pending, setPending] = useState(false);
  const [error, setError] = useState<unknown>(undefined);

  async function confirm() {
    setPending(true);
    setError(undefined);
    try {
      await onConfirm();
      setOpen(false);
    } catch (e) {
      setError(e);
    } finally {
      setPending(false);
    }
  }

  return (
    <Dialog.Root
      role="alertdialog"
      open={open}
      onOpenChange={(details) => {
        setOpen(details.open);
        if (!details.open) setError(undefined);
      }}
    >
      <Dialog.Trigger asChild>
        <Button size="sm" variant="outline" colorPalette="red" {...buttonProps}>
          {children}
        </Button>
      </Dialog.Trigger>
      <Portal>
        <Dialog.Backdrop />
        <Dialog.Positioner>
          <Dialog.Content mx="4">
            <Dialog.Header>
              <Dialog.Title>{title}</Dialog.Title>
            </Dialog.Header>
            <Dialog.Body>
              <Stack gap="4">
                <Text>{description}</Text>
                {error !== undefined && <ErrorAlert error={error} />}
              </Stack>
            </Dialog.Body>
            <Dialog.Footer>
              <Dialog.ActionTrigger asChild>
                <Button variant="outline">Cancel</Button>
              </Dialog.ActionTrigger>
              <Button
                colorPalette="red"
                loading={pending}
                onClick={() => {
                  void confirm();
                }}
              >
                {confirmLabel}
              </Button>
            </Dialog.Footer>
            <Dialog.CloseTrigger asChild>
              <CloseButton size="sm" />
            </Dialog.CloseTrigger>
          </Dialog.Content>
        </Dialog.Positioner>
      </Portal>
    </Dialog.Root>
  );
}
