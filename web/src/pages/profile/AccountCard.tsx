import { useState } from 'react'
import { askNewEmail, saveNames } from '../../api/profile'
import { Button } from '../../components/Button'
import { Card } from '../../components/Card'
import { Field } from '../../components/Field'
import { Notice } from '../../components/Notice'
import { PasswordField } from '../../components/PasswordField'
import { useForm } from '../../forms/useForm'
import type { CardProps } from './ProfilePage'

export function AccountCard(props: CardProps) {
  return (
    <Card>
      <h2 className="text-2xl">Your account</h2>
      <Names {...props} />
      <hr className="border-t-2 border-night-high" />
      <Email current={props.profile.email} />
    </Card>
  )
}

function Names({ profile, onChange }: CardProps) {
  const [saved, setSaved] = useState(false)
  const { busy, error, fields, onSubmit } = useForm(async (values) => {
    setSaved(false)
    onChange(await saveNames(values.firstName ?? '', values.lastName ?? ''))
    setSaved(true)
  })
  return (
    <form onSubmit={onSubmit} className="flex flex-col gap-5">
      <div className="grid gap-5 sm:grid-cols-2">
        <Field
          label="First name"
          name="firstName"
          defaultValue={profile.firstName}
          error={fields.firstName}
          autoComplete="given-name"
          required
          maxLength={50}
        />
        <Field
          label="Last name"
          name="lastName"
          defaultValue={profile.lastName}
          error={fields.lastName}
          autoComplete="family-name"
          required
          maxLength={50}
        />
      </div>
      {error && <Notice kind="problem">{error.message}</Notice>}
      {saved && <Notice kind="good">Your name is saved.</Notice>}
      <Button type="submit" look="quiet" busy={busy} className="self-start">
        Save name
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
        Your email address is <strong className="break-all">{current}</strong>. Only you can see it.
      </p>
      <Field label="New email" name="email" type="email" error={fields.email} autoComplete="email" required maxLength={254} />
      <PasswordField label="Your password" error={fields.password} />
      {error && <Notice kind="problem">{error.message}</Notice>}
      {sentTo && (
        <Notice kind="good">
          We sent a link to <span className="break-all">{sentTo}</span>. Your address changes once you open it.
        </Notice>
      )}
      <Button type="submit" look="quiet" busy={busy} className="self-start">
        Change email
      </Button>
    </form>
  )
}
