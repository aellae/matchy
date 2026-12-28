import { useState } from 'react'
import { useLocation } from 'react-router'
import { confirmEmail, confirmNewEmail, resetPassword } from '../../api/accounts'
import { Button, ButtonLink } from '../../components/Button'
import { Notice } from '../../components/Notice'
import { PasswordField } from '../../components/PasswordField'
import { TextLink } from '../../components/TextLink'
import { useForm } from '../../forms/useForm'
import { FormPage } from './FormPage'
import { t } from '../../i18n/t'

/**
 * The token follows the # of the address. Browsers never send that part to a
 * server, so it can't end up in a log.
 */
const useToken = () => useLocation().hash.slice(1)

const Incomplete = ({ retry }: { retry: string }) => (
  <FormPage title={t('This link is incomplete')} pose="flat">
    <p>{t('Part of the address is missing. Open the link in the email again, or copy all of it.')}</p>
    <p>
      <TextLink to={retry}>{t('Get a new link')}</TextLink>
    </p>
  </FormPage>
)

/** Waits for a click, because some mail programs open every link by themselves. */
export function Confirm() {
  const token = useToken()
  const [done, setDone] = useState(false)
  const { busy, error, onSubmit } = useForm(async () => {
    await confirmEmail(token)
    setDone(true)
  })

  if (done) {
    return (
      <FormPage title={t('You’re in!')} pose="starry">
        <Notice kind="good">{t('Your email address is confirmed.')}</Notice>
        <ButtonLink to="/sign-in">{t('Sign in')}</ButtonLink>
      </FormPage>
    )
  }
  if (!token) return <Incomplete retry="/resend" />
  return (
    <FormPage title={t('Confirm your email')} pose="wonder">
      <p>{t('One click and your account is ready.')}</p>
      {error && (
        <Notice kind="problem">
          {error.message} {error.status === 404 && <TextLink to="/resend">{t('Get a new link')}</TextLink>}
        </Notice>
      )}
      <form onSubmit={onSubmit} className="flex flex-col">
        <Button type="submit" busy={busy}>
          {t('Confirm my address')}
        </Button>
      </form>
    </FormPage>
  )
}

export function ConfirmNewEmail() {
  const token = useToken()
  const [done, setDone] = useState(false)
  const { busy, error, onSubmit } = useForm(async () => {
    await confirmNewEmail(token)
    setDone(true)
  })

  if (!token && !done) return <Incomplete retry="/profile" />
  return (
    <FormPage title={t('Your new email')} pose={done ? 'starry' : 'wonder'}>
      {error && <Notice kind="problem">{error.message}</Notice>}
      {done ? (
        <>
          <Notice kind="good">{t('Matchy now uses your new address.')}</Notice>
          <ButtonLink to="/profile">{t('Go to my profile')}</ButtonLink>
        </>
      ) : (
        <form onSubmit={onSubmit} className="flex flex-col">
          <Button type="submit" busy={busy}>
            {t('Use this address')}
          </Button>
        </form>
      )}
    </FormPage>
  )
}

export function Reset() {
  const token = useToken()
  const [done, setDone] = useState(false)
  const { busy, error, fields, onSubmit } = useForm(async (values) => {
    await resetPassword(token, values.password ?? '')
    setDone(true)
  })

  if (done) {
    return (
      <FormPage title={t('All set')} pose="starry">
        <Notice kind="good">{t('Your password is changed, and you are signed out everywhere.')}</Notice>
        <ButtonLink to="/sign-in">{t('Sign in')}</ButtonLink>
      </FormPage>
    )
  }
  if (!token) return <Incomplete retry="/forgotten" />
  return (
    <FormPage title={t('Choose a new password')} pose="curious">
      {error && (
        <Notice kind="problem">
          {error.message} {error.status === 404 && <TextLink to="/forgotten">{t('Get a new link')}</TextLink>}
        </Notice>
      )}
      <form onSubmit={onSubmit} className="flex flex-col gap-5">
        <PasswordField
          label={t('New password')}
          hint={t('At least 8 characters. A few words together work well; a single word doesn’t.')}
          error={fields.password}
          isNew
        />
        <Button type="submit" busy={busy}>
          {t('Change password')}
        </Button>
      </form>
    </FormPage>
  )
}
