import { ChangeEvent, FormEvent, useRef, useState } from 'react';
import clsx from 'clsx';
import { FiSend as SendIcon } from 'react-icons/fi';

import { useI18n } from '@/i18n';

import GuestbookUserInfo from './guestbook-user-info';

interface MessageInputProps {
  onSendMessage: (message: string) => Promise<void>;
  isWidget?: boolean;
}

const MessageInput = ({
  onSendMessage,
  isWidget = false,
}: MessageInputProps) => {
  const { messages } = useI18n();
  const [message, setMessage] = useState('');
  const [isSending, setIsSending] = useState(false);

  const inputRef = useRef<HTMLInputElement | null>(null);

  const handleSendMessage = async (e: FormEvent) => {
    e.preventDefault();

    if (isSending) return;

    setIsSending(true);

    try {
      await onSendMessage(message);
      setMessage('');
    } catch {
      // Keep the failed text for retry; the parent displays the error.
    } finally {
      setIsSending(false);
      setTimeout(() => {
        inputRef.current?.focus();
      }, 0);
    }
  };

  const handleChange = (e: ChangeEvent<HTMLInputElement>) => {
    setMessage(e.target.value);
  };

  return (
    <>
      <form
        className='flex items-center gap-x-1 border-t border-neutral-300 p-4 pb-3 dark:border-neutral-800'
        onSubmit={(event) => {
          void handleSendMessage(event);
        }}
      >
        <input
          type='text'
          value={message}
          onChange={handleChange}
          placeholder={messages.guestbook.inputPlaceholder}
          className='flex-grow rounded-md border p-2 focus:outline-none dark:border-neutral-600'
          disabled={isSending}
          ref={inputRef}
          autoFocus
        />
        <button
          type='submit'
          className={clsx(
            'ml-2 rounded-md bg-sky-600 p-3 text-white',
            !message.trim() && 'cursor-not-allowed !bg-neutral-600',
          )}
          disabled={isSending || !message.trim()}
          data-umami-event='Chat Widget: Send Chat'
        >
          <SendIcon size={18} />
        </button>
      </form>
      <GuestbookUserInfo isWidget={isWidget} />
    </>
  );
};

export default MessageInput;
