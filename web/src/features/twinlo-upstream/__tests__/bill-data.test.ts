import { describe, expect, it } from 'vitest'

import { daysBetween, summarize, type BillData } from '../bill-data'

const data: BillData = {
  start_day: '2026-12-15',
  end_day: '2026-12-17',
  currency: 'CNY',
  synced_at: 0,
  error: '',
  rows: [
    { day: '2026-12-15', model: 'happywan', token: 'test', type: 2, count: 2, quota: 0, amount: 1.44 },
    { day: '2026-12-15', model: 'happywan', token: 'test', type: 6, count: 1, quota: 0, amount: 0.44 },
    { day: '2026-12-17', model: 'qwen', token: 'ip', type: 2, count: 5, quota: 0, amount: 0.5 },
    { day: '2026-12-17', model: 'qwen', token: 'ip', type: 4, count: 3, quota: 0, amount: 0 },
    { day: '2026-12-16', model: '', token: '', type: 1, count: 1, quota: 0, amount: 100 },
  ],
}

describe('upstream bill summary', () => {
  it('spends charges minus refunds, by day and model', () => {
    const s = summarize(data, '')
    expect(s.net).toBeCloseTo(1.5)
    expect(s.topup).toBe(100)
    expect(s.days).toEqual(['2026-12-15', '2026-12-16', '2026-12-17'])
    expect(s.byModel.map((g) => [g.name, g.calls, Number(g.net.toFixed(2))])).toEqual([
      ['happywan', 2, 1],
      ['qwen', 5, 0.5],
    ])
    expect(s.chart.at(0)).toEqual({ day: '2026-12-15', happywan: 1, qwen: 0 })
    expect(s.chart.at(1)).toEqual({ day: '2026-12-16', happywan: 0, qwen: 0 })
  })

  it('narrows to one key but still lists every key', () => {
    const s = summarize(data, 'ip')
    expect(s.net).toBeCloseTo(0.5)
    expect(s.byToken.map((g) => g.name)).toEqual(['test', 'ip'])
  })

  it('lists each day of a range', () => {
    expect(daysBetween('2026-11-29', '2026-12-02')).toEqual(['2026-11-29', '2026-11-30', '2026-12-01', '2026-12-02'])
  })
})
