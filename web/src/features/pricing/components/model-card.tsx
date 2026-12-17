/*
Copyright (C) 2023-2026 QuantumNous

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

For commercial licensing, please contact support@quantumnous.com
*/
import { ChevronRight } from 'lucide-react'
import { memo, useMemo, type ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { CopyButton } from '@/components/copy-button'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardFooter, CardHeader } from '@/components/ui/card'
import { getLobeIcon } from '@/lib/lobe-icon'
import { useSystemConfigStore } from '@/stores/system-config-store'

import { DEFAULT_TOKEN_UNIT } from '../constants'
import { useBillingTime } from '../hooks/use-billing-time'
import {
  type DynamicPriceEntry,
  getCardExamplePrice,
  getDynamicDisplayGroupRatio,
  getDynamicPriceUnitLabelKey,
  getDynamicPricingSummary,
  isUnconfiguredTaskUsageModel,
} from '../lib/dynamic-price'
import { parseTags } from '../lib/filters'
import { isTokenBasedModel } from '../lib/model-helpers'
import { withBasePricing } from '../lib/plugin-pricing'
import { formatPrice, formatRequestPrice } from '../lib/price'
import { taskPriceLabel, taskUsageUnitLabel } from '../lib/task-price-display'
import { twinloText, twinloTokenPriceLabel } from '../lib/twinlo-card-text'
import { twinloPriceColumnLabel } from '../lib/twinlo-tier-label'
import type { PricingModel, PriceType, TokenUnit } from '../types'
import { ModelBillingModeBadge } from './model-billing-mode-badge'
import type { ModelPerfBadgeData } from './model-perf-badge'

export interface ModelCardProps {
  model: PricingModel
  onClick: (modelName: string) => void
  priceRate?: number
  usdExchangeRate?: number
  tokenUnit?: TokenUnit
  showRechargePrice?: boolean
  selectedGroup?: string
  perf?: ModelPerfBadgeData
}

