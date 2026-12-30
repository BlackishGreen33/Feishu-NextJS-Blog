import { z } from 'zod';

export const contributionCalendarSchema = z.looseObject({
  colors: z.array(z.string()),
  totalContributions: z.number(),
  months: z.array(
    z.looseObject({
      firstDay: z.string(),
      name: z.string(),
      totalWeeks: z.number(),
    }),
  ),
  weeks: z.array(
    z.looseObject({
      firstDay: z.string(),
      contributionDays: z.array(
        z.looseObject({
          color: z.string(),
          contributionCount: z.number(),
          date: z.string(),
        }),
      ),
    }),
  ),
});
const githubUserSchema = z.looseObject({
  contributionsCollection: z
    .looseObject({ contributionCalendar: contributionCalendarSchema })
    .nullish(),
});
export const githubGraphqlSchema = z.looseObject({
  data: z.looseObject({ user: githubUserSchema.nullish() }).nullish(),
});
export const githubDataSchema = githubUserSchema.extend({
  configured: z.boolean(),
});
export type ContributionCalendar = z.infer<typeof contributionCalendarSchema>;

export { default as GITHUB_ACCOUNTS } from '../../../internal/services/github.json';
