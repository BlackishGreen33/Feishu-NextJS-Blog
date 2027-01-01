import clsx from 'clsx';
import { FiEyeOff as HideIcon, FiTrash2 as DeleteIcon } from 'react-icons/fi';
import { MdAdminPanelSettings as AdminIcon } from 'react-icons/md';

import Image from '@/common/components/image';
import { SITE_PROFILE_IMAGE } from '@/common/config/site';
import { useI18n } from '@/i18n';

import { GuestbookModerationStatus, MessageProps } from './guestbook-schema';
import MessageTime from './message-time';

interface MessageItemProps extends MessageProps {
  canModerate?: boolean;
  onDelete: (id: string) => void;
  onModerate: (id: string, status: GuestbookModerationStatus) => void;
}

const MessageItem = ({
  canModerate = false,
  canDelete,
  id,
  image,
  name,
  message,
  created_at,
  isSiteOwner,
  onDelete,
  onModerate,
}: MessageItemProps) => {
  const { messages } = useI18n();
  const avatarSrc = image || SITE_PROFILE_IMAGE;

  const pattern = /@([^:]+):/g;
  const modifiedMessage = message?.split(pattern).map((part, index) => {
    if (index % 2 === 1) {
      return (
        <span key={index} className='text-yellow-600 dark:text-yellow-400'>
          @{part}
        </span>
      );
    }
    return part;
  });

  const handleDeleteMessage = () => {
    onDelete(id);
  };

  const handleHideMessage = () => {
    onModerate(id, 'hidden');
  };

  return (
    <div className='flex items-start gap-3 px-3'>
      {avatarSrc && (
        <Image
          src={avatarSrc}
          fallbackSrc={SITE_PROFILE_IMAGE}
          width={40}
          height={40}
          alt={name}
          unoptimized
          rounded='rounded-full'
          className='mt-1 rounded-full border dark:border-neutral-800'
        />
      )}
      <div className='space-y-1'>
        <div className='flex flex-col items-start gap-3 md:flex-row md:items-center'>
          <div className='flex items-center gap-2'>
            <div className='text-sm font-medium text-neutral-700 dark:text-neutral-300'>
              {name}
            </div>
            {isSiteOwner && (
              <div className='text-medium flex items-center gap-0.5 rounded-full bg-gradient-to-bl from-purple-800 via-violet-900 to-purple-800 px-1.5 py-0.5 text-violet-50'>
                <AdminIcon size={13} />
                <span className='text-[10px]'>
                  {messages.guestbook.authorBadge}
                </span>
              </div>
            )}
            <div className='hidden md:flex'>
              <MessageTime datetime={created_at} />
            </div>
          </div>
        </div>
        <div className='group flex items-center gap-3'>
          <p
            className={clsx(
              'w-fit rounded-xl rounded-tl-none bg-neutral-200 px-3 py-2 text-neutral-800 dark:bg-neutral-800 dark:text-neutral-200',
              'group-hover:dark:bg-neutral-700',
            )}
          >
            {modifiedMessage}
          </p>
          <div className='flex items-center gap-3 pointer-fine:opacity-0 pointer-fine:group-focus-within:opacity-100 pointer-fine:group-hover:opacity-100'>
            {canModerate && (
              <button
                type='button'
                title={messages.guestbook.hideAction}
                aria-label={messages.guestbook.hideAction}
                className='cursor-pointer text-amber-500'
                onClick={handleHideMessage}
              >
                <HideIcon size={17} />
              </button>
            )}
            {canDelete && (
              <button
                type='button'
                title={messages.guestbook.deleteAction}
                aria-label={messages.guestbook.deleteAction}
                className='cursor-pointer text-red-500'
                onClick={handleDeleteMessage}
              >
                <DeleteIcon size={17} />
              </button>
            )}
          </div>
        </div>
        <div className='flex md:hidden'>
          <MessageTime datetime={created_at} />
        </div>
      </div>
    </div>
  );
};

export default MessageItem;
