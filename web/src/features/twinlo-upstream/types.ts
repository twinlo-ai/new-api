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
// Twinlo: what the upstream sync API returns.
import type { PeakHours, PriceLine } from './price-table'

export interface UpstreamModel {
  name: string
  kind: string
  status: string
  available: boolean
  supported: boolean
  upstream_price: string
  our_price: string
  problem?: string
  changed?: boolean
  in_channel: boolean
  multiplier?: number
  own_multiplier?: boolean
  prices?: PriceLine[]
  peak_hours?: PeakHours[]
  upstream_group?: string
  upstream_discount?: number
}

export interface UpstreamRun {
  time: number
  trigger: string
  ok: boolean
  error?: string
  changes: string[]
  models?: UpstreamModel[]
  upstream_currency?: string
  discounts_read?: boolean
  discount_error?: string
  upstream_balance?: number
  upstream_used?: number
}

export interface UpstreamState {
  enabled: boolean
  chat_channel_id: number
  video_channel_id: number
  more_video_channel_ids?: string
  usd_rate: number
  price_multiplier: number
  interval_minutes: number
  upstream_user_id: number
  access_token_set: boolean
  balance_alert: number
  runs: UpstreamRun[]
}

/** The newest successful run: a failed sync keeps the last good model table and balance on the page. */
export function lastGoodRun(runs: UpstreamRun[]): UpstreamRun | undefined {
  return runs.find((run) => run.ok)
}

export type StatusFilter = 'all' | 'listed' | 'pending' | 'hidden' | 'gone'

export const STATUS_FILTERS: StatusFilter[] = ['all', 'listed', 'pending', 'hidden', 'gone']

export function statusOf(model: UpstreamModel): StatusFilter {
  return model.available ? (model.status as StatusFilter) : 'gone'
}

/** Our margin before customer discounts: we sell at list x multiplier and pay list x discount. */
export function marginOf(model: UpstreamModel): number | undefined {
  if (!model.multiplier || !model.upstream_discount) return undefined
  return 1 - model.upstream_discount / model.multiplier
}
