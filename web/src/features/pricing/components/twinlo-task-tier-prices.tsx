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
// Twinlo: a task model's card lists its main price tiers instead of a
// min-max range, so a customer can tell which resolution costs what.
import { useTranslation } from 'react-i18next'

import { getDynamicPriceEntries } from '../lib/dynamic-price'
import { getTaskPricingDisplayTiers } from '../lib/task-matrix-display'
import { taskTierConditions } from '../lib/task-price-display'
import { fallbackTierLabel } from '../lib/twinlo-tier-label'
import type { PricingModel } from '../types'

type PriceOptions = Parameters<typeof getDynamicPriceEntries>[1]

const MAX_CARD_TIERS = 3

export function TwinloTaskTierPrices(props: {
  model: PricingModel
  options: Omit<PriceOptions, 'modelName' | 'usageSchema'>
}) {
  const { t, i18n } = useTranslation()
  const schema = props.model.billing_usage_schema
  const tiers = getTaskPricingDisplayTiers(props.model.billing_expr, schema)
  if (!schema || tiers.length < 2) return null
  const zh = i18n.language?.toLowerCase().startsWith('zh')
  // The catch-all tier is the standard price: list it first.
  const ordered = [...tiers].sort(
    (a, b) => a.conditions.length - b.conditions.length
  )
  const rows = ordered.slice(0, MAX_CARD_TIERS).map((tier) => {
    const entry = getDynamicPriceEntries(tier, {
      ...props.options,
      modelName: props.model.model_name,
      usageSchema: schema,
    })[0]
    const label =
      taskTierConditions(tier, schema, i18n.language, t) ||
      fallbackTierLabel(tiers, schema, i18n.language) ||
      t('Other cases')
    return { label, price: entry?.formatted ?? '-' }
  })
  const more = tiers.length - rows.length

  return (
    <div className='col-span-full min-w-0'>
      <div className='text-muted-foreground flex justify-between gap-2 text-xs'>
        <span>{zh ? '计费 Token 单价' : 'Billing token price'}</span>
        <span>/ 1M token</span>
      </div>
      {rows.map((row) => (
        <div
          key={row.label}
          className='border-border/60 flex items-baseline justify-between gap-2 border-t py-1.5 first:mt-1'
        >
          <span className='text-muted-foreground min-w-0 truncate text-xs'>
            {row.label}
          </span>
          <span className='shrink-0 font-mono text-base font-semibold tabular-nums'>
            {row.price}
          </span>
        </div>
      ))}
      {more > 0 && (
        <div className='text-muted-foreground text-xs'>
          {zh ? `还有 ${more} 个档位，见详情` : `${more} more tiers in details`}
        </div>
      )}
    </div>
  )
}
