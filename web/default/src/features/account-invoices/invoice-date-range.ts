export function invoiceDateRange(from: string, through: string) {
  const range: { start_time?: number; end_time?: number } = {}
  if (from) {
    range.start_time = new Date(`${from}T00:00:00`).getTime() / 1000
  }
  if (through) {
    const nextDay = new Date(`${through}T00:00:00`)
    nextDay.setDate(nextDay.getDate() + 1)
    range.end_time = nextDay.getTime() / 1000
  }
  return range
}