export const ModelCard = memo(function ModelCard(props: ModelCardProps) {
  const { t, i18n } = useTranslation()
  const tokenUnit = props.tokenUnit ?? DEFAULT_TOKEN_UNIT
  const priceRate = props.priceRate ?? 1
  const usdExchangeRate = props.usdExchangeRate ?? 1
  const showRechargePrice = props.showRechargePrice ?? false
  // Prices summarise the model-level price when ordinary requests pay it.
  const model = useMemo(() => withBasePricing(props.model), [props.model])
  const isTokenBased = isTokenBasedModel(model)
  const tokenUnitLabel = tokenUnit === 'K' ? '1K' : '1M'
  const tags = parseTags(props.model.tags)
  const groups = props.model.enable_groups || []
  const modelIconKey = props.model.icon || props.model.vendor_icon
  const modelIcon = modelIconKey ? getLobeIcon(modelIconKey, 28) : null
  const initial = props.model.model_name?.charAt(0).toUpperCase() || '?'
  const isUnconfiguredTaskUsage = isUnconfiguredTaskUsageModel(model)
  const billingTime = useBillingTime(model.billing_expr)
  const currency = useSystemConfigStore((state) => state.config.currency)
  const dynamicPriceOptions = useMemo(
    () => ({
      now: billingTime === undefined ? undefined : new Date(billingTime),
      tokenUnit,
      showRechargePrice,
      priceRate,
      usdExchangeRate,
      groupRatioMultiplier: getDynamicDisplayGroupRatio(
        model,
        props.selectedGroup
      ),
    }),
    [
      model,
      props.selectedGroup,
      billingTime,
      tokenUnit,
      showRechargePrice,
      priceRate,
      usdExchangeRate,
    ]
  )
  const dynamicSummary = useMemo(
    () => getDynamicPricingSummary(model, dynamicPriceOptions),
    // Currency is read indirectly by the price formatter.
    // eslint-disable-next-line react-hooks/exhaustive-deps
    [model, dynamicPriceOptions, currency]
  )
  const cardExamplePrice = useMemo(
    () => getCardExamplePrice(model, dynamicPriceOptions),
    // Currency is read indirectly by the price formatter.
    // eslint-disable-next-line react-hooks/exhaustive-deps
    [model, dynamicPriceOptions, currency]
  )
  // Twinlo: one price per line, as the older model square shows them; a
  // tiered price shows its range and the tiers are in the details.
  const priceLines: PriceLine[] = []
  let priceNote: ReactNode = null
  const tagLabels: string[] = []
  if (dynamicSummary) {
    const cacheEntries = dynamicSummary.secondaryEntries.filter(
      (entry) =>
        (entry.field === 'cacheReadPrice' ||
          entry.field === 'cacheCreatePrice') &&
        entry.unit === 'token'
    )
    if (dynamicSummary.isSpecialExpression) {
      priceNote = (
        <div className='min-w-0'>
          <span className='text-warning'>
            {t('Special billing expression')}
          </span>
          <code className='text-muted-foreground mt-1 line-clamp-2 block font-mono text-xs break-all'>
            {dynamicSummary.rawExpression}
          </code>
        </div>
      )
    } else if (
      dynamicSummary.primaryEntries.length > 0 ||
      cacheEntries.length > 0
    ) {
      const entries = [
        ...dynamicSummary.primaryEntries.slice(
          0,
          dynamicSummary.providerCount ? 2 : undefined
        ),
        ...cacheEntries,
      ].sort((a, b) => entryOrder(a) - entryOrder(b))
      for (const entry of entries) {
        const unitLabelKey = getDynamicPriceUnitLabelKey(entry)
        priceLines.push({
          key: entry.key,
          label: cardEntryLabel(entry, t, i18n.language),
          price: entry.formattedRange ?? entry.formatted,
          unit:
            entry.unit === 'token' && entry.labelKind !== 'schema'
              ? `${tokenUnitLabel} Tokens`
              : taskUsageUnitLabel(
                  entry,
                  i18n.language,
                  unitLabelKey ? t(unitLabelKey) : tokenUnitLabel
                ),
        })
      }
      if (isTokenBased && !dynamicSummary.isTaskUsage) {
        tagLabels.push(t('Token-based'))
      }
      if (dynamicSummary.isTimePricing) {
        tagLabels.push(twinloText('timePricing', i18n.language))
      }
      if (dynamicSummary.isMixedBilling) {
        tagLabels.push(t('Token or per-call pricing'))
      }
    } else {
      priceNote = (
        <span className='text-muted-foreground'>
          {dynamicSummary.hasUnconfiguredProviders
            ? t('Usage-based billing · price not configured')
            : t('Dynamic Pricing')}
        </span>
      )
    }
    if (dynamicSummary.tierCount > 1) {
      tagLabels.unshift(
        twinloText('tiers', i18n.language, { n: dynamicSummary.tierCount })
      )
    }
  } else if (isUnconfiguredTaskUsage) {
    priceNote = (
      <span className='text-muted-foreground'>
        {t('Usage-based billing · price not configured')}
      </span>
    )
  } else if (isTokenBased) {
    const prices: { type: PriceType; field: string }[] = [
      { type: 'input', field: 'inputPrice' },
      { type: 'output', field: 'outputPrice' },
      ...(model.cache_ratio != null
        ? [{ type: 'cache' as const, field: 'cacheReadPrice' }]
        : []),
      ...(model.create_cache_ratio != null
        ? [{ type: 'create_cache' as const, field: 'cacheCreatePrice' }]
        : []),
    ]
    for (const price of prices) {
      priceLines.push({
        key: price.type,
        label: twinloTokenPriceLabel(price.field, i18n.language),
        price: formatPrice(
          model,
          price.type,
          tokenUnit,
          showRechargePrice,
          priceRate,
          usdExchangeRate,
          props.selectedGroup
        ),
        unit: `${tokenUnitLabel} Tokens`,
      })
    }
  } else {
    priceLines.push({
      key: 'request',
      label: twinloText('requestPrice', i18n.language),
      price: formatRequestPrice(
        model,
        showRechargePrice,
        priceRate,
        usdExchangeRate,
        props.selectedGroup
      ),
      unit: t('request'),
    })
  }

  return (
    <Card className='hover:ring-foreground/20 h-full min-w-0 gap-3 transition-colors'>
      <CardHeader className='flex flex-row items-start gap-3'>
        <div
          aria-hidden
          className='bg-muted/50 flex size-10 shrink-0 items-center justify-center rounded-lg'
        >
          {modelIcon || (
            <span className='text-muted-foreground text-sm font-bold'>
              {initial}
            </span>
          )}
        </div>
        <div className='min-w-0 flex-1'>
          <h3
            className='line-clamp-2 font-mono text-[15px] leading-snug font-semibold [overflow-wrap:anywhere]'
            title={props.model.model_name}
          >
            {props.model.model_name}
          </h3>
          {props.model.vendor_name && (
            <p
              className='text-muted-foreground mt-1 truncate text-xs'
              title={props.model.vendor_name}
            >
              {props.model.vendor_name}
            </p>
          )}
        </div>
        <CopyButton
          value={props.model.model_name}
          tooltip={t('Copy model name')}
          className='size-7'
          iconClassName='size-3.5'
        />
      </CardHeader>
      <CardContent className='flex flex-1 flex-col gap-3'>
        {props.model.description && (
          <p className='text-muted-foreground line-clamp-2 text-[13px] leading-5 break-words'>
            {props.model.description}
          </p>
        )}
        <div
          role='group'
          aria-label={t('Pricing')}
          className='flex min-w-0 flex-col gap-1'
        >
          {dynamicSummary?.providerCount && (
            <span className='text-muted-foreground text-xs break-words'>
              {t('{{count}} providers', {
                count: dynamicSummary.providerCount,
              })}
              {dynamicSummary.hasUnconfiguredProviders &&
                ` · ${t('Not configured for some providers')}`}
            </span>
          )}
          {priceLines.map((line) => (
            <p
              key={line.key}
              className='text-muted-foreground text-[13px] leading-6 break-words'
            >
              {line.label && <span>{line.label} </span>}
              <span className='text-foreground font-mono text-sm font-semibold tabular-nums'>
                {line.price}
              </span>
              <span className='whitespace-nowrap'> / {line.unit}</span>
            </p>
          ))}
          {priceNote}
          {cardExamplePrice && (
            <span className='text-muted-foreground text-xs break-words'>
              {twinloText('example', i18n.language)}
              {cardExamplePrice.label} ≈ {cardExamplePrice.formatted}
            </span>
          )}
        </div>
        <div
          role='group'
          aria-label={t('Tags')}
          className='mt-auto flex min-w-0 flex-wrap items-center gap-1.5'
        >
          <ModelBillingModeBadge model={props.model} />
          {tagLabels.map((label) => (
            <span
              key={label}
              className='bg-muted text-muted-foreground rounded-md px-1.5 py-0.5 text-xs'
            >
              {label}
            </span>
          ))}
          {tags.slice(0, 2).map((tag) => (
            <span
              key={tag}
              className='bg-muted text-muted-foreground rounded-md px-1.5 py-0.5 text-xs'
            >
              {tag}
            </span>
          ))}
        </div>
      </CardContent>
      <CardFooter className='border-border/60 mt-auto flex items-center justify-between gap-2 border-t pt-2'>
        <span className='text-muted-foreground min-w-0 truncate text-xs'>
          {groups.length > 0 && (
            <span title={groups.join(', ')}>
              {t('Groups')} {groups[0]}
              {groups.length > 1 && ` +${groups.length - 1}`}
            </span>
          )}
        </span>
        <Button
          variant='ghost'
          size='sm'
          onClick={() => props.onClick(props.model.model_name || '')}
        >
          {t('Details')}
          <ChevronRight aria-hidden className='size-3.5' />
        </Button>
      </CardFooter>
    </Card>
  )
})

type PriceLine = { key: string; label: string; price: string; unit: string }

// The generated video's price before the reference video's.
function entryOrder(entry: DynamicPriceEntry): number {
  if (entry.field === 'output_seconds') return 0
  if (entry.field === 'input_seconds') return 1
  return 0
}

// A tiered price's name on the card: the older square's long names for token
// prices, short names for prices per second of video.
function cardEntryLabel(
  entry: DynamicPriceEntry,
  t: (key: string) => string,
  language: string
): string {
  if (entry.labelKind !== 'schema') {
    return (
      twinloTokenPriceLabel(entry.field, language) || t(entry.shortLabel)
    )
  }
  if (entry.unit === 'second') return twinloPriceColumnLabel(entry.field, language)
  return taskPriceLabel(entry.description, entry.shortLabel, language)
}
