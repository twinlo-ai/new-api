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
import { useEffect, useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { Link } from '@tanstack/react-router'
import { Copy, FileText, Play } from 'lucide-react'
import { useTranslation } from 'react-i18next'

import { useCopyToClipboard } from '@/hooks/use-copy-to-clipboard'
import { useStatus } from '@/hooks/use-status'
import { api } from '@/lib/api'
import { getLobeIcon } from '@/lib/lobe-icon'
import { cn } from '@/lib/utils'

import {
  API_ENDPOINTS,
  type HomeModel,
  KIND_ORDER,
  TEXT,
  type TwinloHomeConfig,
  homeLang,
} from './content'

// The listed models, from the server: whatever is on sale shows here.
async function fetchHomeModels(): Promise<HomeModel[]> {
  const res = await api.get('/api/twinlo/home_models')
  return res.data?.success ? (res.data.data as HomeModel[]) : []
}

// Layout follows the classic new-api home page: hero with the base URL,
// banner carousel, recommended models and a contact bar.
const STYLES = `
.twinlo-shine{background:linear-gradient(90deg,currentColor 0%,currentColor 40%,rgba(255,255,255,.9) 50%,currentColor 60%,currentColor 100%);background-size:200% 100%;-webkit-background-clip:text;background-clip:text;-webkit-text-fill-color:transparent;animation:twinlo-sweep 4s linear infinite}
.dark .twinlo-shine{background-image:linear-gradient(90deg,currentColor 0%,currentColor 40%,#facc15 50%,currentColor 60%,currentColor 100%)}
@keyframes twinlo-sweep{0%{background-position:200% 0}100%{background-position:-200% 0}}
.twinlo-ball{position:absolute;width:360px;height:360px;border-radius:50%;filter:blur(120px);pointer-events:none}
.twinlo-ball-indigo{background:#6366f1;top:40px;left:50%;transform:translateX(-50%);opacity:.25}
.twinlo-ball-teal{background:#14b8a6;top:200px;left:30%;opacity:.2}
.dark .twinlo-ball-indigo{opacity:.5}
.dark .twinlo-ball-teal{opacity:.4}
@keyframes twinlo-endpoint{0%{opacity:0;transform:translateY(6px)}100%{opacity:1;transform:none}}
.twinlo-endpoint{animation:twinlo-endpoint .35s ease-out}
`

interface TwinloHomeProps {
  isAuthenticated?: boolean
  config?: TwinloHomeConfig | null
}

export function TwinloHome(props: TwinloHomeProps) {
  const { i18n } = useTranslation()
  const lang = homeLang(i18n.language)
  const text = TEXT[lang]
  const { status } = useStatus()
  const docsLink = (status?.docs_link as string | undefined) || ''
  const serverAddress =
    (status?.server_address as string | undefined) ||
    (typeof window === 'undefined' ? '' : window.location.origin)
  const { copyToClipboard } = useCopyToClipboard({ successMessage: text.copied })
  const banners = props.config?.banners?.filter((b) => b?.image) ?? []
  const { data: models = [] } = useQuery({
    queryKey: ['twinlo-home-models'],
    queryFn: fetchHomeModels,
    staleTime: 60_000,
  })
  const categories = KIND_ORDER.map((kind) => ({
    kind,
    models: models.filter((model) => model.kind === kind),
  })).filter((category) => category.models.length > 0)
  const email = props.config?.contact?.email?.trim() ?? ''

  const [endpointIndex, setEndpointIndex] = useState(0)
  useEffect(() => {
    const timer = setInterval(
      () => setEndpointIndex((i) => (i + 1) % API_ENDPOINTS.length),
      3000
    )
    return () => clearInterval(timer)
  }, [])

  return (
    <main className='w-full overflow-x-hidden'>
      <style>{STYLES}</style>

      {/* Hero */}
      <section className='relative isolate w-full overflow-hidden'>
        <div className='twinlo-ball twinlo-ball-indigo -z-10' />
        <div className='twinlo-ball twinlo-ball-teal -z-10' />
        <div className='mt-10 flex items-center justify-center px-4 pt-20 pb-10 md:pt-24'>
          <div className='mx-auto flex w-full max-w-4xl flex-col items-center text-center'>
            <h1
              className={cn(
                'text-4xl leading-tight font-bold md:text-5xl lg:text-6xl xl:text-7xl',
                lang === 'zh' && 'tracking-wide md:tracking-wider'
              )}
            >
              {text.titleTop}
              <br />
              <span className='twinlo-shine'>{text.titleShine}</span>
            </h1>
            <p className='text-foreground/80 mt-4 max-w-xl text-base md:mt-6 md:text-lg lg:text-xl'>
              {text.subtitle}
            </p>
            <div className='border-border bg-muted/60 mt-4 flex h-10 w-full max-w-md items-center rounded-full border pr-1 pl-4 text-sm md:mt-6'>
              <span className='max-w-[55%] shrink-0 truncate'>{serverAddress}</span>
              <span
                key={endpointIndex}
                className='twinlo-endpoint min-w-0 flex-1 truncate pl-1 text-right text-blue-600 dark:text-blue-400'
              >
                {API_ENDPOINTS[endpointIndex]}
              </span>
              <button
                type='button'
                aria-label={text.copied}
                onClick={() => copyToClipboard(serverAddress)}
                className='bg-muted text-foreground/70 hover:text-foreground ml-2 flex size-8 shrink-0 items-center justify-center rounded-full'
              >
                <Copy className='size-4' />
              </button>
            </div>
            <div className='mt-8 flex flex-row items-center justify-center gap-4'>
              <Link
                to={props.isAuthenticated ? '/keys' : '/sign-in'}
                className='inline-flex h-10 items-center gap-1.5 rounded-3xl bg-[rgb(0,100,250)] px-5 text-sm font-semibold text-white hover:opacity-90'
              >
                <Play className='size-4 fill-current' />
                {text.getKey}
              </Link>
              {docsLink && (
                <a
                  href={docsLink}
                  target='_blank'
                  rel='noopener noreferrer'
                  className='bg-muted inline-flex h-10 items-center gap-1.5 rounded-3xl px-5 text-sm font-semibold text-[rgb(0,100,250)] hover:opacity-90 dark:text-blue-400'
                >
                  <FileText className='size-4' />
                  {text.docs}
                </a>
              )}
            </div>
          </div>
        </div>
      </section>

      <div className='mx-auto w-full max-w-[896px] px-4 pb-16'>
        {banners.length > 0 && <Banners banners={banners} />}

        {categories.length > 0 && (
          <>
            <h2 className='mt-16 mb-8 text-center text-[28px] font-semibold md:text-[32px]'>
              {text.recommended}
            </h2>
            <div className='grid grid-cols-1 items-start gap-6 md:grid-cols-2'>
              {categories.map((category) => (
                <div
                  key={category.kind}
                  className='border-border bg-card overflow-hidden rounded-xl border'
                >
                  <div className='p-2.5'>
                    <div className='bg-muted/60 flex items-center gap-3 px-[18px] py-4'>
                      <h3 className='flex flex-1 items-center gap-2.5 text-xl font-semibold md:text-2xl'>
                        <span className='h-[22px] w-1.5 rounded-full bg-[rgb(0,100,250)]' />
                        {text.kinds[category.kind]}
                      </h3>
                      <span className='text-muted-foreground text-[13px]'>
                        {text.modelCount(category.models.length)}
                      </span>
                    </div>
                    {category.models.map((model) => (
                      <div
                        key={model.name}
                        className='border-border/60 flex items-center gap-3 border-b px-[18px] py-[19px] last:border-b-0'
                      >
                        <span className='flex size-6 shrink-0 items-center justify-center'>
                          {model.icon ? getLobeIcon(model.icon, 22) : null}
                        </span>
                        <span className='min-w-0 flex-1 truncate text-sm font-semibold'>
                          {model.name}
                        </span>
                        {/* Prices differ by account, so the home page names no discount. */}
                        <span className='text-muted-foreground shrink-0 text-sm'>
                          {text.standard}
                        </span>
                      </div>
                    ))}
                  </div>
                </div>
              ))}
            </div>
          </>
        )}

        {email && (
          <div className='border-border bg-muted/60 text-foreground/80 mt-8 rounded-2xl border px-6 py-3.5 text-center text-sm'>
            <span className='text-foreground font-semibold'>{text.contactLabel}</span>
            {text.emailLabel}
            <a href={`mailto:${email}`} className='hover:underline'>
              {email}
            </a>
          </div>
        )}
      </div>
    </main>
  )
}

function Banners(props: { banners: { image: string; link?: string }[] }) {
  const { banners } = props
  const [index, setIndex] = useState(0)
  useEffect(() => {
    if (banners.length < 2) return
    const timer = setInterval(
      () => setIndex((i) => (i + 1) % banners.length),
      5000
    )
    return () => clearInterval(timer)
  }, [banners.length])
  const banner = banners[index % banners.length]
  const image = (
    <img
      src={banner.image}
      alt=''
      className='aspect-[3.2/1] w-full rounded-2xl object-cover'
    />
  )
  return (
    <div className='relative mt-6'>
      {banner.link ? (
        <a href={banner.link} target='_blank' rel='noopener noreferrer'>
          {image}
        </a>
      ) : (
        image
      )}
      {banners.length > 1 && (
        <div className='absolute right-5 bottom-4 flex gap-1.5'>
          {banners.map((b, i) => (
            <button
              key={b.image}
              type='button'
              aria-label={`${i + 1}`}
              onClick={() => setIndex(i)}
              className={cn(
                'h-1.5 rounded-full bg-white/60',
                i === index ? 'w-5 bg-white' : 'w-1.5'
              )}
            />
          ))}
        </div>
      )}
    </div>
  )
}
