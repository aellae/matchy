import { useState } from 'react'
import { forgotPassword, resendConfirmation } from '../../api/accounts'
import { Button } from '../../components/Button'
import { Field } from '../../components/Field'
import { Notice } from '../../components/Notice'
import { TextLink } from '../../components/TextLink'
import { useForm } from '../../forms/useForm'
import { FormPage } from './FormPage'
import { t } from '../../i18n/t'

type Props = { title: string; intro: string; done: string; send: (email: string) => Promise<void> }

function AskForEmail({ title, intro, done, send }: Props) {
  const [sent, setSent] = useState(false)
  const { busy, error, fields, onSubmit } = useForm(async (values) => {
    await send(values.email ?? '')
    setSent(true)
  })
  return (
    <FormPage title={title} pose={sent ? 'starry' : 'peek'}>
      {sent ? (
        <Notice kind="good">{done}</Notice>
      ) : (
        <>
          <p>{intro}</p>
          {error && <Notice kind="problem">{error.message}</Notice>}
          <form onSubmit={onSubmit} className="flex flex-col gap-5">
            <Field label={t('Email')} name="email" type="email" error={fields.email} autoComplete="email" required maxLength={254} />
            <Button type="submit" busy={busy}>
              {t('Send the link')}
            </Button>
          </form>
        </>
      )}
      <p>
        <TextLink to="/sign-in">{t('Back to sign in')}</TextLink>
      </p>
    </FormPage>
  )
}

export const Forgotten = () => (
  <AskForEmail
    key="forgotten"
    title={t('Forgot your password?')}
    intro={t('Tell us your email address and we’ll send you a link to choose a new one.')}
    done={t('If this address has an account, a link is on its way. It works for one hour.')}
    send={forgotPassword}
  />
)

export const Resend = () => (
  <AskForEmail
    key="resend"
    title={t('Get a new link')}
    intro={t('Tell us the email address you joined with and we’ll send the confirmation link again.')}
    done={t('If this address is waiting for confirmation, a new link is on its way.')}
    send={resendConfirmation}
  />
)
