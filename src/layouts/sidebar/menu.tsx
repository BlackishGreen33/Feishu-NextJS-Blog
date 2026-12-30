import { MenuItemProps } from '@/common/hooks/use-menu-data';

import MenuItem from './menu-item';

type MenuProps = {
  title?: string;
  list: MenuItemProps[];
};

const Menu = ({ title, list }: MenuProps) => {
  return (
    <div className='flex flex-col space-y-1'>
      {title && (
        <div className='mt-1 mb-2 ml-2 hidden text-sm text-neutral-600 lg:block dark:text-neutral-500'>
          {title}
        </div>
      )}
      {list?.map((item: MenuItemProps, index: number) => (
        <MenuItem key={index} {...item} />
      ))}
    </div>
  );
};

export default Menu;
