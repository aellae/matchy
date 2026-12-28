import { useState } from 'react'
import { savePreferences } from '../../api/profile'
import { Button } from '../../components/Button'
import { Card } from '../../components/Card'
import { Field } from '../../components/Field'
import { Notice } from '../../components/Notice'
import { useForm } from '../../forms/useForm'
import { t } from '../../i18n/t'
import type { FormCardProps } from './ProfilePage'
import { useHashFocus } from './useHashFocus'

const number = (text = '') => (text === '' ? null : Number(text))

/** Where the suggestions start from. */
export function PreferencesCard({ profile, onChange, onEdited }: FormCardProps) {
  const title = useHashFocus('preferences')
  const [saved, setSaved] = useState(false)
  const { minAge, maxAge, maxKm } = profile.preferences
  const { busy, error, fields, onSubmit } = useForm(async (values) => {
    setSaved(false)
    onChange(await savePreferences({ minAge: number(values.minAge), maxAge: number(values.maxAge), maxKm: number(values.maxKm) }))
    onEdited('preferences', false)
    setSaved(true)
  })
  const input = { type: 'number', inputMode: 'numeric' } as const
  return (
    <Card>
      <h2 ref={title} tabIndex={-1} className="self-start text-2xl">
        {t('Your preferences')}
      </h2>
      <p className="text-ink-dim">
        {t('The people we suggest start from here. Leave a field empty for no limit. Only you see this, and you can always change the filters on the page.')}
      </p>
      <form onSubmit={onSubmit} onChange={() => {
          setSaved(false)
          onEdited('preferences', true)
        }} className="flex flex-col gap-5">
        <div className="grid grid-cols-2 items-end gap-4 sm:grid-cols-3">
          <Field label={t('Youngest age')} name="minAge" {...input} min={18} max={120} defaultValue={minAge ?? ''} error={fields.minAge} />
          <Field label={t('Oldest age')} name="maxAge" {...input} min={18} max={120} defaultValue={maxAge ?? ''} error={fields.maxAge} />
          <Field label={t('Distance, in km')} name="maxKm" {...input} min={1} max={20000} defaultValue={maxKm ?? ''} error={fields.maxKm} />
        </div>
        {error && <Notice kind="problem">{error.message}</Notice>}
        {saved && <Notice kind="good">{t('Your preferences are saved.')}</Notice>}
        <Button type="submit" look="quiet" busy={busy} className="self-start">
          {t('Save preferences')}
        </Button>
      </form>
    </Card>
  )
}
