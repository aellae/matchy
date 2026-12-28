import { useState } from 'react'
import { Field } from './Field'
import { t } from '../i18n/t'

type Props = { label: string; name?: string; hint?: string; error?: string; isNew?: boolean }

/** A password input that can show what was typed. */
export function PasswordField({ label, name = 'password', hint, error, isNew = false }: Props) {
  const [visible, setVisible] = useState(false)
  return (
    <div className="flex flex-col gap-2">
      <Field
        label={label}
        name={name}
        hint={hint}
        error={error}
        type={visible ? 'text' : 'password'}
        autoComplete={isNew ? 'new-password' : 'current-password'}
        autoCapitalize="none"
        spellCheck={false}
        required
        minLength={isNew ? 8 : undefined}
        maxLength={128}
      />
      <label className="flex min-h-8 cursor-pointer items-center gap-2 self-start text-sm text-ink-dim">
        <input
          type="checkbox"
          checked={visible}
          onChange={(event) => setVisible(event.target.checked)}
          className="size-4 accent-matcha-deep"
        />
        {t('Show password')}
      </label>
    </div>
  )
}
