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
// Twinlo: the model details as the older model square laid them out, one
// section after another instead of tabs.
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { CopyButton } from '@/components/copy-button'
import { GroupBadge } from '@/components/group-badge'
import { cn } from '@/lib/utils'

import type { TwinloEndpointRow } from '../lib/twinlo-endpoints'
import type { PricingModel } from '../types'
import { ModelBillingModeBadge } from './model-billing-mode-badge'

const TONES = {
  accent: 'bg-blue-100 text-blue-700 dark:bg-blue-500/20 dark:text-blue-300',
  violet:
    'bg-violet-100 text-violet-700 dark:bg-violet-500/20 dark:text-violet-300',
  amber:
    'bg-amber-100 text-amber-700 dark:bg-amber-500/20 dark:text-amber-300',
  green:
    'bg-emerald-100 text-emerald-700 dark:bg-emerald-500/20 dark:text-emerald-300',
} as const

export function TwinloDetailSection(props: {
  icon: React.ComponentType<{ className?: string }>
  tone: keyof typeof TONES
  title: string
  hint?: string
  children: ReactNode
}) {
  const Icon = props.icon
  return (
    <section className='border-b pb-5 last:border-b-0 last:pb-0'>
      <div className='mb-3 flex items-center gap-2.5'>
        <span
          className={cn(
            'inline-flex size-7 shrink-0 items-center justify-center rounded-full',
            TONES[props.tone]
          )}
        >
          <Icon className='size-3.5' />
        </span>
        <div className='min-w-0'>
          <h2 className='text-foreground text-sm font-semibold'>
            {props.title}
          </h2>
          {props.hint && (
            <p className='text-muted-foreground text-xs'>{props.hint}</p>
          )}
        </div>
      </div>
      <div className='space-y-4'>{props.children}</div>
    </section>
  )
}

export function TwinloEndpointList(props: { rows: TwinloEndpointRow[] }) {
  const { t } = useTranslation()
  return (
    <ul className='divide-y rounded-lg border'>
      {props.rows.map((row) => (
        <li
          key={row.key}
          className='flex min-w-0 flex-wrap items-center gap-x-3 gap-y-1 px-3 py-2'
        >
          <span className='text-muted-foreground w-40 shrink-0 text-xs'>
            {row.label}
          </span>
          <span className='bg-muted text-muted-foreground shrink-0 rounded px-1.5 py-0.5 font-mono text-[11px]'>
            {row.method}
          </span>
          <code className='min-w-0 flex-1 font-mono text-xs break-all'>
            {row.path}
          </code>
          <CopyButton
            value={row.path}
            className='size-6'
            iconClassName='size-3'
            tooltip={t('Copy')}
          />
        </li>
      ))}
    </ul>
  )
}

// One row per group: its ratio and billing type; its prices are the prices
// above times the ratio, so the tier table is not repeated per group.
export function TwinloGroupSummary(props: {
  model: PricingModel
  groups: string[]
  groupRatio: Record<string, number>
}) {
  const { t, i18n } = useTranslation()
  const zh = Boolean(i18n.language?.toLowerCase().startsWith('zh'))
  return (
    <div className='overflow-x-auto rounded-lg border'>
      <table className='w-full text-sm'>
        <thead>
          <tr className='text-muted-foreground border-b text-left text-xs'>
            <th className='px-3 py-2 font-medium'>{t('Group')}</th>
            <th className='px-3 py-2 font-medium'>
              {zh ? '分组倍率' : 'Group ratio'}
            </th>
            <th className='px-3 py-2 font-medium'>
              {zh ? '计费类型' : 'Billing type'}
            </th>
            <th className='px-3 py-2 font-medium'>
              {zh ? '价格摘要' : 'Price summary'}
            </th>
          </tr>
        </thead>
        <tbody>
          {props.groups.map((group) => {
            const ratio = props.groupRatio[group] || 1
            return (
              <tr key={group} className='border-b last:border-b-0'>
                <td className='px-3 py-2'>
                  <GroupBadge group={group} size='sm' />
                </td>
                <td className='px-3 py-2 font-mono text-xs'>{ratio}x</td>
                <td className='px-3 py-2'>
                  <ModelBillingModeBadge model={props.model} />
                </td>
                <td className='text-muted-foreground px-3 py-2 text-xs'>
                  {groupSummaryText(ratio, zh)}
                </td>
              </tr>
            )
          })}
        </tbody>
      </table>
    </div>
  )
}

function groupSummaryText(ratio: number, zh: boolean): string {
  if (ratio === 1) return zh ? '同上方价格' : 'Same as the prices above'
  return zh ? `上方价格 × ${ratio}` : `Prices above × ${ratio}`
}
