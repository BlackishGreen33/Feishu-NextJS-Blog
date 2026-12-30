import { z } from 'zod';

export const guestbookStatusSchema = z.enum(['deleted', 'hidden', 'published']);
export const guestbookMessageSchema = z.looseObject({
  createdAt: z.number(),
  id: z.string(),
  uid: z.string().optional(),
  name: z.string(),
  email: z.string(),
  image: z.string().optional(),
  message: z.string(),
  status: guestbookStatusSchema,
  updatedAt: z.number(),
  created_at: z.string(),
  updated_at: z.string(),
  deletedAt: z.number().nullable(),
  deleted_at: z.string().nullable(),
  is_show: z.boolean().optional(),
});
export const guestbookRecordSchema = guestbookMessageSchema.required({
  uid: true,
  image: true,
  is_show: true,
});
export const guestbookViewerSchema = z.looseObject({
  canModerate: z.boolean(),
  isAuthenticated: z.boolean(),
  uid: z.string().nullable(),
});
export const guestbookPageSchema = z.looseObject({
  configured: z.boolean(),
  hasMore: z.boolean(),
  messages: z.array(guestbookMessageSchema),
  nextCursor: z.string().nullable(),
  viewer: guestbookViewerSchema,
});
export const guestbookMutationSchema = z.looseObject({
  message: guestbookMessageSchema.nullable(),
  viewer: guestbookViewerSchema,
});

export type GuestbookMessageStatus = z.infer<typeof guestbookStatusSchema>;
export type GuestbookModerationStatus = GuestbookMessageStatus;
export type MessageProps = z.infer<typeof guestbookMessageSchema>;
export type GuestbookViewer = z.infer<typeof guestbookViewerSchema>;
export type GuestbookMessagesPage = z.infer<typeof guestbookPageSchema>;
export type GuestbookMessageMutationResponse = z.infer<
  typeof guestbookMutationSchema
>;
export type GuestbookMessageRecord = z.infer<typeof guestbookRecordSchema>;
