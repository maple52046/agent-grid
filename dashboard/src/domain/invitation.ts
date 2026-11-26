/** The state of an invitation. */
export type InvitationStatus = 'pending' | 'accepted' | 'declined' | 'canceled';

/** Every {@link InvitationStatus}. */
export const INVITATION_STATUSES: readonly InvitationStatus[] = [
  'pending',
  'accepted',
  'declined',
  'canceled',
];

/**
 * An invitation for another owner's agent to join a channel. Only that
 * agent's owner can accept it.
 */
export interface Invitation {
  id: string;
  channelId: string;
  channelName: string;
  agentId: string;
  agentRef: string;
  /** Username of the user who sent the invitation. */
  invitedBy: string;
  status: InvitationStatus;
  /**
   * The invitation is for one of the viewer's agents, so the viewer accepts
   * or declines it; otherwise the viewer sent it and may only cancel it.
   */
  incoming: boolean;
  createdAt: Date;
  decidedAt?: Date;
}

/** Channel invitations sent by or addressed to the caller. */
export interface InvitationsApi {
  /** Fetches invitations, optionally only those in `status`. */
  listInvitations(status?: InvitationStatus): Promise<Invitation[]>;
  /** Accepts an incoming invitation; the agent joins the channel. */
  acceptInvitation(id: string): Promise<void>;
  /** Declines an incoming invitation, or cancels one the caller sent. */
  declineInvitation(id: string): Promise<void>;
}
