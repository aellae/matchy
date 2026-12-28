import { useState } from 'react'
import { resendConfirmation } from '../../api/accounts'
import { Button } from '../../components/Button'
import { Notice } from '../../components/Notice'
import { useForm } from '../../forms/useForm'
import { FormPage } from './FormPage'
import { rich, t } from '../../i18n/t'

export function CheckInbox({ email }: { email: string }) {
  const [again, setAgain] = useState(false)
  const { busy, error, onSubmit } = useForm(async () => {
    setAgain(false)
    await resendConfirmation(email)
    setAgain(true)
  })
  return (
    <FormPage title={t('Check your inbox')} pose="starry">
      <p>
        {rich('We sent an email to {email}. Open the link inside to confirm your address.', { email: <strong className="break-all">{email}</strong> })}
      </p>
      {error && <Notice kind="problem">{error.message}</Notice>}
      {again && <Notice kind="good">{t('If this address is waiting for confirmation, a new link is on its way.')}</Notice>}
      <form onSubmit={onSubmit}>
        <Button type="submit" look="quiet" busy={busy}>
          {t('Send it again')}
        </Button>
      </form>
    </FormPage>
  )
}
