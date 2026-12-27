import { useState } from 'react'
import { useLocation } from 'react-router'
import { confirmEmail, confirmNewEmail, resetPassword } from '../../api/accounts'
import { Button, ButtonLink } from '../../components/Button'
import { Notice } from '../../components/Notice'
import { PasswordField } from '../../components/PasswordField'
import { TextLink } from '../../components/TextLink'
import { useForm } from '../../forms/useForm'
import { FormPage } from './FormPage'

/**
 * The token follows the # of the address. Browsers never send that part to a
 * server, so it can't end up in a log.
 */
const useToken = () => useLocation().hash.slice(1)

const Incomplete = ({ retry }: { retry: string }) => (
  <FormPage title="This link is incomplete" pose="flat">
    <p>Part of the address is missing. Open the link in the email again, or copy all of it.</p>
    <p>
      <TextLink to={retry}>Get a new link</TextLink>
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
      <FormPage title="You’re in!" pose="starry">
        <Notice kind="good">Your email address is confirmed.</Notice>
        <ButtonLink to="/sign-in">Sign in</ButtonLink>
      </FormPage>
    )
  }
  if (!token) return <Incomplete retry="/resend" />
  return (
    <FormPage title="Confirm your email" pose="wonder">
      <p>One click and your account is ready.</p>
      {error && (
        <Notice kind="problem">
          {error.message} {error.status === 404 && <TextLink to="/resend">Get a new link</TextLink>}
        </Notice>
      )}
      <form onSubmit={onSubmit} className="flex flex-col">
        <Button type="submit" busy={busy}>
          Confirm my address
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
    <FormPage title="Your new email" pose={done ? 'starry' : 'wonder'}>
      {error && <Notice kind="problem">{error.message}</Notice>}
      {done ? (
        <>
          <Notice kind="good">Matchy now uses your new address.</Notice>
          <ButtonLink to="/profile">Go to my profile</ButtonLink>
        </>
      ) : (
        <form onSubmit={onSubmit} className="flex flex-col">
          <Button type="submit" busy={busy}>
            Use this address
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
      <FormPage title="All set" pose="starry">
        <Notice kind="good">Your password is changed, and you are signed out everywhere.</Notice>
        <ButtonLink to="/sign-in">Sign in</ButtonLink>
      </FormPage>
    )
  }
  if (!token) return <Incomplete retry="/forgotten" />
  return (
    <FormPage title="Choose a new password" pose="curious">
      {error && (
        <Notice kind="problem">
          {error.message} {error.status === 404 && <TextLink to="/forgotten">Get a new link</TextLink>}
        </Notice>
      )}
      <form onSubmit={onSubmit} className="flex flex-col gap-5">
        <PasswordField
          label="New password"
          hint="At least 8 characters. A few words together work well; a single word doesn’t."
          error={fields.password}
          isNew
        />
        <Button type="submit" busy={busy}>
          Change password
        </Button>
      </form>
    </FormPage>
  )
}
