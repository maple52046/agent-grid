import { createToaster } from '@chakra-ui/react';

/**
 * The dashboard's single toast queue, rendered by `Toaster`. Event handlers
 * call `toaster.create` to confirm an action or report its failure.
 */
export const toaster = createToaster({
  placement: 'bottom-end',
  pauseOnPageIdle: true,
});
