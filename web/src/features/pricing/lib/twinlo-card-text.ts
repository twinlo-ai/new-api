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
// Twinlo: words of the model square's cards and detail sections, one price
// per line as the older model square named them.

const TEXT = {
  inputPrice: { zh: '输入价格', en: 'Input price' },
  outputPrice: { zh: '补全价格', en: 'Completion price' },
  cacheReadPrice: { zh: '缓存读取价格', en: 'Cache read price' },
  cacheCreatePrice: { zh: '缓存写入价格', en: 'Cache write price' },
  requestPrice: { zh: '模型价格', en: 'Model price' },
  tiers: { zh: '{{n}} 档', en: '{{n}} tiers' },
  timePricing: { zh: '分时段计价', en: 'Time-of-day pricing' },
  example: { zh: '例：', en: 'E.g. ' },
  basicInfo: { zh: '基本信息', en: 'Basic information' },
  basicInfoHint: { zh: '模型的描述和计费方式', en: 'What the model is and how it bills' },
  noDescription: { zh: '暂无描述', en: 'No description' },
  endpoints: { zh: 'API 端点', en: 'API endpoints' },
  endpointsHint: { zh: '这个模型可以调用的接口', en: 'Where to call this model' },
  pricing: { zh: '价格', en: 'Pricing' },
  pricingHint: { zh: '按用量计费，以下为标准价', en: 'Billed by usage; standard prices' },
  dynamicHint: { zh: '按档位和条件计费', en: 'Priced by tier and conditions' },
  groupPricing: { zh: '分组价格', en: 'Pricing by group' },
  groupPricingHint: { zh: '不同分组的价格', en: 'Prices of each group' },
  submit: { zh: '提交任务', en: 'Submit a task' },
  query: { zh: '查询任务', en: 'Query a task' },
  native: { zh: '原生格式', en: 'Native format' },
  openai_video: { zh: 'OpenAI 视频格式', en: 'OpenAI video format' },
  openai_image: { zh: 'OpenAI 图片格式', en: 'OpenAI image format' },
  codeSamples: { zh: '调用示例', en: 'Code samples' },
} as const

export type TwinloTextKey = keyof typeof TEXT

export function twinloText(
  key: TwinloTextKey,
  language: string | undefined,
  values?: Record<string, string | number>
): string {
  const names = TEXT[key]
  let text: string = language?.toLowerCase().startsWith('zh')
    ? names.zh
    : names.en
  for (const [name, value] of Object.entries(values ?? {})) {
    text = text.replace(`{{${name}}}`, String(value))
  }
  return text
}

const TOKEN_PRICE_FIELDS = new Set([
  'inputPrice',
  'outputPrice',
  'cacheReadPrice',
  'cacheCreatePrice',
])

// The card's long name of a token price variable, empty when it has none.
export function twinloTokenPriceLabel(
  field: string,
  language: string | undefined
): string {
  if (TOKEN_PRICE_FIELDS.has(field)) {
    return twinloText(field as TwinloTextKey, language)
  }
  return ''
}
