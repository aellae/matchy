import { useState } from 'react'
import { resendConfirmation } from '../../api/accounts'
import { Button } from '../../components/Button'
import { Notice } from '../../components/Notice'
import { useForm } from '../../forms/useForm'
import { FormPage } from './FormPage'

export function CheckInbox({ email }: { email: string }) {
  const [again, setAgain] = useState(false)
  const { busy, error, onSubmit } = useForm(async () => {
    setAgain(false)
    await resendConfirmation(email)
    setAgain(true)
  })
  return (
    <FormPage title="Check your inbox" pose="starry">
      <p>
        We sent an email to <strong className="break-all">{email}</strong>. Open the link inside to confirm your address.
      </p>
      {error && <Notice kind="problem">{error.message}</Notice>}
      {again && <Notice kind="good">If this address is waiting for confirmation, a new link is on its way.</Notice>}
      <form onSubmit={onSubmit}>
        <Button type="submit" look="quiet" busy={busy}>
          Send it again
        </Button>
      </form>
    </FormPage>
  )
}
