import { useState } from 'react'
import { register, type Registration } from '../../api/accounts'
import { Button } from '../../components/Button'
import { Field } from '../../components/Field'
import { Notice } from '../../components/Notice'
import { PasswordField } from '../../components/PasswordField'
import { TextLink } from '../../components/TextLink'
import { useForm } from '../../forms/useForm'
import { CheckInbox } from './CheckInbox'
import { FormPage } from './FormPage'
import { OtherSites } from './OtherSites'
import { t } from '../../i18n/t'

export const UsernameField = ({ error }: { error?: string }) => (
  <Field
    label={t('Username')}
    name="username"
    hint={t('This is what others see. Letters, numbers, dashes and underscores.')}
    error={error}
    autoComplete="username"
    autoCapitalize="none"
    spellCheck={false}
    required
    minLength={3}
    maxLength={20}
    pattern="[A-Za-z0-9_\-]+"
    title={t('Letters, numbers, dashes and underscores')}
  />
)

export const BirthDateField = ({ error }: { error?: string }) => (
  <Field
    label={t('Date of birth')}
    name="birthDate"
    type="date"
    hint={t('Others only see your age. You must be 18 or older.')}
    error={error}
    autoComplete="bday"
    required
  />
)

export function Register() {
  const [sentTo, setSentTo] = useState('')
  const { busy, error, fields, onSubmit } = useForm(async (values) => {
    await register(values as Registration)
    setSentTo(values.email ?? '')
  })

  if (sentTo) return <CheckInbox email={sentTo} />
  return (
    <FormPage title={t('Join Matchy')} pose="curious">
      {error && <Notice kind="problem">{error.message}</Notice>}
      <form onSubmit={onSubmit} className="flex flex-col gap-5">
        <UsernameField error={fields.username} />
        <Field
          label={t('Email')}
          name="email"
          type="email"
          hint={t('Never shown to anyone.')}
          error={fields.email}
          autoComplete="email"
          required
          maxLength={254}
        />
        <div className="grid gap-5 sm:grid-cols-2">
          <Field label={t('First name')} name="firstName" error={fields.firstName} autoComplete="given-name" required maxLength={50} />
          <Field label={t('Last name')} name="lastName" error={fields.lastName} autoComplete="family-name" required maxLength={50} />
        </div>
        <BirthDateField error={fields.birthDate} />
        <PasswordField
          label={t('Password')}
          hint={t('At least 8 characters. A few words together work well; a single word doesn’t.')}
          error={fields.password}
          isNew
        />
        <Button type="submit" busy={busy}>
          {busy ? t('Joining…') : t('Join')}
        </Button>
      </form>
      <OtherSites />
      <p>
        {t('Already have an account?')} <TextLink to="/sign-in">{t('Sign in')}</TextLink>
      </p>
    </FormPage>
  )
}
