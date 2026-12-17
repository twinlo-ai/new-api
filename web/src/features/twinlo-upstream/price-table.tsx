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
// Twinlo: one model's price on the upstream sync page, laid out as a small
// table of our USD price over the upstream list price.
import { type ReactNode, useState } from 'react'

import { Input } from '@/components/ui/input'

import { type Lang, PRICE_TEXT } from './price-text'

export interface PriceLine {
  row: string
  column: string
  upstream: number
  ours: number
}

export interface PeakHours {
  time_zone: string
  weekday_from: number
  weekday_to: number
  hour_from: number
  hour_to: number
  factor: number
}

const COLUMN: Record<Lang, Record<string, string>> = {
  zh: {
    input: '输入',
    output: '输出',
    cache_read: '缓存命中',
    cache_write: '缓存写入',
    cache_write_1h: '缓存写入（1 小时）',
    cache_write_12h: '缓存写入（12 小时）',
    tokens: '无参考视频',
    video_tokens: '有参考视频',
    request: '每次调用',
    seconds: '每秒',
    input_seconds: '参考视频（每秒）',
    output_seconds: '生成视频（每秒）',
  },
  en: {
    input: 'Input',
    output: 'Output',
    cache_read: 'Cache hit',
    cache_write: 'Cache write',
    cache_write_1h: 'Cache write (1h)',
    cache_write_12h: 'Cache write (12h)',
    tokens: 'No reference video',
    video_tokens: 'With reference video',
    request: 'Per request',
    seconds: 'Per second',
    input_seconds: 'Reference video (per second)',
    output_seconds: 'Generated video (per second)',
  },
}

const ORDER = [
  'input',
  'output',
  'cache_read',
  'cache_write',
  'cache_write_1h',
  'cache_write_12h',
  'tokens',
  'video_tokens',
  'seconds',
  'input_seconds',
  'output_seconds',
  'request',
]

const WEEKDAY: Record<Lang, string[]> = {
  zh: ['周日', '周一', '周二', '周三', '周四', '周五', '周六'],
  en: ['Sun', 'Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat'],
}

function money(value: number, symbol: string): string {
  const digits = value !== 0 && Math.abs(value) < 0.01 ? 6 : 4
  return `${symbol}${Number(value.toFixed(digits))}`
}

// Our USD price in yuan, at the sync's rate: " ≈¥1.51".
export function InYuan(props: { usd: number; rate?: number }) {
  if (!props.rate) return null
  return <span className='text-muted-foreground ml-1 text-xs'>≈{money(props.usd * props.rate, '¥')}</span>
}

function rowLabel(row: string, video: boolean, lang: Lang): string {
  if (!video) return row
  if (!row) return PRICE_TEXT[lang].allResolutions
  return row.replaceAll('_', ' / ')
}

const RESOLUTION_ORDER = ['', '480p_720p', '480p', '720p', '1080p', '2k', '4k']

function rowRank(row: string): number {
  const index = RESOLUTION_ORDER.indexOf(row.toLowerCase())
  return index < 0 ? RESOLUTION_ORDER.length : index
}

// Groups peak windows by their days: "Mon–Fri 9:00–12:00, 14:00–18:00".
function peakText(peaks: PeakHours[], lang: Lang, withFactor: boolean): string {
  const days = WEEKDAY[lang]
  const groups = new Map<string, string[]>()
  for (const peak of peaks) {
    const from = days[peak.weekday_from] ?? String(peak.weekday_from)
    const to = days[peak.weekday_to - 1] ?? String(peak.weekday_to - 1)
    const label = PRICE_TEXT[lang].dayRange(from, to)
    const factor = withFactor ? ` ×${peak.factor}` : ''
    const hours = `${peak.hour_from}:00–${peak.hour_to}:00${factor}`
    groups.set(label, [...(groups.get(label) ?? []), hours])
  }
  return [...groups.entries()]
    .map(([label, hours]) => `${label} ${hours.join(PRICE_TEXT[lang].listSeparator)}`)
    .join(PRICE_TEXT[lang].listSeparator)
}

