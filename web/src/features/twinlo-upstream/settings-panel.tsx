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
// Twinlo: the settings tab of the upstream sync page, in four groups.
import { type ReactNode, useEffect, useState } from 'react'
import { useMutation } from '@tanstack/react-query'
import { toast } from 'sonner'

import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Switch } from '@/components/ui/switch'
import { api } from '@/lib/api'

import type { Lang } from './price-text'
import type { UpstreamRun, UpstreamState } from './types'

const TEXT = {
  zh: {
    sync: '渠道与同步',
    syncHint: '上游的地址和密钥在这些渠道里配置，同步时从渠道读取。每个视频模型归到声明它的插件所在的渠道。',
    enabled: '自动同步',
    chatChannel: '文本模型渠道 ID',
    videoChannel: '视频模型渠道 ID（多个用逗号隔开）',
    interval: '间隔（分钟）',
    pricing: '价格换算',
    pricingHint: '我们的价格 = 上游原价 ÷ 汇率 × 系数。单个模型可以在模型列表里设自己的系数。',
    usdRate: '汇率（1 美元 = ? 元）',
    multiplier: '全局价格系数（1 = 上游原价）',
    account: '上游账号',
    accountHint: '用来读上游给我们的折扣（算成本和毛利）和余额。令牌只用于读取，保存后不再显示。',
    userId: '上游用户 ID',
    token: '上游系统访问令牌',
    tokenSet: '已填写，留空不改',
    tokenUnset: '未填写（在上游「个人设置」里生成）',
    discountRead: '折扣已读取，上游按模型分别打折',
    discountFailed: '读取失败：',
    discountUnknown: '还没读取，保存后同步一次',
    alert: '余额预警',
    alertHint: '余额低于预警线时，按超级管理员「个人设置 → 通知设置」里的方式（邮件、Webhook、钉钉等）通知，每天最多一次。0 表示不提醒。',
    alertLine: '预警线（元）',
    balanceNow: '当前余额',
    save: '保存设置',
    saved: '设置已保存',
  },
  en: {
    sync: 'Channels and sync',
    syncHint: 'Upstream address and key live in these channels; the sync reads them from there. Each video model goes to the channel whose plugin declares it.',
    enabled: 'Automatic sync',
    chatChannel: 'Chat channel ID',
    videoChannel: 'Video channel IDs (comma-separated)',
    interval: 'Interval (minutes)',
    pricing: 'Price conversion',
    pricingHint: 'Our price = upstream list price ÷ rate × multiplier. A model can take its own multiplier in the model list.',
    usdRate: 'Exchange rate (CNY per USD)',
    multiplier: 'Page-wide multiplier (1 = list price)',
    account: 'Upstream account',
    accountHint: 'Reads the discounts upstream gives us (for costs and margins) and our balance. The token is only read and never shown again.',
    userId: 'Upstream user ID',
    token: 'Upstream system access token',
    tokenSet: 'Set; leave blank to keep',
    tokenUnset: 'Not set (create it in upstream personal settings)',
    discountRead: 'Discounts read; upstream discounts each model',
    discountFailed: 'Could not read: ',
    discountUnknown: 'Not read yet; save, then sync',
    alert: 'Balance alert',
    alertHint: 'Below the line, administrators are notified the way the root user chose in Personal settings, Notifications, at most once a day. 0 turns it off.',
    alertLine: 'Alert line',
    balanceNow: 'Balance now',
    save: 'Save settings',
    saved: 'Settings saved',
  },
} as const

function Group(props: { title: string; hint: string; children: ReactNode }) {
  return (
    <section className='bg-card space-y-4 rounded-xl border p-5'>
      <div>
        <h3 className='font-semibold'>{props.title}</h3>
        <p className='text-muted-foreground mt-1 text-xs'>{props.hint}</p>
      </div>
      {props.children}
    </section>
  )
}

function Field(props: { label: string; children: ReactNode }) {
  return (
    <label className='block space-y-1.5 text-sm'>
      <span className='text-muted-foreground'>{props.label}</span>
      {props.children}
    </label>
  )
}

