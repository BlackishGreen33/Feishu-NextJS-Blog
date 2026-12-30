import { z } from 'zod';

const activitySchema = z.looseObject({
  name: z.string(),
  hours: z.number(),
  minutes: z.number(),
  percent: z.number().optional(),
});
export type WakaActivity = z.infer<typeof activitySchema>;
const bestDaySchema = z.looseObject({
  date: z.string().nullish(),
  text: z.string().nullish(),
});
const text = z.string().nullish();
const activities = z.array(activitySchema).nullish();
export const wakaAllTimeSchema = z.looseObject({
  configured: z.boolean(),
  text,
  total_seconds: z.number().nullish(),
});
export const readStatsSchema = z.looseObject({
  configured: z.boolean(),
  last_update: text,
  start_date: text,
  end_date: text,
  categories: activities,
  best_day: bestDaySchema.nullish(),
  human_readable_daily_average: text,
  human_readable_total: text,
  languages: activities,
  editors: activities,
  all_time_since_today: wakaAllTimeSchema.optional(),
});
export type ReadStats = z.infer<typeof readStatsSchema>;
