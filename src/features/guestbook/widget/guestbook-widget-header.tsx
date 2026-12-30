import { useRouter } from 'next/navigation';
import { BiMinus as MinimizeIcon } from 'react-icons/bi';
import { HiOutlineLogout as SignOutIcon } from 'react-icons/hi';
import { LuMaximize2 as MaximizeIcon } from 'react-icons/lu';
import { MdClose as CloseIcon } from 'react-icons/md';

import { useI18n } from '@/i18n';
import { getLocalePath } from '@/i18n/locales';

import useGuestbookStore from './use-guestbook-store';
import { useFirebaseGuestbookAuth } from '../use-firebase-guestbook-auth';

const GuestbookWidgetHeader = () => {
  const router = useRouter();
  const { locale, messages } = useI18n();
  const { user, signOutUser } = useFirebaseGuestbookAuth();
  const { toggleWidget } = useGuestbookStore();

  const handleMaximize = () => {
    router.push(getLocalePath('/guestbook', locale));
  };

  return (
    <div className='flex items-center justify-between border-b border-neutral-300 p-4 text-lg font-medium text-neutral-700 dark:border-neutral-700 dark:text-neutral-300'>
      <div className='flex items-center gap-4'>
        <div className='flex gap-2'>
          <div
            onClick={toggleWidget}
            className='group flex h-3.5 w-3.5 cursor-pointer items-center justify-center rounded-full bg-red-500 text-black'
            data-umami-event='Chat Widget: Close'
          >
            <CloseIcon size={13} className='hidden group-hover:flex' />
          </div>
          <div
            onClick={toggleWidget}
            className='group flex h-3.5 w-3.5 cursor-pointer items-center justify-center rounded-full bg-yellow-500 text-black'
            data-umami-event='Chat Widget: Minimaze'
          >
            <MinimizeIcon size={13} className='hidden group-hover:flex' />
          </div>
          <div
            onClick={handleMaximize}
            className='group flex h-3.5 w-3.5 cursor-pointer items-center justify-center rounded-full bg-green-500 text-black'
            data-umami-event='Chat Widget: Maximaze'
          >
            <MaximizeIcon
              size={10}
              className='hidden rotate-90 group-hover:flex'
            />
          </div>
        </div>
        <h4 className='text-base'>{messages.guestbook.widgetTitle}</h4>
      </div>
      {user && (
        <SignOutIcon
          onClick={() => {
            void signOutUser();
          }}
          size={22}
          className='cursor-pointer text-red-400'
          data-umami-event='Sign Out from Chat Widget'
        />
      )}
    </div>
  );
};

export default GuestbookWidgetHeader;