export function PriceTable(props: {
  lines?: PriceLine[]
  peaks?: PeakHours[]
  video: boolean
  upstreamSymbol: string
  lang: Lang
  // The discount upstream gives us on this model, to show our cost.
  discount?: number
  // CNY per USD: our USD prices are also shown in yuan.
  cnyRate?: number
}) {
  const lines = props.lines ?? []
  if (lines.length === 0) return null
  const columns = ORDER.filter((column) =>
    lines.some((line) => line.column === column)
  )
  const rows = [...new Set(lines.map((line) => line.row))]
  if (props.video) rows.sort((a, b) => rowRank(a) - rowRank(b))
  const showRows = rows.length > 1 || rows[0] !== '' || props.video
  const peaks = props.peaks ?? []
  const peakFactor = peaks[0]?.factor
  const sameFactor = peaks.every((peak) => peak.factor === peakFactor)

  return (
    <div className='space-y-1.5'>
      <div
        className='grid items-baseline gap-x-5 gap-y-1'
        style={{
          gridTemplateColumns: `${showRows ? 'auto ' : ''}repeat(${columns.length}, auto)`,
          width: 'max-content',
        }}
      >
        {showRows && <span />}
        {columns.map((column) => (
          <span key={column} className='text-muted-foreground text-xs'>
            {COLUMN[props.lang][column] ?? column}
          </span>
        ))}
        {rows.map((row) => (
          <RowCells
            key={row || '-'}
            label={showRows ? rowLabel(row, props.video, props.lang) : null}
            cells={columns.map((column) => ({
              column,
              line: lines.find(
                (line) => line.row === row && line.column === column
              ),
            }))}
            upstreamSymbol={props.upstreamSymbol}
            discount={props.discount}
            cnyRate={props.cnyRate}
            lang={props.lang}
          />
        ))}
      </div>
      {peaks.length > 0 && (
        <div className='text-muted-foreground text-xs'>
          {PRICE_TEXT[props.lang].peakHours}
          {sameFactor ? ` ×${peakFactor}` : ''}
          {PRICE_TEXT[props.lang].colon}
          {peakText(peaks, props.lang, !sameFactor)}
          {PRICE_TEXT[props.lang].timeZone(peaks[0].time_zone)}
        </div>
      )}
    </div>
  )
}

function RowCells(props: {
  label: string | null
  cells: { column: string; line?: PriceLine }[]
  upstreamSymbol: string
  discount?: number
  cnyRate?: number
  lang: Lang
}) {
  return (
    <>
      {props.label !== null && <span className='text-sm'>{props.label}</span>}
      {props.cells.map(({ column, line: cell }) => (
        <span key={column} className='font-mono whitespace-nowrap'>
          {cell ? (
            <>
              <span className='text-sm font-semibold'>
                {money(cell.ours, '$')}
              </span>
              <InYuan usd={cell.ours} rate={props.cnyRate} />
              <span className='text-muted-foreground block text-xs'>
                {PRICE_TEXT[props.lang].list} {money(cell.upstream, props.upstreamSymbol)}
              </span>
              {props.discount ? (
                <span className='block text-xs text-amber-600 dark:text-amber-400'>
                  {PRICE_TEXT[props.lang].cost}{' '}
                  {money(cell.upstream * props.discount, props.upstreamSymbol)}
                </span>
              ) : null}
            </>
          ) : (
            <span className='text-muted-foreground text-xs'>-</span>
          )}
        </span>
      ))}
    </>
  )
}

// Output pixels per second-frame at 16:9, as the video plugin estimates
// them (480p is measured); upstream bills pixels x 24 fps / 1024 tokens.
const RESOLUTION_PIXELS: Record<string, number> = {
  '480p': 864 * 496,
  '720p': 1280 * 720,
  '1080p': 1920 * 1080,
  '4k': 3840 * 2160,
}
const RESOLUTION_ORDER_PLAIN = ['480p', '720p', '1080p', '4k']

function tokensPerSecond(resolution: string): number {
  return ((RESOLUTION_PIXELS[resolution] ?? 0) * 24) / 1024
}

