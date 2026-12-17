import { z } from 'zod'

const price = z.number().finite().min(0).max(1000000)
const terms = z.object({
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

const timestamp = z.number().int().min(946656000).lt(253402272000)
export const costSchema = terms.extend({
  revision: z.number().int().nonnegative().optional(),
  effective_at: timestamp.optional(),
})

const storedCost = terms.extend({
  revision: costSchema.shape.revision,
  history: z.array(terms.extend({ effective_at: timestamp })).optional(),
})

export function purchaseTimeline(value?: string | null) {
  if (!value) return []
  const { history, revision, ...baseline } = storedCost.parse(JSON.parse(value))
  const versions = [{ ...baseline, effective_at: 0 }, ...(history ?? [])]
  // An amendment at the same instant supersedes the previous price.
  const latest = new Map(versions.map((v) => [v.effective_at, v]))
  return Array.from(latest.values(), (v) => ({ ...v, revision })).sort(
    (a, b) => b.effective_at - a.effective_at
  )
}

export function readCost(
  value?: string | null,
  now = Date.now() / 1000
): z.infer<typeof costSchema> {
  const current = purchaseTimeline(value).find((v) => v.effective_at <= now)
  if (current) {
    const { effective_at: _, ...draft } = current
    return draft
  }
  return { enabled: false, rate: 1, discount: 1, rules: [] }
}

export function purchaseTime(at: number) {
  return new Date((at + 8 * 3600) * 1000).toISOString().slice(0, 19)
}

export function parsePurchaseTime(value: string) {
  return Date.parse(`${value}+08:00`) / 1000
}
