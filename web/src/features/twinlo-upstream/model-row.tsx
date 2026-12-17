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
// Twinlo: one model on the upstream sync page: a summary line that opens to
// its prices, our cost and a per-second reference.
import { useState } from 'react'
import { ChevronDown } from 'lucide-react'

import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { cn } from '@/lib/utils'

import { InYuan, MultiplierInput, PerSecondTable, PriceTable, RawPrice } from './price-table'
import { type Lang, PER_SECOND_COLUMNS, problemText } from './price-text'
import type { PageText } from './text'
import { type UpstreamModel, marginOf, statusOf } from './types'

function money(value: number, symbol: string): string {
  let digits = 2
  if (value < 0.01) digits = 4
  else if (value < 1) digits = 3
  return `${symbol}${Number(value.toFixed(digits))}`
}

const STATUS_CLASS: Record<string, string> = {
  listed: 'bg-emerald-500/10 text-emerald-700 dark:text-emerald-400',
  pending: 'bg-amber-500/10 text-amber-700 dark:text-amber-400',
  hidden: 'bg-muted text-muted-foreground',
  gone: 'bg-destructive/10 text-destructive',
}

function perSecond(lines: { column: string }[]): boolean {
  return lines.length > 0 && lines.every((line) => PER_SECOND_COLUMNS.includes(line.column))
}

// The one-line price of a model: its lowest price, or input and output.
function PriceSummary(props: { model: UpstreamModel; symbol: string; text: PageText; cnyRate?: number }) {
  const { model, symbol, text, cnyRate } = props
  const lines = model.prices ?? []
  const discount = model.upstream_discount
  if (lines.length === 0) return <span className='text-muted-foreground text-xs'>—</span>
  const request = lines.find((line) => line.column === 'request')
  const input = lines.find((line) => line.column === 'input')
  const output = lines.find((line) => line.column === 'output')
  if (model.kind !== 'video' && input) {
    return (
      <div className='text-xs'>
        <div>
          <span className='text-muted-foreground'>{text.input} </span>
          <span className='font-mono text-sm font-semibold'>{money(input.ours, '$')}</span>
          <InYuan usd={input.ours} rate={cnyRate} />
          {output && (
            <>
              <span className='text-muted-foreground'> · {text.output} </span>
              <span className='font-mono text-sm font-semibold'>{money(output.ours, '$')}</span>
              <InYuan usd={output.ours} rate={cnyRate} />
            </>
          )}
        </div>
        {discount ? (
          <div className='text-amber-600 dark:text-amber-400'>
            {text.cost} {money(input.upstream * discount, symbol)}
            {output ? ` / ${money(output.upstream * discount, symbol)}` : ''}
          </div>
        ) : null}
      </div>
    )
  }
  if (request && lines.length === 1) {
    return (
      <div className='text-xs'>
        <span className='font-mono text-sm font-semibold'>{money(request.ours, '$')}</span>
        <span className='text-muted-foreground'> {text.perRequest}</span>
        <InYuan usd={request.ours} rate={cnyRate} />
      </div>
    )
  }
  const lowest = lines.reduce((a, b) => (b.ours < a.ours ? b : a))
  const cheapestCost = Math.min(...lines.map((line) => line.upstream))
  const unit = perSecond(lines) ? text.perSecond : text.perMillion
  return (
    <div className='text-xs'>
      <div>
        <span className='text-muted-foreground'>{text.fromPrice} </span>
        <span className='font-mono text-sm font-semibold'>{money(lowest.ours, '$')}</span>
        <span className='text-muted-foreground'> {unit}</span>
        <InYuan usd={lowest.ours} rate={cnyRate} />
      </div>
      {discount ? (
        <div className='text-amber-600 dark:text-amber-400'>
          {text.costFrom(money(cheapestCost * discount, symbol))}
        </div>
      ) : null}
    </div>
  )
}

function MarginSummary(props: { model: UpstreamModel; text: PageText }) {
  const { model, text } = props
  const margin = marginOf(model)
  if (margin === undefined || !model.upstream_discount) {
    return <span className='text-muted-foreground text-xs'>{text.discountUnknown}</span>
  }
  const pct = Math.round(margin * 1000) / 10
  return (
    <div className='text-xs' title={model.upstream_group}>
      <div className='text-muted-foreground'>{text.discount(model.upstream_discount)}</div>
      <div
        className={cn(
          'text-sm font-semibold',
          margin < 0 ? 'text-destructive' : 'text-emerald-600 dark:text-emerald-400'
        )}
      >
        {text.margin(pct)}
      </div>
    </div>
  )
}

