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
// Twinlo: the top of the upstream sync page: sync status and four figures.
import type { ReactNode } from 'react'
import { RefreshCw } from 'lucide-react'

import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { cn } from '@/lib/utils'

import type { PageText } from './text'
import { type UpstreamModel, type UpstreamRun, type UpstreamState, lastGoodRun, marginOf } from './types'

function Kpi(props: { label: string; value: ReactNode; sub: string; tone?: 'warn' | 'bad' }) {
  return (
    <div className='bg-muted/50 rounded-xl px-4 py-3'>
      <div className='text-muted-foreground text-xs'>{props.label}</div>
      <div
        className={cn(
          'mt-1 text-2xl font-semibold tabular-nums',
          props.tone === 'warn' && 'text-amber-600 dark:text-amber-400',
          props.tone === 'bad' && 'text-destructive'
        )}
      >
        {props.value}
      </div>
      <div className='text-muted-foreground mt-0.5 truncate text-xs'>{props.sub}</div>
    </div>
  )
}

function runResult(run: UpstreamRun, text: PageText): string {
  if (!run.ok) return text.failed
  return run.changes.length ? text.changes(run.changes.length) : text.noChange
}

export function Overview(props: {
  state?: UpstreamState
  models: UpstreamModel[]
  symbol: string
  text: PageText
  syncing: boolean
  onSync: () => void
}) {
  const { state, models, symbol, text } = props
  const run = state?.runs?.[0]
  const good = lastGoodRun(state?.runs ?? [])
  const listed = models.filter((m) => m.available && m.status === 'listed')
  const pending = models.filter((m) => m.available && m.status === 'pending')
  const money = (value: number) => `${symbol}${value.toFixed(2)}`

  const alert = state?.balance_alert ?? 0
  const balance = good?.upstream_balance
  const low = balance !== undefined && alert > 0 && balance < alert

  let lowest: UpstreamModel | undefined
  for (const model of listed) {
    const margin = marginOf(model)
    if (margin === undefined) continue
    if (!lowest || margin < (marginOf(lowest) ?? Infinity)) lowest = model
  }
  const lowestMargin = lowest ? marginOf(lowest) : undefined

  return (
    <div className='space-y-4'>
      <div className='flex flex-wrap items-center gap-2'>
        <Badge variant={state?.enabled ? 'secondary' : 'outline'}>
          {state?.enabled ? text.autoOn(state.interval_minutes || 60) : text.autoOff}
        </Badge>
        <Badge variant={run && !run.ok ? 'destructive' : 'outline'}>
          {run
            ? text.lastRun(new Date(run.time * 1000).toLocaleString(), runResult(run, text))
            : text.noRun}
        </Badge>
        {run && !run.ok && good && (
          <Badge variant='outline'>
            {text.showingGood(new Date(good.time * 1000).toLocaleString())}
          </Badge>
        )}
        {run?.discount_error && <Badge variant='warning'>{text.discountFailed}</Badge>}
        <Button className='ml-auto' onClick={props.onSync} disabled={props.syncing}>
          <RefreshCw className={props.syncing ? 'animate-spin' : ''} />
          {text.syncNow}
        </Button>
      </div>
      <div className='grid grid-cols-2 gap-3 lg:grid-cols-4'>
        <Kpi
          label={text.kpiBalance}
          value={balance === undefined ? '—' : money(balance)}
          sub={
            balance === undefined
              ? text.balanceUnknown
              : text.balanceSub(money(good?.upstream_used ?? 0), alert > 0 ? money(alert) : text.alertOff)
          }
          tone={low ? 'bad' : undefined}
        />
        <Kpi
          label={text.kpiListed}
          value={
            <>
              {listed.length}
              <span className='text-muted-foreground ml-1 text-sm font-normal'>/ {models.length}</span>
            </>
          }
          sub={text.listedSub(
            listed.filter((m) => m.kind === 'video').length,
            listed.filter((m) => m.kind !== 'video').length
          )}
        />
        <Kpi
          label={text.kpiPending}
          value={pending.length}
          sub={text.pendingSub(pending.filter((m) => m.problem).length)}
          tone={pending.length ? 'warn' : undefined}
        />
        <Kpi
          label={text.kpiMargin}
          value={lowestMargin === undefined ? '—' : `${Math.round(lowestMargin * 1000) / 10}%`}
          sub={
            lowest && lowest.upstream_discount
              ? `${lowest.name} · ${text.discount(lowest.upstream_discount)}`
              : text.marginUnknown
          }
          tone={lowestMargin !== undefined && lowestMargin < 0 ? 'bad' : undefined}
        />
      </div>
    </div>
  )
}
