import { useCallback } from 'react'
import { useLocation } from 'react-router'
import { completeSignup, getSignup } from '../../api/oauth'
import { Button } from '../../components/Button'
import { Field } from '../../components/Field'
import { Notice } from '../../components/Notice'
import { TextLink } from '../../components/TextLink'
import { useForm } from '../../forms/useForm'
import { useLoad } from '../../forms/useLoad'
import { Loading } from '../../mochi/Mochi'
import { useSession } from '../../session/session'
import { FormPage } from './FormPage'
import { BirthDateField, UsernameField } from './Register'
import { rich, t } from '../../i18n/t'

/** The rest of an account, for people who came from another site. */
export function Welcome() {
  const token = useLocation().hash.slice(1)
  const { enter } = useSession()
  const { data: known, error: lost } = useLoad(useCallback(() => getSignup(token), [token]))
  const { busy, error, fields, onSubmit } = useForm(async (values) => enter(await completeSignup({ ...values, token })))

  if (lost) {
    return (
      <FormPage title={t('Please start again')} pose="flat">
        <Notice kind="problem">{lost.message}</Notice>
        <TextLink to="/sign-in">{t('Sign in')}</TextLink>
      </FormPage>
    )
  }
  if (!known) return <Loading />
  return (
    <FormPage title={t('Almost there')} pose="wonder">
      <p>
        {rich('Your email address is {email}. Nobody else sees it.', { email: <strong className="break-all">{known.email}</strong> })}
      </p>
      {error && <Notice kind="problem">{error.message}</Notice>}
      <form onSubmit={onSubmit} className="flex flex-col gap-5">
        <UsernameField error={fields.username} />
        <div className="grid gap-5 sm:grid-cols-2">
          <Field label={t('First name')} name="firstName" defaultValue={known.firstName} error={fields.firstName} required maxLength={50} />
          <Field label={t('Last name')} name="lastName" defaultValue={known.lastName} error={fields.lastName} required maxLength={50} />
        </div>
        <BirthDateField error={fields.birthDate} />
        <Button type="submit" busy={busy}>
          {busy ? t('Joining…') : t('Join')}
        </Button>
      </form>
    </FormPage>
  )
}
