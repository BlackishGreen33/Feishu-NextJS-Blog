import {
  BsLaptop,
  BsPhone,
  BsSmartwatch,
  BsSpeaker,
  BsTablet,
  BsTv,
} from 'react-icons/bs';

import { DeviceInfoProps } from '../types/spotify';

const iconSize = 24;
const iconClassName = 'w-auto text-neutral-700 dark:text-neutral-300';

export const PAIR_DEVICES: Record<string, DeviceInfoProps> = {
  Computer: {
    icon: <BsLaptop className={iconClassName} size={iconSize} />,
  },
  Smartphone: {
    icon: <BsPhone className={iconClassName} size={iconSize} />,
  },
  Tablet: {
    icon: <BsTablet className={iconClassName} size={iconSize} />,
  },
  Smartwatch: {
    icon: <BsSmartwatch className={iconClassName} size={iconSize} />,
  },
  Speaker: {
    icon: <BsSpeaker className={iconClassName} size={iconSize} />,
  },
  TV: {
    icon: <BsTv className={iconClassName} size={iconSize} />,
  },
};
