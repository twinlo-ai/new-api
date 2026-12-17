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
// Twinlo: wording for prices on the upstream sync page.

export type Lang = 'zh' | 'en'

export const PRICE_TEXT = {
  zh: {
    allResolutions: '全部分辨率',
    peakHours: '高峰时段',
    colon: '：',
    listSeparator: '、',
    timeZone: (zone: string) =>
      `（${zone === 'Asia/Shanghai' ? '北京时间' : zone}）`,
    dayRange: (from: string, to: string) => `${from}至${to}`,
    showRaw: '查看原始表达式',
    hideRaw: '收起原始表达式',
    rawUpstream: '上游：',
    rawOurs: '我们：',
    multiplierError: '填 0.01–100，留空跟随全局',
    followPage: (value: number) => `跟随全局 ×${value}`,
    discountValue: (ratio: number) =>
      `上游 ${Math.round(ratio * 1000) / 100} 折（×${ratio}）`,
    noDiscount: '上游折扣未知',
    cost: '成本',
    list: '原价',
    perSecond: '/秒',
    tokensPerSecond: 'token/秒',
    perSecondTitle: '每秒参考（只在后台显示）',
    perSecondNote:
      '按 16:9、每秒 24 帧估算，误差约 ±5%，实际按上游返回的 token 结算。带参考视频时，参考视频的时长也按同一单价计费。',
    margin: (percent: number) =>
      percent < 0 ? `亏本 ${-percent}%` : `毛利 ${percent}%`,
  },
  en: {
    allResolutions: 'All resolutions',
    peakHours: 'Peak hours',
    colon: ': ',
    listSeparator: ', ',
    timeZone: (zone: string) =>
      ` (${zone === 'Asia/Shanghai' ? 'Beijing time' : zone})`,
    dayRange: (from: string, to: string) => `${from}–${to}`,
    showRaw: 'Show raw expressions',
    hideRaw: 'Hide raw expressions',
    rawUpstream: 'Upstream: ',
    rawOurs: 'Ours: ',
    multiplierError: '0.01–100, blank follows the page',
    followPage: (value: number) => `Page ×${value}`,
    discountValue: (ratio: number) => `Upstream ×${ratio}`,
    noDiscount: 'Upstream discount unknown',
    cost: 'Cost',
    list: 'List',
    perSecond: '/s',
    tokensPerSecond: 'tokens/s',
    perSecondTitle: 'Per second (admin only)',
    perSecondNote:
      'Estimated at 16:9 and 24 fps, within about 5%; billing uses the tokens upstream reports. A reference video is billed for its length at the same rate.',
    margin: (percent: number) =>
      percent < 0 ? `Loss ${-percent}%` : `Margin ${percent}%`,
  },
}

const PROBLEM: Record<string, string> = {
  'the video plugin does not serve this model':
    '视频插件不认这个模型名（多半是没带日期版本号），上架了也调用不了。',
  'no chat channel is set': '还没设置文本模型渠道。',
  'upstream lists no price for this model': '上游没有给这个模型标价。',
  'upstream no longer offers this model to our token':
    '上游已经不再给我们的令牌开放这个模型。',
}

export function problemText(problem: string, lang: Lang): string {
  if (lang === 'en') return problem
  if (PROBLEM[problem]) return PROBLEM[problem]
  const prefix = 'price not converted: '
  if (problem.startsWith(prefix)) {
    const unsupported = /^upstream prices with (.+), which our billing does not support$/.exec(
      problem.slice(prefix.length)
    )
    if (unsupported) {
      return `上游用 ${unsupported[1]} 计价，我们的计费不支持这种算法，没有同步价格，也不能上架。`
    }
    return `价格换算失败：${problem.slice(prefix.length)}`
  }
  return problem
}

// Price columns charged per second of video rather than per 1M tokens.
export const PER_SECOND_COLUMNS = ['seconds', 'input_seconds', 'output_seconds']
