import { useState } from 'react'
import { askNewEmail, saveNames } from '../../api/profile'
import { Button } from '../../components/Button'
import { Card } from '../../components/Card'
import { Field } from '../../components/Field'
import { Notice } from '../../components/Notice'
import { PasswordField } from '../../components/PasswordField'
import { useForm } from '../../forms/useForm'
import type { FormCardProps } from './ProfilePage'
import { rich, t } from '../../i18n/t'

export function AccountCard(props: FormCardProps) {
  return (
    <Card>
      <h2 className="text-2xl">{t('Your account')}</h2>
      <Names {...props} />
      <hr className="border-t-2 border-cream-high" />
      <Email current={props.profile.email} />
    </Card>
  )
}

function Names({ profile, onChange, onEdited }: FormCardProps) {
  const [saved, setSaved] = useState(false)
  const { busy, error, fields, onSubmit } = useForm(async (values) => {
    setSaved(false)
    onChange(await saveNames(values.firstName ?? '', values.lastName ?? ''))
    onEdited('names', false)
    setSaved(true)
  })
  return (
    <form onSubmit={onSubmit} onChange={() => onEdited('names', true)} className="flex flex-col gap-5">
      <div className="grid gap-5 sm:grid-cols-2">
        <Field
          label={t('First name')}
          name="firstName"
          defaultValue={profile.firstName}
          error={fields.firstName}
          autoComplete="given-name"
          required
          maxLength={50}
        />
        <Field
          label={t('Last name')}
          name="lastName"
          defaultValue={profile.lastName}
          error={fields.lastName}
          autoComplete="family-name"
          required
          maxLength={50}
        />
      </div>
      {error && <Notice kind="problem">{error.message}</Notice>}
      {saved && <Notice kind="good">{t('Your name is saved.')}</Notice>}
      <Button type="submit" look="quiet" busy={busy} className="self-start">
        {t('Save name')}
      </Button>
    </form>
  )
}

function Email({ current }: { current: string }) {
  const [sentTo, setSentTo] = useState('')
  const { busy, error, fields, onSubmit } = useForm(async (values) => {
    setSentTo('')
    await askNewEmail(values.email ?? '', values.password ?? '')
    setSentTo(values.email ?? '')
  })
  return (
    <form onSubmit={onSubmit} className="flex flex-col gap-5">
      <p>
        {rich('Your email address is {email}. Only you can see it.', { email: <strong className="break-all">{current}</strong> })}
      </p>
      <Field label={t('New email')} name="email" type="email" error={fields.email} autoComplete="email" required maxLength={254} />
      <PasswordField label={t('Your password')} error={fields.password} />
      {error && <Notice kind="problem">{error.message}</Notice>}
      {sentTo && (
        <Notice kind="good">
          {rich('We sent a link to {email}. Your address changes once you open it.', { email: <span className="break-all">{sentTo}</span> })}
        </Notice>
      )}
      <Button type="submit" look="quiet" busy={busy} className="self-start">
        {t('Change email')}
      </Button>
    </form>
  )
}