export function SettingsPanel(props: {
  state?: UpstreamState
  run?: UpstreamRun
  symbol: string
  lang: Lang
  onSaved: () => void
}) {
  const text = TEXT[props.lang]
  const { state, run } = props
  const [form, setForm] = useState({
    enabled: false,
    chat_channel_id: '',
    video_channel_id: '',
    interval_minutes: '',
    usd_rate: '',
    price_multiplier: '',
    upstream_user_id: '',
    access_token: '',
    balance_alert: '',
  })
  useEffect(() => {
    if (!state) return
    setForm({
      enabled: state.enabled,
      chat_channel_id: String(state.chat_channel_id || ''),
      video_channel_id: [state.video_channel_id || '', state.more_video_channel_ids || '']
        .filter(Boolean)
        .join(', '),
      interval_minutes: String(state.interval_minutes || ''),
      usd_rate: String(state.usd_rate || ''),
      price_multiplier: String(state.price_multiplier || ''),
      upstream_user_id: String(state.upstream_user_id || ''),
      access_token: '',
      balance_alert: String(state.balance_alert || ''),
    })
  }, [state])

  const save = useMutation({
    mutationFn: async () => {
      // The first video channel, then the others.
      const videoIds = form.video_channel_id
        .split(/[,，\s]+/)
        .map((id) => Number.parseInt(id, 10))
        .filter((id) => id > 0)
      const values: Record<string, string> = {
        'twinlo_upstream.enabled': String(form.enabled),
        'twinlo_upstream.chat_channel_id': form.chat_channel_id || '0',
        'twinlo_upstream.video_channel_id': String(videoIds[0] ?? 0),
        'twinlo_upstream.more_video_channel_ids': videoIds.slice(1).join(','),
        'twinlo_upstream.interval_minutes': form.interval_minutes || '60',
        'twinlo_upstream.usd_rate': form.usd_rate || '7.2',
        'twinlo_upstream.price_multiplier': form.price_multiplier || '1',
        'twinlo_upstream.upstream_user_id': form.upstream_user_id || '0',
        'twinlo_upstream.balance_alert': form.balance_alert || '0',
      }
      // The token is write-only: send it only when one was typed.
      if (form.access_token.trim()) {
        values['twinlo_upstream.access_token_secret'] = form.access_token.trim()
      }
      for (const [key, value] of Object.entries(values)) {
        const res = await api.put('/api/option/', { key, value })
        if (!res.data?.success) throw new Error(res.data?.message || key)
      }
    },
    onSuccess: () => {
      toast.success(text.saved)
      props.onSaved()
    },
    onError: (error: Error) => toast.error(error.message),
  })

  const input = (key: Exclude<keyof typeof form, 'enabled'>, type = 'text') => (
    <Input
      type={type}
      value={form[key]}
      onChange={(event) => setForm({ ...form, [key]: event.target.value })}
    />
  )

  let discountState = <span className='text-muted-foreground'>{text.discountUnknown}</span>
  if (run?.discounts_read) {
    discountState = <span className='text-emerald-600 dark:text-emerald-400'>{text.discountRead}</span>
  } else if (run?.discount_error) {
    discountState = (
      <span className='text-destructive'>
        {text.discountFailed}
        {run.discount_error}
      </span>
    )
  }

  return (
    <div className='space-y-4'>
      <div className='grid gap-4 lg:grid-cols-2'>
        <Group title={text.sync} hint={text.syncHint}>
          <label className='flex items-center gap-3 text-sm'>
            <Switch
              checked={form.enabled}
              onCheckedChange={(checked) => setForm({ ...form, enabled: Boolean(checked) })}
            />
            {text.enabled}
          </label>
          <div className='grid grid-cols-3 gap-3'>
            <Field label={text.chatChannel}>{input('chat_channel_id')}</Field>
            <Field label={text.videoChannel}>{input('video_channel_id')}</Field>
            <Field label={text.interval}>{input('interval_minutes')}</Field>
          </div>
        </Group>
        <Group title={text.pricing} hint={text.pricingHint}>
          <div className='grid grid-cols-2 gap-3'>
            <Field label={text.usdRate}>{input('usd_rate')}</Field>
            <Field label={text.multiplier}>{input('price_multiplier')}</Field>
          </div>
        </Group>
        <Group title={text.account} hint={text.accountHint}>
          <div className='grid grid-cols-3 gap-3'>
            <Field label={text.userId}>{input('upstream_user_id')}</Field>
            <div className='col-span-2'>
              <Field label={text.token}>
                <Input
                  type='password'
                  autoComplete='off'
                  value={form.access_token}
                  placeholder={state?.access_token_set ? text.tokenSet : text.tokenUnset}
                  onChange={(event) => setForm({ ...form, access_token: event.target.value })}
                />
              </Field>
            </div>
          </div>
          <div className='text-sm'>{discountState}</div>
        </Group>
        <Group title={text.alert} hint={text.alertHint}>
          <div className='grid grid-cols-2 items-end gap-3'>
            <Field label={text.alertLine}>{input('balance_alert')}</Field>
            <div className='pb-2 text-sm'>
              <span className='text-muted-foreground'>{text.balanceNow}：</span>
              <span className='font-semibold'>
                {run?.upstream_balance === undefined
                  ? '—'
                  : `${props.symbol}${run.upstream_balance.toFixed(2)}`}
              </span>
            </div>
          </div>
        </Group>
      </div>
      <Button onClick={() => save.mutate()} disabled={save.isPending}>
        {text.save}
      </Button>
    </div>
  )
}
