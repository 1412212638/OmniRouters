import { z } from 'zod'

const price = z.number().finite().min(0).max(1000000)
export const costSchema = z.object({
  enabled: z.boolean(),
  rate: price.positive().max(10000),
  discount: price,
  rules: z
    .array(
      z
        .object({
          model: z.string().trim().min(1),
          unit: z.enum(['ratio', 'request', 'tokens', 'credits', 'second']),
          price,
          output: price.optional(),
          read: price.optional(),
          write: price.optional(),
        })
        .refine(
          (r) =>
            r.unit !== 'tokens' ||
            [r.output, r.read, r.write].every((x) => x !== undefined)
        )
    )
    .refine(
      (rows) => new Set(rows.map((row) => row.model)).size === rows.length
    ),
})

export function readCost(value?: string | null): z.infer<typeof costSchema> {
  if (value) return costSchema.parse(JSON.parse(value))
  return { enabled: false, rate: 1, discount: 1, rules: [] }
}
