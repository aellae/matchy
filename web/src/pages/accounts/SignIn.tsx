import { Button } from '../../components/Button'
import { Field } from '../../components/Field'
import { Notice } from '../../components/Notice'
import { PasswordField } from '../../components/PasswordField'
import { TextLink } from '../../components/TextLink'
import { useForm } from '../../forms/useForm'
import { useSession } from '../../session/session'
import { FormPage } from './FormPage'

export function SignIn() {
  const { signIn } = useSession()
  const { busy, error, onSubmit } = useForm((values) => signIn(values.username ?? '', values.password ?? ''))
  return (
    <FormPage title="Welcome back" pose="hop">
      {error && (
        <Notice kind="problem">
          {error.message}
          {error.code === 'unconfirmed' && (
            <>
              {' '}
              <TextLink to="/resend">Send a new link</TextLink>
            </>
          )}
        </Notice>
      )}
      <form onSubmit={onSubmit} className="flex flex-col gap-5">
        <Field
          label="Username"
          name="username"
          autoComplete="username"
          autoCapitalize="none"
          spellCheck={false}
          required
          maxLength={20}
        />
        <PasswordField label="Password" />
        <Button type="submit" busy={busy}>
          {busy ? 'Signing in…' : 'Sign in'}
        </Button>
      </form>
      <p>
        <TextLink to="/forgotten">Forgot your password?</TextLink>
      </p>
      <p>
        New here? <TextLink to="/join">Join Matchy</TextLink>
      </p>
    </FormPage>
  )
}
