import { z } from 'zod';

export const guestbookMessageSchema = z.object({
  id: z.string(),
  name: z.string(),
  image: z.string(),
  message: z.string(),
  created_at: z.string(),
  isSiteOwner: z.boolean(),
  isOwnMessage: z.boolean(),
  canDelete: z.boolean(),
});
export const guestbookViewerSchema = z.object({
  canModerate: z.boolean(),
  isAuthenticated: z.boolean(),
});
export const guestbookPageSchema = z.object({
  configured: z.boolean(),
  hasMore: z.boolean(),
  messages: z.array(guestbookMessageSchema),
  nextCursor: z.string().nullable(),
  viewer: guestbookViewerSchema,
});
export const guestbookMutationSchema = z.object({
  message: guestbookMessageSchema.nullable(),
  viewer: guestbookViewerSchema,
});

export type GuestbookModerationStatus = 'published' | 'hidden' | 'deleted';
export type MessageProps = z.infer<typeof guestbookMessageSchema>;
export type GuestbookViewer = z.infer<typeof guestbookViewerSchema>;
export type GuestbookMessagesPage = z.infer<typeof guestbookPageSchema>;
export type GuestbookMessageMutationResponse = z.infer<
  typeof guestbookMutationSchema
>;
