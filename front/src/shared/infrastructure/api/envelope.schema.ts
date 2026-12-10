import { z } from 'zod';

/** Success envelope of core and of the BFF: `{status, message, data, timestamp}` (ADR 0013). */
export function envelopeSchema<T extends z.ZodType>(data: T) {
  return z.object({
    status: z.literal('success'),
    message: z.string(),
    data,
    timestamp: z.string(),
  });
}

/** Error envelope; `data.code` is the machine-readable code. */
export const errorEnvelopeSchema = z.object({
  status: z.literal('error'),
  message: z.string().optional(),
  data: z.object({ code: z.string().optional() }).optional(),
});
