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
// Twinlo: name a task model's catch-all price tier.
import type { ParsedTaskTier } from './billing-expr'
import { taskEnumLabel } from './task-price-display'
import type { BillingUsageSchema } from '../types'

// Names the catch-all tier from the values no other tier claims, such as
// "480p / 720p · No reference video". Empty when they cannot be named.
export function fallbackTierLabel(
  tiers: ParsedTaskTier[],
  schema: BillingUsageSchema | null | undefined,
  language: string
): string {
  if (!schema) return ''
  const used = new Map<string, Set<string>>()
  for (const tier of tiers) {
    for (const condition of tier.conditions) {
      if (!used.has(condition.field)) used.set(condition.field, new Set())
      used.get(condition.field)?.add(condition.value)
    }
  }
  const parts: string[] = []
  for (const [field, values] of used) {
    const definition = schema[field]
    const remaining = (definition?.enum ?? []).filter(
      (value) => !values.has(String(value))
    )
    if (remaining.length === 0) continue
    parts.push(
      remaining
        .map((value) => taskEnumLabel(definition, String(value), language))
        .join(' / ')
    )
  }
  return parts.join(' · ')
}

// Short column names for prices per second of video: a card has no room
// for the schema's full descriptions.
const SECOND_COLUMNS: Record<string, { zh: string; en: string }> = {
  input_seconds: { zh: '参考视频', en: 'Reference video' },
  output_seconds: { zh: '生成视频', en: 'Generated video' },
  seconds: { zh: '每秒', en: 'Per second' },
}

export function twinloPriceColumnLabel(field: string, language: string): string {
  const names = SECOND_COLUMNS[field]
  if (!names) return field
  return language.toLowerCase().startsWith('zh') ? names.zh : names.en
}
