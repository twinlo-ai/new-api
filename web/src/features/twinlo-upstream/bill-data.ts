/*
Copyright (C) 2026 Twinlo

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as
published by the Free Software Foundation, either version 3 of the
License, or (at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
GNU Affero General Public License for more details.

You should have received a copy of the GNU Affero General Public License
along with this program. If not, see <https://www.gnu.org/licenses/>.
*/
// Twinlo: the upstream bill, summed for the page. Spend = charges (type 2)
// minus refunds (type 6): upstream holds a video's estimate and refunds the
// difference when it finishes. Top-ups (type 1) are counted apart.

export interface BillRow {
  day: string
  model: string
  token: string
  type: number
  count: number
  quota: number
  amount: number
}

export interface BillData {
  start_day: string
  end_day: string
  currency: string
  synced_at: number
  error: string
  rows: BillRow[]
}

export interface BillLog {
  id: number
  created_at: number
  type: number
  model_name: string
  token_name: string
  group: string
  amount: number
  prompt_tokens: number
  completion_tokens: number
  request_id: string
  task_id: string
  content: string
}

export const LOG_TYPE = { topup: 1, charge: 2, refund: 6 } as const

export interface BillGroup {
  name: string
  calls: number
  charged: number
  refunded: number
  net: number
}

export interface BillSummary {
  net: number
  topup: number
  days: string[]
  // The models drawn in the chart, largest first; the rest go into "other".
  series: string[]
  chart: Array<Record<string, number | string>>
  byModel: BillGroup[]
  byToken: BillGroup[]
}

export const OTHER_SERIES = '__other__'
// One colour each for the largest five; the rest share a grey "other".
const TOP_SERIES = 5

// Every day from `from` to `to`, inclusive (YYYY-MM-DD).
export function daysBetween(from: string, to: string): string[] {
  const days: string[] = []
  const end = Date.parse(`${to}T00:00:00Z`)
  for (let t = Date.parse(`${from}T00:00:00Z`); t <= end && days.length < 400; t += 86400000) {
    days.push(new Date(t).toISOString().slice(0, 10))
  }
  return days
}

function signed(row: BillRow): number {
  if (row.type === LOG_TYPE.charge) return row.amount
  if (row.type === LOG_TYPE.refund) return -row.amount
  return 0
}

function group(rows: BillRow[], key: (row: BillRow) => string): BillGroup[] {
  const groups = new Map<string, BillGroup>()
  for (const row of rows) {
    if (row.type !== LOG_TYPE.charge && row.type !== LOG_TYPE.refund) continue
    const name = key(row)
    const entry = groups.get(name) ?? { name, calls: 0, charged: 0, refunded: 0, net: 0 }
    if (row.type === LOG_TYPE.charge) {
      entry.calls += row.count
      entry.charged += row.amount
    } else {
      entry.refunded += row.amount
    }
    entry.net += signed(row)
    groups.set(name, entry)
  }
  return [...groups.values()].sort((a, b) => b.net - a.net)
}

export function summarize(data: BillData, token: string): BillSummary {
  const rows = data.rows.filter((row) => !token || row.token === token)
  const byModel = group(rows, (row) => row.model)
  const byToken = group(data.rows, (row) => row.token)
  const series = byModel.slice(0, TOP_SERIES).map((g) => g.name)
  const days = daysBetween(data.start_day, data.end_day)
  const chart = days.map((day) => {
    const point: Record<string, number | string> = { day }
    for (const name of series) point[name] = 0
    if (byModel.length > TOP_SERIES) point[OTHER_SERIES] = 0
    return point
  })
  const index = new Map(days.map((day, i) => [day, i]))
  for (const row of rows) {
    const at = index.get(row.day)
    const value = signed(row)
    if (at === undefined || value === 0) continue
    const key = series.includes(row.model) ? row.model : OTHER_SERIES
    const point = chart.at(at)
    if (point) point[key] = Number(point[key] ?? 0) + value
  }
  return {
    net: byModel.reduce((sum, g) => sum + g.net, 0),
    topup: rows.filter((row) => row.type === LOG_TYPE.topup).reduce((sum, row) => sum + row.amount, 0),
    days,
    series: byModel.length > TOP_SERIES ? [...series, OTHER_SERIES] : series,
    chart,
    byModel,
    byToken,
  }
}

export function money(value: number, symbol: string, digits = 2): string {
  const sign = value < 0 ? '-' : ''
  return `${sign}${symbol}${Math.abs(value).toFixed(digits)}`
}
