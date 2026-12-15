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
// Twinlo: the IPs administrators may sign in and call admin APIs from.
import { useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'

import { Textarea } from '@/components/ui/textarea'

import { SettingsPageFormActions } from '../components/settings-page-context'
import { SettingsSection } from '../components/settings-section'
import { useUpdateOption } from '../hooks/use-update-option'

const TEXT = {
  zh: {
    title: '管理员 IP 白名单',
    hint: '管理员和超级管理员只能从这些地址登录、调用后台接口。每行一个 IP 或网段（如 203.0.113.9、10.0.0.0/8），留空表示不限制。保存时会检查你当前的 IP 在名单里，避免把自己挡在外面；万一被挡，可在服务器上设置环境变量 TWINLO_ADMIN_IP_ALLOWLIST_OFF=1 后重启临时关闭。',
    save: '保存白名单',
  },
  en: {
    title: 'Admin IP allowlist',
    hint: 'Administrators may only sign in and call admin APIs from these addresses. One IP or CIDR range per line (203.0.113.9, 10.0.0.0/8); empty allows any. Saving checks that your current IP is in the list. If you are locked out, set TWINLO_ADMIN_IP_ALLOWLIST_OFF=1 on the server and restart.',
    save: 'Save allowlist',
  },
} as const

export function TwinloAdminIpSection(props: { value: string }) {
  const { i18n } = useTranslation()
  const text = TEXT[i18n.language?.toLowerCase().startsWith('zh') ? 'zh' : 'en']
  const updateOption = useUpdateOption()
  const [draft, setDraft] = useState(props.value ?? '')
  useEffect(() => setDraft(props.value ?? ''), [props.value])

  const save = async () => {
    if (draft.trim() === (props.value ?? '').trim()) return
    await updateOption.mutateAsync({
      key: 'twinlo_admin.ip_allowlist',
      value: draft.trim(),
    })
  }

  return (
    <SettingsSection title={text.title}>
      <SettingsPageFormActions
        onSave={save}
        isSaving={updateOption.isPending}
        saveLabel={text.save}
      />
      <div className='space-y-2'>
        <Textarea
          rows={5}
          className='font-mono text-sm'
          value={draft}
          placeholder={'203.0.113.9\n10.0.0.0/8'}
          onChange={(event) => setDraft(event.target.value)}
        />
        <p className='text-muted-foreground text-sm'>{text.hint}</p>
      </div>
    </SettingsSection>
  )
}
