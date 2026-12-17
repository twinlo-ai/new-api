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
// Twinlo: the upstream bill tab: what upstream charged us, by day, model
// and key, from our account's logs on upstream (copied every 5 minutes).
import { useMemo, useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { RefreshCw } from 'lucide-react'
import { Bar, BarChart, CartesianGrid, XAxis, YAxis } from 'recharts'
import { toast } from 'sonner'

import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import {
  type ChartConfig,
  ChartContainer,
  ChartLegend,
  ChartLegendContent,
  ChartTooltip,
  ChartTooltipContent,
} from '@/components/ui/chart'
import { NativeSelect, NativeSelectOption } from '@/components/ui/native-select'
import { api } from '@/lib/api'
import { cn } from '@/lib/utils'

import {
  type BillData,
  type BillGroup,
  type BillLog,
  LOG_TYPE,
  OTHER_SERIES,
  money,
  summarize,
} from './bill-data'
import type { Lang } from './price-text'

const TEXT = {
  zh: {
    intro: '上游实际扣我们的钱（上游账号下所有令牌，包括没经过本网关的），每 5 分钟从上游同步一次。净消费 = 消费 − 退款。',
    last7: '近 7 天',
    last30: '近 30 天',
    thisMonth: '本月',
    lastMonth: '上月',
    allTokens: '全部令牌',
    syncNow: '立即同步',
    synced: (time: string) => `最近同步 ${time}`,
    neverSynced: '还没同步过',
    syncDone: (n: number) => `已同步 ${n} 条`,
    net: '净消费',
    perDay: (v: string) => `日均 ${v}`,
    topModel: '花得最多的模型',
    topup: '期间充值',
    byDay: '每天净消费（按模型）',
    other: '其他',
    byModel: '按模型',
    byToken: '按令牌',
    model: '模型',
    token: '令牌',
    calls: '消费次数',
    charged: '消费',
    refunded: '退款',
    netCol: '净消费',
    share: '占比',
    noToken: '（无令牌）',
    empty: '这段时间没有消费记录',
    logs: '明细',
    allModels: '全部模型',
    allTypes: '全部类型',
    time: '时间',
    type: '类型',
    amount: '金额',
    detail: '内容',
    types: { 1: '充值', 2: '消费', 3: '管理', 4: '系统', 5: '错误', 6: '退款' } as Record<number, string>,
    prev: '上一页',
    next: '下一页',
    page: (p: number, n: number, total: number) => `第 ${p} / ${n} 页，共 ${total} 条`,
  },
  en: {
    intro: 'What upstream actually charged us (every key of the upstream account, also keys used outside this gateway), copied from upstream every 5 minutes. Net = charges - refunds.',
    last7: 'Last 7 days',
    last30: 'Last 30 days',
    thisMonth: 'This month',
    lastMonth: 'Last month',
    allTokens: 'All keys',
    syncNow: 'Sync now',
    synced: (time: string) => `Last synced ${time}`,
    neverSynced: 'Not synced yet',
    syncDone: (n: number) => `${n} logs synced`,
    net: 'Net spend',
    perDay: (v: string) => `${v} a day`,
    topModel: 'Top model',
    topup: 'Top-ups',
    byDay: 'Net spend per day, by model',
    other: 'Other',
    byModel: 'By model',
    byToken: 'By key',
    model: 'Model',
    token: 'Key',
    calls: 'Charges',
    charged: 'Charged',
    refunded: 'Refunded',
    netCol: 'Net',
    share: 'Share',
    noToken: '(no key)',
    empty: 'No spending in this period',
    logs: 'Logs',
    allModels: 'All models',
    allTypes: 'All types',
    time: 'Time',
    type: 'Type',
    amount: 'Amount',
    detail: 'Content',
    types: { 1: 'Top-up', 2: 'Charge', 3: 'Manage', 4: 'System', 5: 'Error', 6: 'Refund' } as Record<number, string>,
    prev: 'Previous',
    next: 'Next',
    page: (p: number, n: number, total: number) => `Page ${p} of ${n}, ${total} logs`,
  },
}

type Preset = 'last7' | 'last30' | 'thisMonth' | 'lastMonth'
const PRESETS: Preset[] = ['last7', 'last30', 'thisMonth', 'lastMonth']

// Days are cut in Beijing time, as the server stores them.
function beijingToday(): Date {
  return new Date(Date.now() + 8 * 3600 * 1000)
}

function iso(date: Date): string {
  return date.toISOString().slice(0, 10)
}

function presetRange(preset: Preset): [string, string] {
  const today = beijingToday()
  const day = (offset: number) => iso(new Date(today.getTime() + offset * 86400000))
  const y = today.getUTCFullYear()
  const m = today.getUTCMonth()
  switch (preset) {
    case 'last7':
      return [day(-6), day(0)]
    case 'thisMonth':
      return [iso(new Date(Date.UTC(y, m, 1))), day(0)]
    case 'lastMonth':
      return [iso(new Date(Date.UTC(y, m - 1, 1))), iso(new Date(Date.UTC(y, m, 0)))]
    default:
      return [day(-29), day(0)]
  }
}

const SERIES_COLORS = ['var(--chart-1)', 'var(--chart-2)', 'var(--chart-3)', 'var(--chart-4)', 'var(--chart-5)']

function GroupTable(props: {
  rows: BillGroup[]
  total: number
  nameLabel: string
  emptyName: string
  symbol: string
  text: (typeof TEXT)['zh']
}) {
  const { text, symbol } = props
  return (
    <div className='overflow-x-auto'>
      <table className='w-full text-sm'>
        <thead>
          <tr className='text-muted-foreground border-b text-left text-xs'>
            <th className='py-2 pr-3 font-medium'>{props.nameLabel}</th>
            <th className='py-2 pr-3 text-right font-medium'>{text.calls}</th>
            <th className='py-2 pr-3 text-right font-medium'>{text.charged}</th>
            <th className='py-2 pr-3 text-right font-medium'>{text.refunded}</th>
            <th className='py-2 pr-3 text-right font-medium'>{text.netCol}</th>
            <th className='py-2 text-right font-medium'>{text.share}</th>
          </tr>
        </thead>
        <tbody>
          {props.rows.map((row) => (
            <tr key={row.name} className='border-b last:border-0'>
              <td className='py-2 pr-3 font-mono text-xs'>{row.name || props.emptyName}</td>
              <td className='py-2 pr-3 text-right tabular-nums'>{row.calls}</td>
              <td className='py-2 pr-3 text-right tabular-nums'>{money(row.charged, symbol)}</td>
              <td className='text-muted-foreground py-2 pr-3 text-right tabular-nums'>
                {row.refunded ? money(row.refunded, symbol) : '-'}
              </td>
              <td className='py-2 pr-3 text-right font-semibold tabular-nums'>{money(row.net, symbol)}</td>
              <td className='text-muted-foreground py-2 text-right tabular-nums'>
                {props.total > 0 ? `${((row.net / props.total) * 100).toFixed(1)}%` : '-'}
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  )
}

export function BillPanel(props: { lang: Lang }) {
  const text = TEXT[props.lang]
  const queryClient = useQueryClient()
  const [preset, setPreset] = useState<Preset>('last30')
  const [token, setToken] = useState('')
  const [model, setModel] = useState('')
  const [logType, setLogType] = useState(0)
  const [page, setPage] = useState(1)
  const [from, to] = presetRange(preset)

  const bill = useQuery({
    queryKey: ['twinlo-upstream-bill', from, to],
    queryFn: async (): Promise<BillData> => {
      const res = await api.get('/api/twinlo/upstream/bill', { params: { start_day: from, end_day: to } })
      if (!res.data?.success) throw new Error(res.data?.message || 'load failed')
      return res.data.data as BillData
    },
  })
  const pageSize = 20
  const logs = useQuery({
    queryKey: ['twinlo-upstream-bill-logs', from, to, token, model, logType, page],
    queryFn: async (): Promise<{ items: BillLog[]; total: number }> => {
      const res = await api.get('/api/twinlo/upstream/bill/logs', {
        params: { start_day: from, end_day: to, token, model, type: logType || undefined, p: page, page_size: pageSize },
      })
      if (!res.data?.success) throw new Error(res.data?.message || 'load failed')
      return res.data.data
    },
  })
  const sync = useMutation({
    mutationFn: async () => {
      const res = await api.post('/api/twinlo/upstream/bill/sync')
      if (!res.data?.success) throw new Error(res.data?.message || 'failed')
      return res.data.data.stored as number
    },
    onSuccess: (stored) => toast.success(text.syncDone(stored)),
    onError: (error: Error) => toast.error(error.message),
    onSettled: () => {
      queryClient.invalidateQueries({ queryKey: ['twinlo-upstream-bill'] })
      queryClient.invalidateQueries({ queryKey: ['twinlo-upstream-bill-logs'] })
    },
  })

  const data = bill.data
  const symbol = data?.currency === 'USD' ? '$' : '¥'
  const summary = useMemo(() => (data ? summarize(data, token) : undefined), [data, token])
  const tokens = useMemo(() => [...new Set((data?.rows ?? []).map((row) => row.token))].sort(), [data])
  const models = useMemo(() => (summary?.byModel ?? []).map((g) => g.name), [summary])

  const config: ChartConfig = {}
  ;(summary?.series ?? []).forEach((name, i) => {
    config[`s${i}`] = {
      label: name === OTHER_SERIES ? text.other : name,
      color: name === OTHER_SERIES ? 'var(--muted-foreground)' : (SERIES_COLORS.at(i) ?? 'var(--chart-1)'),
    }
  })
  const chartData = (summary?.chart ?? []).map((point) => {
    const out: Record<string, number | string> = { day: String(point.day).slice(5) }
    ;(summary?.series ?? []).forEach((name, i) => {
      out[`s${i}`] = Number(Number(point[name] ?? 0).toFixed(4))
    })
    return out
  })
  const pages = Math.max(1, Math.ceil((logs.data?.total ?? 0) / pageSize))
  const resetPage = () => setPage(1)

  return (
    <div className='space-y-4'>
      <p className='text-muted-foreground text-sm'>{text.intro}</p>

      <div className='flex flex-wrap items-center gap-2'>
        {PRESETS.map((key) => (
          <button
            key={key}
            type='button'
            onClick={() => {
              setPreset(key)
              resetPage()
            }}
            className={cn(
              'rounded-full border px-3 py-1 text-xs transition-colors',
              preset === key ? 'bg-foreground text-background border-foreground' : 'hover:bg-muted'
            )}
          >
            {text[key]}
          </button>
        ))}
        <span className='text-muted-foreground text-xs'>
          {from} ~ {to}
        </span>
        <NativeSelect
          size='sm'
          value={token}
          onChange={(event) => {
            setToken(event.target.value)
            resetPage()
          }}
          aria-label={text.token}
        >
          <NativeSelectOption value=''>{text.allTokens}</NativeSelectOption>
          {tokens.map((name) => (
            <NativeSelectOption key={name} value={name}>
              {name || text.noToken}
            </NativeSelectOption>
          ))}
        </NativeSelect>
        <div className='ml-auto flex items-center gap-2'>
          {data?.error && <Badge variant='destructive'>{data.error}</Badge>}
          <span className='text-muted-foreground text-xs'>
            {data?.synced_at ? text.synced(new Date(data.synced_at * 1000).toLocaleString()) : text.neverSynced}
          </span>
          <Button size='sm' variant='outline' onClick={() => sync.mutate()} disabled={sync.isPending}>
            <RefreshCw className={cn('mr-1 h-3.5 w-3.5', sync.isPending && 'animate-spin')} />
            {text.syncNow}
          </Button>
        </div>
      </div>

      {summary && (
        <div className='grid gap-3 sm:grid-cols-3'>
          <div className='bg-card rounded-xl border p-4'>
            <div className='text-muted-foreground text-xs'>{text.net}</div>
            <div className='mt-1 text-2xl font-semibold tabular-nums'>{money(summary.net, symbol)}</div>
            <div className='text-muted-foreground mt-1 text-xs'>
              {text.perDay(money(summary.net / Math.max(summary.days.length, 1), symbol))}
            </div>
          </div>
          <div className='bg-card rounded-xl border p-4'>
            <div className='text-muted-foreground text-xs'>{text.topModel}</div>
            <div className='mt-1 truncate font-mono text-base font-semibold'>{summary.byModel.at(0)?.name ?? '-'}</div>
            <div className='text-muted-foreground mt-1 text-xs'>
              {summary.byModel.at(0) ? money(summary.byModel.at(0)?.net ?? 0, symbol) : ''}
            </div>
          </div>
          <div className='bg-card rounded-xl border p-4'>
            <div className='text-muted-foreground text-xs'>{text.topup}</div>
            <div className='mt-1 text-2xl font-semibold tabular-nums'>{money(summary.topup, symbol)}</div>
          </div>
        </div>
      )}

      {summary && summary.byModel.length === 0 && (
        <p className='text-muted-foreground py-8 text-center text-sm'>{text.empty}</p>
      )}

      {summary && summary.byModel.length > 0 && (
        <>
          <div className='bg-card rounded-xl border p-4'>
            <div className='mb-3 text-sm font-medium'>{text.byDay}</div>
            <ChartContainer config={config} className='aspect-auto h-72 w-full'>
              <BarChart data={chartData} margin={{ left: 8, right: 8 }}>
                <CartesianGrid vertical={false} />
                <XAxis dataKey='day' tickLine={false} axisLine={false} minTickGap={12} />
                <YAxis tickLine={false} axisLine={false} width={56} tickFormatter={(v: number) => `${symbol}${v}`} />
                <ChartTooltip
                  content={
                    <ChartTooltipContent
                      formatter={(value, name, item) => (
                        <div className='flex w-full items-center gap-2'>
                          <span className='h-2.5 w-2.5 shrink-0 rounded-[2px]' style={{ background: item.color }} />
                          <span className='text-muted-foreground'>{config[String(name)]?.label ?? name}</span>
                          <span className='ml-auto pl-4 font-mono font-medium tabular-nums'>
                            {money(Number(value), symbol)}
                          </span>
                        </div>
                      )}
                    />
                  }
                />
                <ChartLegend content={<ChartLegendContent />} />
                {(summary.series ?? []).map((name, i) => (
                  <Bar key={name} dataKey={`s${i}`} stackId='spend' fill={`var(--color-s${i})`} />
                ))}
              </BarChart>
            </ChartContainer>
          </div>

          <div className='grid gap-4 lg:grid-cols-2'>
            <div className='bg-card rounded-xl border p-4'>
              <div className='mb-2 text-sm font-medium'>{text.byModel}</div>
              <GroupTable
                rows={summary.byModel}
                total={summary.net}
                nameLabel={text.model}
                emptyName='-'
                symbol={symbol}
                text={text}
              />
            </div>
            <div className='bg-card rounded-xl border p-4'>
              <div className='mb-2 text-sm font-medium'>{text.byToken}</div>
              <GroupTable
                rows={summary.byToken}
                total={summary.byToken.reduce((sum, g) => sum + g.net, 0)}
                nameLabel={text.token}
                emptyName={text.noToken}
                symbol={symbol}
                text={text}
              />
            </div>
          </div>
        </>
      )}

      <div className='bg-card rounded-xl border p-4'>
        <div className='mb-3 flex flex-wrap items-center gap-2'>
          <div className='text-sm font-medium'>{text.logs}</div>
          <NativeSelect
            size='sm'
            value={model}
            onChange={(event) => {
              setModel(event.target.value)
              resetPage()
            }}
            aria-label={text.model}
          >
            <NativeSelectOption value=''>{text.allModels}</NativeSelectOption>
            {models.map((name) => (
              <NativeSelectOption key={name} value={name}>
                {name}
              </NativeSelectOption>
            ))}
          </NativeSelect>
          <NativeSelect
            size='sm'
            value={String(logType)}
            onChange={(event) => {
              setLogType(Number(event.target.value))
              resetPage()
            }}
            aria-label={text.type}
          >
            <NativeSelectOption value='0'>{text.allTypes}</NativeSelectOption>
            {[LOG_TYPE.charge, LOG_TYPE.refund, LOG_TYPE.topup].map((value) => (
              <NativeSelectOption key={value} value={String(value)}>
                {text.types[value]}
              </NativeSelectOption>
            ))}
          </NativeSelect>
        </div>
        <div className='overflow-x-auto'>
          <table className='w-full text-sm'>
            <thead>
              <tr className='text-muted-foreground border-b text-left text-xs'>
                <th className='py-2 pr-3 font-medium'>{text.time}</th>
                <th className='py-2 pr-3 font-medium'>{text.token}</th>
                <th className='py-2 pr-3 font-medium'>{text.model}</th>
                <th className='py-2 pr-3 font-medium'>{text.type}</th>
                <th className='py-2 pr-3 text-right font-medium'>{text.amount}</th>
                <th className='py-2 font-medium'>{text.detail}</th>
              </tr>
            </thead>
            <tbody>
              {(logs.data?.items ?? []).map((log) => (
                <tr key={log.id} className='border-b align-top last:border-0'>
                  <td className='py-2 pr-3 whitespace-nowrap tabular-nums'>
                    {new Date(log.created_at * 1000).toLocaleString()}
                  </td>
                  <td className='py-2 pr-3 whitespace-nowrap'>{log.token_name || text.noToken}</td>
                  <td className='py-2 pr-3 font-mono text-xs whitespace-nowrap'>{log.model_name || '-'}</td>
                  <td className='py-2 pr-3 whitespace-nowrap'>{text.types[log.type] ?? log.type}</td>
                  <td className='py-2 pr-3 text-right whitespace-nowrap tabular-nums'>
                    {money(log.type === LOG_TYPE.refund ? -log.amount : log.amount, symbol, 4)}
                  </td>
                  <td className='text-muted-foreground max-w-md py-2 text-xs break-all'>
                    {log.content || log.task_id || log.request_id}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
        <div className='mt-3 flex items-center justify-end gap-2 text-xs'>
          <span className='text-muted-foreground'>{text.page(page, pages, logs.data?.total ?? 0)}</span>
          <Button size='sm' variant='outline' disabled={page <= 1} onClick={() => setPage(page - 1)}>
            {text.prev}
          </Button>
          <Button size='sm' variant='outline' disabled={page >= pages} onClick={() => setPage(page + 1)}>
            {text.next}
          </Button>
        </div>
      </div>
    </div>
  )
}
