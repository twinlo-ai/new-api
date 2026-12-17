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
// Twinlo: the endpoints the model details list.
import { twinloText } from './twinlo-card-text'
import type { PricingModel } from '../types'

export type TwinloEndpointRow = { key: string; label: string; method: string; path: string }

// The endpoints a model answers on: a task model's own routes and protocols,
// else the chat endpoints of its channel types.
export function twinloEndpointRows(
  model: PricingModel,
  endpointMap: Record<string, { path?: string; method?: string }>,
  language: string
): TwinloEndpointRow[] {
  if (model.task_endpoints?.length) {
    return model.task_endpoints.map((endpoint) => {
      const format =
        endpoint.format === 'openai_video' || endpoint.format === 'openai_image'
          ? twinloText(endpoint.format, language)
          : twinloText('native', language)
      const kind = twinloText(
        endpoint.kind === 'submit' ? 'submit' : 'query',
        language
      )
      return {
        key: `${endpoint.method} ${endpoint.path}`,
        label: `${format} · ${kind}`,
        method: endpoint.method,
        path: endpoint.path.replaceAll(/:([a-z_]+)/g, '{$1}'),
      }
    })
  }
  return (model.supported_endpoint_types ?? []).flatMap((type) => {
    const info = endpointMap[type]
    if (!info?.path) return []
    return [
      {
        key: type,
        label: type,
        method: (info.method || 'POST').toUpperCase(),
        path: info.path,
      },
    ]
  })
}