// A video model's price per second of output, and our cost, per resolution.
export function PerSecondTable(props: {
  lines?: PriceLine[]
  discount?: number
  upstreamSymbol: string
  cnyRate?: number
  lang: Lang
}) {
  const words = PRICE_TEXT[props.lang]
  const lines = (props.lines ?? []).filter(
    (line) => line.column === 'tokens' || line.column === 'video_tokens'
  )
  if (lines.length === 0) return null
  // A row names its resolutions ("480p_720p"); none means 480p and 720p.
  const resolutionsOf = (row: string) => (row ? row.split('_') : ['480p', '720p'])
  const resolutions = RESOLUTION_ORDER_PLAIN.filter((resolution) =>
    lines.some((line) => resolutionsOf(line.row).includes(resolution))
  )
  const columns = ['tokens', 'video_tokens'].filter((column) =>
    lines.some((line) => line.column === column)
  )
  const cell = (resolution: string, column: string) => {
    const line = lines.find(
      (item) => item.column === column && resolutionsOf(item.row).includes(resolution)
    )
    if (!line) return <span className='text-muted-foreground text-xs'>-</span>
    const tps = tokensPerSecond(resolution)
    return (
      <span className='font-mono whitespace-nowrap'>
        <span className='text-sm font-semibold'>
          {money((line.ours * tps) / 1e6, '$')}
        </span>
        <span className='text-muted-foreground text-xs'>{words.perSecond}</span>
        <InYuan usd={(line.ours * tps) / 1e6} rate={props.cnyRate} />
        {props.discount ? (
          <span className='block text-xs text-amber-600 dark:text-amber-400'>
            {words.cost}{' '}
            {money((line.upstream * props.discount * tps) / 1e6, props.upstreamSymbol)}
            {words.perSecond}
          </span>
        ) : null}
      </span>
    )
  }
  return (
    <div className='bg-muted/40 space-y-1 rounded-md p-2'>
      <div className='text-muted-foreground text-xs'>{words.perSecondTitle}</div>
      <div
        className='grid items-baseline gap-x-5 gap-y-1'
        style={{
          gridTemplateColumns: `auto repeat(${columns.length}, auto)`,
          width: 'max-content',
        }}
      >
        <span />
        {columns.map((column) => (
          <span key={column} className='text-muted-foreground text-xs'>
            {COLUMN[props.lang][column]}
          </span>
        ))}
        {resolutions.map((resolution) => (
          <PerSecondRow
            key={resolution}
            label={`${resolution} · ${Math.round(tokensPerSecond(resolution)).toLocaleString()} ${words.tokensPerSecond}`}
            cells={columns.map((column) => ({ column, node: cell(resolution, column) }))}
          />
        ))}
      </div>
      <div className='text-muted-foreground text-xs'>{words.perSecondNote}</div>
    </div>
  )
}

function PerSecondRow(props: {
  label: string
  cells: { column: string; node: ReactNode }[]
}) {
  return (
    <>
      <span className='text-sm whitespace-nowrap'>{props.label}</span>
      {props.cells.map(({ column, node }) => (
        <span key={column}>{node}</span>
      ))}
    </>
  )
}

export function RawPrice(props: {
  upstream: string
  ours: string
  lang: Lang
  open?: boolean
}) {
  const [open, setOpen] = useState(Boolean(props.open))
  if (!props.upstream && !props.ours) return null
  return (
    <div className='text-xs'>
      <button
        type='button'
        className='text-primary hover:underline'
        onClick={() => setOpen(!open)}
      >
        {open ? PRICE_TEXT[props.lang].hideRaw : PRICE_TEXT[props.lang].showRaw}
      </button>
      {open && (
        <div className='text-muted-foreground mt-1 max-w-[560px] space-y-1 font-mono text-[11px] break-all whitespace-normal'>
          <div>
            {PRICE_TEXT[props.lang].rawUpstream}
            {props.upstream}
          </div>
          <div>
            {PRICE_TEXT[props.lang].rawOurs}
            {props.ours}
          </div>
        </div>
      )}
    </div>
  )
}

export function MultiplierInput(props: {
  value?: number
  own?: boolean
  global: number
  disabled: boolean
  lang: Lang
  onSave: (multiplier: number) => void
}) {
  const initial = props.own && props.value ? String(props.value) : ''
  const [draft, setDraft] = useState(initial)
  const [saved, setSaved] = useState(initial)
  const [error, setError] = useState('')

  // Enter and the blur that follows would both save; save each value once.
  const commit = () => {
    const text = draft.trim()
    if (text === saved) return
    const value = text === '' ? 0 : Number(text)
    if (!Number.isFinite(value) || value < 0 || value > 100 || (value > 0 && value < 0.01)) {
      setError(PRICE_TEXT[props.lang].multiplierError)
      return
    }
    setError('')
    setSaved(text)
    props.onSave(value)
  }

  return (
    <div className='w-[120px] space-y-1'>
      <Input
        className='h-8 font-mono text-sm'
        value={draft}
        placeholder={PRICE_TEXT[props.lang].followPage(props.global)}
        disabled={props.disabled}
        onChange={(event) => {
          setDraft(event.target.value)
          setError('')
        }}
        onBlur={commit}
        onKeyDown={(event) => {
          if (event.key === 'Enter') commit()
        }}
      />
      {error && <div className='text-destructive text-xs'>{error}</div>}
    </div>
  )
}


