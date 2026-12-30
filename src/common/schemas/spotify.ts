import { z } from 'zod';

export const deviceSchema = z.looseObject({
  is_active: z.boolean(),
  name: z.string(),
  type: z.string(),
  id: z.string().optional(),
  model: z.string().optional(),
});
export const nowPlayingSchema = z.object({
  songUrl: z.string(),
  albumImageUrl: z.string().optional(),
  album: z.string(),
  title: z.string(),
  artist: z.string(),
});
