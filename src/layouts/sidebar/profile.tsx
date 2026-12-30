import { useEffect, useState } from 'react';
import clsx from 'clsx';
import { AnimatePresence } from 'framer-motion';

import LanguageSwitcher from '@/common/components/language-switcher';
import ThemeSwitcher from '@/common/components/theme-switcher';
import useIsMobile from '@/common/hooks/use-is-mobile';
import { SearchBox } from '@/features/command-palette';

import { MenuContext } from './menu-context';
import MobileMenu from './mobile-menu';
import MobileMenuButton from './mobile-menu-button';
import ProfileHeader from './profile-header';

interface ProfileProps {
  isScrolled?: boolean;
}

const Profile = ({ isScrolled = false }: ProfileProps) => {
  const isMobile = useIsMobile();

  const getImageSize = () => {
    let size = isMobile ? 40 : 80;
    if (!isMobile && isScrolled) {
      size = 0;
    }
    return size;
  };

  const [expandMenu, setExpandMenu] = useState<boolean>(false);

  const hideNavbar = () => {
    setExpandMenu(false);
  };

  useEffect(() => {
    if (expandMenu) {
      document.body.style.overflow = 'hidden';
    } else {
      document.body.style.overflow = 'auto';
    }

    return () => {
      document.body.style.overflow = 'auto';
    };
  }, [expandMenu]);

  return (
    <MenuContext.Provider value={{ hideNavbar }}>
      <div
        className={clsx(
          'bg-light dark:bg-dark fixed z-20 w-full p-5 shadow-sm sm:shadow-none lg:relative lg:border-none lg:!bg-transparent lg:p-0 dark:border-b dark:border-neutral-800',
          expandMenu && 'pb-0',
        )}
      >
        <div className='flex items-start justify-between lg:flex-col lg:space-y-4'>
          <ProfileHeader expandMenu={expandMenu} imageSize={getImageSize()} />
          {/* <ProfileHeader expandMenu={expandMenu} imageSize={55} /> */}

          {isMobile && (
            <div
              className={clsx(
                'mt-2 flex items-center gap-3 lg:hidden',
                expandMenu &&
                  'h-[120px] flex-col-reverse !items-end justify-between pb-1',
              )}
            >
              <LanguageSwitcher compact />
              <ThemeSwitcher compact />
              <MobileMenuButton
                expandMenu={expandMenu}
                setExpandMenu={setExpandMenu}
              />
            </div>
          )}
        </div>

        {isMobile && (
          <AnimatePresence>
            {expandMenu && (
              <div className='space-y-5 pt-6'>
                <SearchBox />
                <MobileMenu />
              </div>
            )}
          </AnimatePresence>
        )}
      </div>
    </MenuContext.Provider>
  );
};

export default Profile;
