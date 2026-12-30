import { z } from 'zod';

export const aiBrowserEventSchema = z.union([
  z.looseObject({ type: z.literal('chunk'), value: z.string() }),
  z.looseObject({ type: z.literal('done') }),
  z.looseObject({ type: z.literal('error'), message: z.string() }),
]);
export const aiHttpResponseSchema = z.looseObject({
  reply: z.string().optional(),
  error: z.string().optional(),
  message: z.string().optional(),
});

export const parseAiJson = (value: string): unknown => {
  try {
    return JSON.parse(value) as unknown;
  } catch {
    return null;
  }
};

export const getAiErrorMessage = (data: unknown, fallback: string) => {
  if (
    data &&
    typeof data === 'object' &&
    'error' in data &&
    data.error &&
    typeof data.error === 'object' &&
    'message' in data.error &&
    typeof data.error.message === 'string'
  ) {
    return data.error.message;
  }

  if (
    data &&
    typeof data === 'object' &&
    'message' in data &&
    typeof data.message === 'string'
  ) {
    return data.message;
  }

  return fallback;
};

export const getAiResponseErrorMessage = async (
  response: Response,
  fallback: string,
) => {
  const text = await response.text();
  const parsedText = text.trim();

  if (!parsedText) {
    return fallback;
  }

  const parsedJson = parseAiJson(parsedText);
  return getAiErrorMessage(parsedJson || parsedText, fallback);
};
