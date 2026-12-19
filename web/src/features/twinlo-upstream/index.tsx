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
// Twinlo: admin page for the upstream model and price sync.
import { useMemo, useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Search } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'

import { SectionPageLayout } from '@/components/layout'
import { Badge } from '@/components/ui/badge'
import { Input } from '@/components/ui/input'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { api } from '@/lib/api'
import { cn } from '@/lib/utils'

import { BillPanel } from './bill-panel'
import { ModelRow } from './model-row'
import { Overview } from './overview'
import { SettingsPanel } from './settings-panel'
import { PAGE_TEXT } from './text'
import { STATUS_FILTERS, type StatusFilter, type UpstreamState, lastGoodRun, statusOf } from './types'

async function fetchState(): Promise<UpstreamState> {
  const res = await api.get('/api/twinlo/upstream')
  if (!res.data?.success) throw new Error(res.data?.message || 'load failed')
  return res.data.data as UpstreamState
}

export function TwinloUpstream() {
  const { i18n } = useTranslation()
  const lang = i18n.language?.toLowerCase().startsWith('zh') ? 'zh' : 'en'
  const text = PAGE_TEXT[lang]
  const queryClient = useQueryClient()
  const { data } = useQuery({ queryKey: ['twinlo-upstream'], queryFn: fetchState })
  const [filter, setFilter] = useState<StatusFilter>('all')
  const [search, setSearch] = useState('')

  const refresh = () => queryClient.invalidateQueries({ queryKey: ['twinlo-upstream'] })
  const post = async (path: string, body?: unknown) => {
    const res = await api.post(path, body)
    if (!res.data?.success) throw new Error(res.data?.message || 'failed')
  }
  const sync = useMutation({
    mutationFn: () => post('/api/twinlo/upstream/sync'),
    onSuccess: () => toast.success(text.synced),
    onError: (error: Error) => toast.error(error.message),
    onSettled: refresh,
  })
  const setStatus = useMutation({
    mutationFn: (input: { model: string; status: string }) =>
      post('/api/twinlo/upstream/model_status', input),
    onError: (error: Error) => toast.error(error.message),
    onSettled: refresh,
  })
  const setMultiplier = useMutation({
    mutationFn: (input: { model: string; multiplier: number }) =>
      post('/api/twinlo/upstream/model_multiplier', input),
    onSuccess: () => toast.success(text.multiplierSaved),
    onError: (error: Error) => toast.error(error.message),
    onSettled: refresh,
  })

  const runs = data?.runs ?? []
  const run = lastGoodRun(runs)
  const models = useMemo(() => run?.models ?? [], [run])
  const symbol = run?.upstream_currency === 'USD' ? '$' : '¥'
  const countFor = (key: StatusFilter) =>
    key === 'all' ? models.length : models.filter((m) => statusOf(m) === key).length
  const keyword = search.trim().toLowerCase()
  const shown = models.filter(
    (m) =>
      (filter === 'all' || statusOf(m) === filter) &&
      (!keyword || m.name.toLowerCase().includes(keyword))
  )
  const busy = setStatus.isPending || setMultiplier.isPending

  return (
    <SectionPageLayout>
      <SectionPageLayout.Title>
        <span className='inline-flex items-center gap-2'>
          {text.title}
          <Badge variant='outline'>Root</Badge>
        </span>
      </SectionPageLayout.Title>
      <SectionPageLayout.Content>
        <div className='space-y-6'>
          <Overview
            state={data}
            models={models}
            symbol={symbol}
            text={text}
            syncing={sync.isPending}
            onSync={() => sync.mutate()}
          />

          <Tabs defaultValue='models' className='space-y-4'>
            <TabsList>
              <TabsTrigger value='models'>
                {text.tabModels}（{models.length}）
              </TabsTrigger>
              <TabsTrigger value='bill'>{text.tabBill}</TabsTrigger>
              <TabsTrigger value='runs'>{text.tabRuns}</TabsTrigger>
              <TabsTrigger value='settings'>{text.tabSettings}</TabsTrigger>
            </TabsList>

            <TabsContent value='models' className='space-y-3'>
              <div className='flex flex-wrap items-center gap-2'>
                {STATUS_FILTERS.map((key) => (
                  <button
                    key={key}
                    type='button'
                    onClick={() => setFilter(key)}
                    className={cn(
                      'rounded-full border px-3 py-1 text-xs transition-colors',
                      filter === key
                        ? 'bg-foreground text-background border-foreground'
                        : 'hover:bg-muted'
                    )}
                  >
                    {text.filters[key]} {countFor(key)}
                  </button>
                ))}
                <div className='relative ml-auto w-56'>
                  <Search className='text-muted-foreground absolute top-2.5 left-2.5 h-4 w-4' />
                  <Input
                    className='h-9 pl-8'
                    placeholder={text.search}
                    value={search}
                    onChange={(event) => setSearch(event.target.value)}
                  />
                </div>
              </div>
              {shown.length === 0 && (
                <p className='text-muted-foreground py-8 text-center text-sm'>{text.empty}</p>
              )}
              <div className='space-y-2'>
                {shown.map((model) => (
                  <ModelRow
                    key={model.name}
                    model={model}
                    symbol={symbol}
                    cnyRate={symbol === '¥' ? data?.usd_rate : undefined}
                    lang={lang}
                    text={text}
                    globalMultiplier={data?.price_multiplier || 1}
                    busy={busy}
                    onStatus={(status) => setStatus.mutate({ model: model.name, status })}
                    onMultiplier={(multiplier) =>
                      setMultiplier.mutate({ model: model.name, multiplier })
                    }
                  />
                ))}
              </div>
            </TabsContent>

            <TabsContent value='bill'>
              <BillPanel lang={lang} />
            </TabsContent>

            <TabsContent value='runs' className='space-y-2'>
              {runs.length === 0 && (
                <p className='text-muted-foreground py-8 text-center text-sm'>{text.noRuns}</p>
              )}
              {runs.map((item, position) => (
                <div key={`${item.time}-${String(position)}`} className='bg-card rounded-xl border p-4 text-sm'>
                  <div className='flex flex-wrap items-center gap-2'>
                    <span className='font-medium'>{new Date(item.time * 1000).toLocaleString()}</span>
                    <Badge variant='outline'>{item.trigger === 'auto' ? text.auto : text.manual}</Badge>
                    {!item.ok && <Badge variant='destructive'>{text.failed}</Badge>}
                  </div>
                  {item.error && <div className='text-destructive mt-2'>{item.error}</div>}
                  {item.changes.length ? (
                    <ul className='text-muted-foreground mt-2 list-disc space-y-0.5 pl-5'>
                      {item.changes.map((change) => (
                        <li key={change}>{change}</li>
                      ))}
                    </ul>
                  ) : (
                    <div className='text-muted-foreground mt-1'>{text.noChange}</div>
                  )}
                </div>
              ))}
            </TabsContent>

            <TabsContent value='settings'>
              <SettingsPanel state={data} run={run} symbol={symbol} lang={lang} onSaved={refresh} />
            </TabsContent>
          </Tabs>
        </div>
      </SectionPageLayout.Content>
    </SectionPageLayout>
  )
}
