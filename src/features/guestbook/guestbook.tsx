'use client';

import { useCallback, useEffect, useMemo, useState } from 'react';
import type { User } from 'firebase/auth';

import EmptyState from '@/common/components/empty-state';
import { useI18n } from '@/i18n';

import {
  createGuestbookMessage,
  deleteGuestbookMessage,
  fetchGuestbookMessages,
  moderateGuestbookMessage,
} from './guestbook-api';
import GuestbookAuth from './guestbook-auth';
import {
  GuestbookModerationStatus,
  GuestbookViewer,
  MessageProps,
} from './guestbook-schema';
import MessageInput from './message-input';
import MessageList from './message-list';
import { useFirebaseGuestbookAuth } from './use-firebase-guestbook-auth';

const PAGE_SIZE = 20;
const WIDGET_PAGE_SIZE = 10;

const sortMessages = (left: MessageProps, right: MessageProps) => {
  if (left.created_at === right.created_at) {
    return left.id.localeCompare(right.id);
  }

  return left.created_at.localeCompare(right.created_at);
};

const mergeMessages = (messages: MessageProps[]) => {
  const merged = new Map<string, MessageProps>();

  messages.forEach((message) => {
    merged.set(message.id, message);
  });

  return [...merged.values()].sort(sortMessages);
};

const GuestbookContent = ({
  isWidget,
  user,
}: {
  isWidget: boolean;
  user: User | null;
}) => {
  const { messages } = useI18n();
  const [chatMessages, setChatMessages] = useState<MessageProps[]>([]);
  const [isChatConfigured, setChatConfigured] = useState(true);
  const [isLoadingMessages, setLoadingMessages] = useState(true);
  const [isLoadingMore, setLoadingMore] = useState(false);
  const [nextCursor, setNextCursor] = useState<string | null>(null);
  const [hasMore, setHasMore] = useState(false);
  const [viewer, setViewer] = useState<GuestbookViewer>({
    canModerate: false,
    isAuthenticated: false,
  });
  const [errorMessage, setErrorMessage] = useState<string | null>(null);
  const pageSize = useMemo(
    () => (isWidget ? WIDGET_PAGE_SIZE : PAGE_SIZE),
    [isWidget],
  );

  const loadMessages = useCallback(
    async (cursor?: string | null) => {
      const isLoadMore = Boolean(cursor);

      if (isLoadMore) {
        setLoadingMore(true);
      } else {
        setLoadingMessages(true);
      }

      try {
        const response = await fetchGuestbookMessages({
          cursor: cursor ?? null,
          limit: pageSize,
          user,
        });

        setChatConfigured(response.configured);
        setHasMore(response.hasMore);
        setNextCursor(response.nextCursor);
        setViewer(response.viewer);
        setErrorMessage(null);

        if (response.configured) {
          setChatMessages((currentMessages) =>
            cursor
              ? mergeMessages([...response.messages, ...currentMessages])
              : response.messages,
          );
        } else {
          setChatMessages([]);
        }
      } catch {
        setErrorMessage(messages.guestbook.sendFailed);
      } finally {
        setLoadingMessages(false);
        setLoadingMore(false);
      }
    },
    [messages.guestbook.sendFailed, pageSize, user],
  );

  useEffect(() => {
    // oxlint-disable-next-line react/set-state-in-effect -- Auth-dependent server read initializes loading; retain the existing subscription/reload timing.
    void loadMessages();
  }, [loadMessages]);

  const handleSendMessage = async (message: string) => {
    try {
      const response = await createGuestbookMessage({ message, user });

      const createdMessage = response.message;
      if (!createdMessage) {
        throw new Error('Missing guestbook message payload.');
      }

      setViewer(response.viewer);
      setChatMessages((currentMessages) =>
        mergeMessages([...currentMessages, createdMessage]),
      );
      setErrorMessage(null);
    } catch (error) {
      setErrorMessage(
        error instanceof Error && error.message
          ? error.message
          : messages.guestbook.sendFailed,
      );
      throw error;
    }
  };

  const handleDeleteMessage = async (id: string) => {
    try {
      const response = await deleteGuestbookMessage({ id, user });

      setViewer(response.viewer);
      setChatMessages((currentMessages) =>
        currentMessages.filter((message) => message.id !== id),
      );
      setErrorMessage(null);
    } catch (error) {
      setErrorMessage(
        error instanceof Error && error.message
          ? error.message
          : messages.guestbook.deleteFailed,
      );
    }
  };

  const handleModerateMessage = async (
    id: string,
    status: GuestbookModerationStatus,
  ) => {
    try {
      const response = await moderateGuestbookMessage({ id, status, user });

      setViewer(response.viewer);
      const updatedMessage = response.message;
      setChatMessages((currentMessages) =>
        updatedMessage
          ? currentMessages.map((message) =>
              message.id === id ? updatedMessage : message,
            )
          : currentMessages.filter((message) => message.id !== id),
      );
      setErrorMessage(null);
    } catch (error) {
      setErrorMessage(
        error instanceof Error && error.message
          ? error.message
          : messages.guestbook.moderationFailed,
      );
    }
  };

  if (!isChatConfigured) {
    return (
      <EmptyState
        message={
          isWidget
            ? messages.guestbook.widgetUnavailable
            : messages.guestbook.pageUnavailable
        }
      />
    );
  }

  if (isLoadingMessages) {
    return <EmptyState message={messages.guestbook.loadingMore} />;
  }

  return (
    <>
      <MessageList
        isWidget={isWidget}
        canModerate={!isWidget && viewer.canModerate}
        emptyMessage={messages.guestbook.empty}
        hasMore={hasMore}
        isLoadingMore={isLoadingMore}
        loadMoreLabel={messages.guestbook.loadMore}
        loadingMoreLabel={messages.guestbook.loadingMore}
        messages={chatMessages}
        onHideMessage={(id, status) => {
          void handleModerateMessage(id, status);
        }}
        onLoadMore={() => {
          void loadMessages(nextCursor);
        }}
        onDeleteMessage={(id) => {
          void handleDeleteMessage(id);
        }}
      />
      {errorMessage ? (
        <p className='px-4 pb-3 text-sm text-red-500'>{errorMessage}</p>
      ) : null}
      {user ? (
        <MessageInput onSendMessage={handleSendMessage} isWidget={isWidget} />
      ) : (
        <GuestbookAuth isWidget={isWidget} />
      )}
    </>
  );
};

const Guestbook = ({ isWidget = false }: { isWidget?: boolean }) => {
  const { user } = useFirebaseGuestbookAuth();

  // Per-message controls belong to the viewer that loaded the list.
  return <GuestbookContent key={user?.uid} isWidget={isWidget} user={user} />;
};

export default Guestbook;
