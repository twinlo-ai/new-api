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
// Twinlo: per-model discounts of an account, as rows of model and discount.
import { useQuery } from '@tanstack/react-query'
import { Plus, Trash2 } from 'lucide-react'
import { type Control, useFieldArray } from 'react-hook-form'
import { useTranslation } from 'react-i18next'

import { Button } from '@/components/ui/button'
import { FormDescription, FormItem, FormLabel } from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import { api } from '@/lib/api'

import { DISCOUNT_TEXT, discountLabel, isZh } from '../lib/twinlo-discount'
import type { UserFormValues } from '../lib/user-form'

// The models on sale, to suggest names.
async function fetchModelNames(): Promise<string[]> {
  const res = await api.get('/api/twinlo/home_models')
  const models = (res.data?.data ?? []) as { name: string }[]
  return models.map((model) => model.name)
}

export function TwinloModelDiscounts(props: { control: Control<UserFormValues> }) {
  const { i18n } = useTranslation()
  const text = DISCOUNT_TEXT[isZh(i18n.language) ? 'zh' : 'en']
  const { fields, append, remove, update } = useFieldArray({
    control: props.control,
    name: 'model_discounts',
  })
  const { data: names = [] } = useQuery({
    queryKey: ['twinlo-model-names'],
    queryFn: fetchModelNames,
    staleTime: 60_000,
  })

  return (
    <FormItem>
      <FormLabel>{text.modelLabel}</FormLabel>
      <datalist id='twinlo-model-names'>
        {names.map((name) => (
          <option key={name} value={name} />
        ))}
      </datalist>
      <div className='space-y-2'>
        {fields.map((row, index) => (
          <div key={row.id} className='flex items-center gap-2'>
            <Input
              list='twinlo-model-names'
              placeholder={text.modelName}
              value={row.model}
              onChange={(event) =>
                update(index, { ...row, model: event.target.value })
              }
              className='min-w-0 flex-1 font-mono text-xs'
            />
            <Input
              type='number'
              step='0.01'
              min={0.01}
              max={10}
              value={row.discount}
              onChange={(event) =>
                update(index, { ...row, discount: Number(event.target.value) })
              }
              className='w-20'
            />
            <span className='text-muted-foreground w-16 shrink-0 text-xs'>
              {discountLabel(row.discount, i18n.language)}
            </span>
            <Button
              type='button'
              variant='ghost'
              size='icon'
              aria-label={text.remove}
              onClick={() => remove(index)}
            >
              <Trash2 className='h-4 w-4' />
            </Button>
          </div>
        ))}
        <Button
          type='button'
          variant='outline'
          size='sm'
          onClick={() => append({ model: '', discount: 1 })}
        >
          <Plus className='mr-1 h-4 w-4' />
          {text.add}
        </Button>
      </div>
      <FormDescription>{text.modelHint}</FormDescription>
    </FormItem>
  )
}
