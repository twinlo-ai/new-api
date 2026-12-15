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
import { formatLogQuota } from '@/lib/format'

import type { UsageLog } from '../../data/schema'
import type { LogOtherData } from '../../types'

// Twinlo: async tasks are pre-charged on submit and settled on completion.
// The settlement log already carries the amounts; spell them out so callers
// can tell the two records of one task apart, as the classic logs did.

interface Segment {
  text: string
  muted?: boolean
  /** Shown on its own line instead of folded into "+N". */
  stack: true
}

const TEXT = {
  en: {
    refund: 'Async task difference refund',
    charge: 'Async task difference charge',
    final: 'Final charge',
    pre: 'Pre-charged',
    refunded: 'Refunded',
    charged: 'Charged',
    submit: 'Pre-charged on submit, settled by actual usage on completion',
    taskId: 'Task ID',
  },
  zh: {
    refund: '异步任务差额退款',
    charge: '异步任务差额补扣',
    final: '最终应扣',
    pre: '已预扣',
    refunded: '本次退还',
    charged: '本次补扣',
    submit: '提交时预扣，完成后按实际用量多退少补',
    taskId: '任务ID',
  },
} as const

function stringField(other: LogOtherData | null, key: string): string {
  const value = (other as Record<string, unknown> | null)?.[key]
  return typeof value === 'string' ? value : ''
}

function numberField(other: LogOtherData | null, key: string): number | null {
  const value = (other as Record<string, unknown> | null)?.[key]
  return typeof value === 'number' && Number.isFinite(value) ? value : null
}

/**
 * Detail segments for task logs. `settled` segments replace the default
 * details of a settlement log; otherwise they are appended to a submit log's
 * price details. Null when the log is neither. `language` is the i18n code.
 */
export function taskSettlementSegments(
  log: UsageLog,
  other: LogOtherData | null,
  language: string
): { settled: boolean; segments: Segment[] } | null {
  const text = TEXT[language.toLowerCase().startsWith('zh') ? 'zh' : 'en']
  const taskId = stringField(other, 'task_id')
  const taskLine: Segment[] = taskId
    ? [{ text: `${text.taskId}: ${taskId}`, muted: true, stack: true }]
    : []
  const pre = numberField(other, 'pre_consumed_quota')
  const actual = numberField(other, 'actual_quota')
  if (pre != null && actual != null && (log.type === 2 || log.type === 6)) {
    const refund = log.type === 6
    return { settled: true, segments: [
      { text: refund ? text.refund : text.charge, stack: true },
      { text: `${text.final}: ${formatLogQuota(actual)}`, muted: true, stack: true },
      { text: `${text.pre}: ${formatLogQuota(pre)}`, muted: true, stack: true },
      {
        text: `${refund ? text.refunded : text.charged}: ${formatLogQuota(log.quota)}`,
        muted: true,
        stack: true,
      },
      ...taskLine,
    ] }
  }
  if (log.type === 2 && other?.is_task) {
    return {
      settled: false,
      segments: [{ text: text.submit, muted: true, stack: true }, ...taskLine],
    }
  }
  return null
}

/** "账号折扣: 8 折" for logs billed with an account discount, else null. */
export function userDiscountSegment(
  other: LogOtherData | null,
  language: string,
  stack: boolean
): { text: string; muted: true; stack?: true } | null {
  const discount = numberField(other, 'user_discount')
  if (discount == null || discount === 1) return null
  const zh = language.toLowerCase().startsWith('zh')
  const surcharge = `${Math.round((discount - 1) * 10000) / 100}%`
  let label = zh ? `加价 ${surcharge}` : `${surcharge} surcharge`
  if (discount < 1) {
    label = zh
      ? `${Math.round(discount * 1000) / 100} 折`
      : `${Math.round((1 - discount) * 10000) / 100}% off`
  }
  const text = `${zh ? '账号折扣' : 'Account discount'}: ${label}`
  return stack ? { text, muted: true, stack: true } : { text, muted: true }
}
