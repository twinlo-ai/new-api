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
// Twinlo: per-account discount (0.8 = 20% off), labels kept out of the
// official locale files.

export function isZh(language: string | undefined): boolean {
  return Boolean(language?.toLowerCase().startsWith('zh'))
}

/** "8 折" / "20% off", or "原价" / "Full price" at 1. */
export function discountLabel(discount: number | undefined, language: string): string {
  const value = discount && discount > 0 ? discount : 1
  const zh = isZh(language)
  if (Math.abs(value - 1) < 1e-9) return zh ? '原价' : 'Full price'
  if (value > 1) {
    const pct = Math.round((value - 1) * 10000) / 100
    return zh ? `加价 ${pct}%` : `${pct}% surcharge`
  }
  const zhe = Math.round(value * 1000) / 100
  const pct = Math.round((1 - value) * 10000) / 100
  return zh ? `${zhe} 折` : `${pct}% off`
}

export const DISCOUNT_TEXT = {
  en: {
    label: 'Account discount',
    hint: 'Multiplies every price this account pays: 0.8 is 20% off, 1 is full price.',
    modelLabel: 'Per-model discounts',
    modelHint:
      'A model listed here uses its own discount instead of the account discount.',
    modelName: 'Model',
    add: 'Add model',
    remove: 'Remove',
    startingQuota: 'Starting quota',
  },
  zh: {
    label: '账号折扣',
    hint: '这个账号的所有价格都乘以它：0.8 即 8 折，1 为原价。',
    modelLabel: '按模型折扣',
    modelHint: '列在这里的模型用自己的折扣，不用上面的账号折扣。',
    modelName: '模型',
    add: '添加模型',
    remove: '删除',
    startingQuota: '初始额度',
  },
} as const
