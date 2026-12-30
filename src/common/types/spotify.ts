import { ReactNode } from 'react';
import type { z } from 'zod';

import type { deviceSchema, nowPlayingSchema } from '@/common/schemas/spotify';

export type DeviceProps = z.infer<typeof deviceSchema> & { icon?: ReactNode };
export type DeviceInfoProps = Pick<DeviceProps, 'icon' | 'model' | 'id'>;
export type NowPlayingProps = z.infer<typeof nowPlayingSchema>;