export function ModelRow(props: {
  model: UpstreamModel
  symbol: string
  // CNY per USD: our USD prices are also shown in yuan.
  cnyRate?: number
  lang: Lang
  text: PageText
  globalMultiplier: number
  busy: boolean
  onStatus: (status: string) => void
  onMultiplier: (multiplier: number) => void
}) {
  const { model, text } = props
  const [open, setOpen] = useState(false)
  const status = statusOf(model)
  const peak = model.peak_hours?.[0]?.factor
  // Controls inside the summary line do not open or close it.
  const stop = (event: { stopPropagation: () => void }) => event.stopPropagation()

  return (
    <div className='bg-card rounded-xl border'>
      <div
        role='button'
        tabIndex={0}
        aria-expanded={open}
        aria-label={open ? text.collapse : text.expand}
        onClick={() => setOpen(!open)}
        onKeyDown={(event) => {
          if (event.key === 'Enter' || event.key === ' ') {
            event.preventDefault()
            setOpen(!open)
          }
        }}
        className='hover:bg-muted/30 grid cursor-pointer grid-cols-1 items-center gap-3 rounded-xl px-4 py-3 md:grid-cols-[minmax(0,2.2fr)_minmax(0,1.5fr)_minmax(0,1fr)_auto_auto]'
      >
        <div className='min-w-0'>
          <div className='truncate font-mono text-sm font-semibold'>{model.name}</div>
          <div className='mt-1 flex flex-wrap gap-1.5'>
            <Badge variant='secondary'>{model.kind === 'video' ? text.video : text.chat}</Badge>
            <span className={cn('rounded-full px-2 py-0.5 text-xs font-medium', STATUS_CLASS[status])}>
              {text.filters[status]}
            </span>
            {peak ? <Badge variant='outline'>{text.peak(peak)}</Badge> : null}
            {model.own_multiplier ? <Badge variant='outline'>{text.ownMultiplier}</Badge> : null}
          </div>
          {model.problem && (
            <div className='mt-1 text-xs text-amber-700 dark:text-amber-400'>
              {problemText(model.problem, props.lang)}
            </div>
          )}
        </div>
        <PriceSummary model={model} symbol={props.symbol} text={text} cnyRate={props.cnyRate} />
        <MarginSummary model={model} text={text} />
        <div onClick={stop} onKeyDown={stop} role='presentation'>
          {model.available && (
            <MultiplierInput
              key={`${model.name}-${model.own_multiplier ? model.multiplier : ''}`}
              value={model.multiplier}
              own={model.own_multiplier}
              global={props.globalMultiplier}
              disabled={props.busy}
              lang={props.lang}
              onSave={props.onMultiplier}
            />
          )}
        </div>
        <div className='flex items-center gap-1' onClick={stop} onKeyDown={stop} role='presentation'>
          {model.available && model.status !== 'listed' && (
            <Button
              size='sm'
              onClick={() => props.onStatus('listed')}
              disabled={props.busy || Boolean(model.problem)}
            >
              {text.list}
            </Button>
          )}
          {model.status === 'listed' && (
            <Button size='sm' variant='outline' onClick={() => props.onStatus('pending')} disabled={props.busy}>
              {text.unlist}
            </Button>
          )}
          {model.status !== 'hidden' && (
            <Button size='sm' variant='ghost' onClick={() => props.onStatus('hidden')} disabled={props.busy}>
              {text.hide}
            </Button>
          )}
          <Button
            size='icon'
            variant='ghost'
            aria-label={open ? text.collapse : text.expand}
            onClick={() => setOpen(!open)}
          >
            <ChevronDown className={cn('h-4 w-4 transition-transform', open && 'rotate-180')} />
          </Button>
        </div>
      </div>
      {open && (
        <div className='grid gap-6 border-t px-4 py-4 md:grid-cols-2'>
          <div className='space-y-2'>
            <div className='text-muted-foreground text-xs'>
              {perSecond(model.prices ?? []) ? text.priceDetailPerSecond : text.priceDetail}
            </div>
            <PriceTable
              lines={model.prices}
              peaks={model.peak_hours}
              video={model.kind === 'video'}
              upstreamSymbol={props.symbol}
              lang={props.lang}
              discount={model.upstream_discount}
              cnyRate={props.cnyRate}
            />
            <RawPrice upstream={model.upstream_price} ours={model.our_price} lang={props.lang} />
          </div>
          {model.kind === 'video' && (
            <PerSecondTable
              lines={model.prices}
              discount={model.upstream_discount}
              upstreamSymbol={props.symbol}
              cnyRate={props.cnyRate}
              lang={props.lang}
            />
          )}
        </div>
      )}
    </div>
  )
}
