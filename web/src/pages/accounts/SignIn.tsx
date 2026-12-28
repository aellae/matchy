import { useSearchParams } from 'react-router'
import { oauthProblem } from '../../api/oauth'
import { Button } from '../../components/Button'
import { Field } from '../../components/Field'
import { Notice } from '../../components/Notice'
import { PasswordField } from '../../components/PasswordField'
import { TextLink } from '../../components/TextLink'
import { useForm } from '../../forms/useForm'
import { useSession } from '../../session/session'
import { FormPage } from './FormPage'
import { OtherSites } from './OtherSites'
import { t } from '../../i18n/t'

export function SignIn() {
  const [query] = useSearchParams()
  const returned = oauthProblem(query.get('problem'))
  const { signIn } = useSession()
  const { busy, error, onSubmit } = useForm((values) => signIn(values.username ?? '', values.password ?? ''))
  return (
    <FormPage title={t('Welcome back')} pose="hop">
      {returned && !error && <Notice kind="problem">{returned}</Notice>}
      {error && (
        <Notice kind="problem">
          {error.message}
          {error.code === 'unconfirmed' && (
            <>
              {' '}
              <TextLink to="/resend">{t('Send a new link')}</TextLink>
            </>
          )}
        </Notice>
      )}
      <form onSubmit={onSubmit} className="flex flex-col gap-5">
        <Field
          label={t('Username')}
          name="username"
          autoComplete="username"
          autoCapitalize="none"
          spellCheck={false}
          required
          maxLength={20}
        />
        <PasswordField label={t('Password')} />
        <Button type="submit" busy={busy}>
          {busy ? t('Signing in…') : t('Sign in')}
        </Button>
      </form>
      <OtherSites />
      <p>
        <TextLink to="/forgotten">{t('Forgot your password?')}</TextLink>
      </p>
      <p>
        {t('New here?')} <TextLink to="/join">{t('Join Matchy')}</TextLink>
      </p>
    </FormPage>
  )
}
