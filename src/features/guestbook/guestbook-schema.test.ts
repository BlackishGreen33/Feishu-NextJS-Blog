import { expect, test } from '@rstest/core';

import {
  guestbookMutationSchema,
  guestbookPageSchema,
} from './guestbook-schema';

const message = {
  id: 'fixture-message',
  name: 'Guest',
  image: '/images/test-avatar.png',
  message: 'Fixture greeting',
  created_at: '2026-01-01T00:00:00.000Z',
  isSiteOwner: false,
  isOwnMessage: true,
  canDelete: true,
};
const viewer = { canModerate: false, isAuthenticated: true };

test('keeps only public fields in list and mutation responses', () => {
  const identity = { uid: 'fixture-uid', email: 'fixture@example.invalid' };
  const list = { configured: true, hasMore: false, nextCursor: null };
  const record = { ...message, ...identity, author: identity };
  const viewerWithIdentity = { ...viewer, ...identity, profile: identity };

  expect(
    guestbookPageSchema.parse({
      ...list,
      messages: [record],
      viewer: viewerWithIdentity,
      private: { author: identity },
    }),
  ).toEqual({ ...list, messages: [message], viewer });
  expect(
    guestbookMutationSchema.parse({
      message: record,
      viewer: viewerWithIdentity,
    }),
  ).toEqual({ message, viewer });
});

test('accepts a removal response and requires server-provided flags for messages', () => {
  expect(guestbookMutationSchema.parse({ message: null, viewer })).toEqual({
    message: null,
    viewer,
  });
  expect(
    guestbookMutationSchema.safeParse({
      message: { ...message, canDelete: undefined },
      viewer,
    }).success,
  ).toBe(false);
});
