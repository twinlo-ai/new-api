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

// Twinlo home page, laid out like the classic new-api home page: hero with
// the base URL, banner carousel, recommended models and a contact bar.
//
// The recommended models are the models on sale, read from the server, so
// listing or unlisting a model updates the home page. Contact and banners
// come from System Settings -> Home Page Content as JSON with "twinloHome": 1:
//
// {
//   "twinloHome": 1,
//   "banners": [{ "image": "https://...", "link": "https://..." }],
//   "contact": { "email": "sales@example.com" }
// }

export type HomeLang = 'en' | 'zh'

export function homeLang(language: string | undefined): HomeLang {
  return language?.toLowerCase().startsWith('zh') ? 'zh' : 'en'
}

export type HomeKind = 'video' | 'text' | 'image'

/** The order kinds of models are shown in. */
export const KIND_ORDER: HomeKind[] = ['video', 'text', 'image']

/** A model on sale, as /api/twinlo/home_models lists it. */
export interface HomeModel {
  name: string
  icon?: string
  kind: HomeKind
}

export interface TwinloHomeConfig {
  banners?: { image: string; link?: string }[]
  contact?: { email?: string }
}

/** Reads a Twinlo home config from Home Page Content, or null if it is not one. */
export function parseTwinloHomeConfig(content: string): TwinloHomeConfig | null {
  const trimmed = content.trim()
  if (!trimmed.startsWith('{')) return null
  try {
    const parsed = JSON.parse(trimmed) as { twinloHome?: unknown }
    if (parsed && parsed.twinloHome) return parsed as TwinloHomeConfig
  } catch {
    // Not JSON: an ordinary HTML or Markdown home page.
  }
  return null
}

/** Endpoints cycled after the base URL, as on the classic home page. */
export const API_ENDPOINTS = [
  '/v1/chat/completions',
  '/v1/responses',
  '/v1/messages',
  '/v1beta/models',
  '/v1/embeddings',
  '/v1/rerank',
  '/v1/images/generations',
  '/v1/audio/speech',
  '/api/v3/contents/generations/tasks',
]

export const TEXT = {
  en: {
    titleTop: 'The Unified',
    titleShine: 'LLM API Gateway',
    subtitle: 'Unified access to many models. Just replace the base URL with:',
    copied: 'Base URL copied',
    getKey: 'Get API Key',
    docs: 'Docs',
    recommended: 'Recommended Models',
    modelCount: (n: number) => (n === 1 ? '1 model' : `${n} models`),
    kinds: { video: 'Video', text: 'Text', image: 'Image' },
    standard: 'Standard',
    contactLabel: 'Contact us: ',
    emailLabel: 'Email: ',
  },
  zh: {
    titleTop: '统一的',
    titleShine: '大模型接口网关',
    subtitle: '多模型统一接入，只需将基址替换为：',
    copied: '已复制基址',
    getKey: '获取密钥',
    docs: '文档',
    recommended: '推荐模型',
    modelCount: (n: number) => `${n}个模型`,
    kinds: { video: '视频', text: '文本', image: '图像' },
    standard: '标准',
    contactLabel: '客服联系方式：',
    emailLabel: '邮箱：',
  },
} as const
