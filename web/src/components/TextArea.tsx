import { useId, useState } from 'react'
import { t } from '../i18n/t'

type Props = { label: string; name: string; hint?: string; error?: string; defaultValue: string; maxLength: number }

export function TextArea({ label, name, hint, error, defaultValue, maxLength }: Props) {
  const id = useId()
  const [length, setLength] = useState(defaultValue.length)
  return (
    <div className="flex flex-col gap-1.5">
      <label htmlFor={id} className="font-bold">
        {label}
      </label>
      <p id={`${id}-hint`} className="text-sm text-rice-dim">
        {hint} {t('{length} of {max} characters.', { length, max: maxLength })}
      </p>
      <textarea
        id={id}
        name={name}
        defaultValue={defaultValue}
        maxLength={maxLength}
        rows={5}
        required
        aria-invalid={error ? true : undefined}
        aria-describedby={`${id}-hint${error ? ` ${id}-error` : ''}`}
        onChange={(event) => setLength(event.target.value.length)}
        className={`w-full rounded-2xl border-2 bg-night-raised px-4 py-3 text-base ${error ? 'border-sakura-line' : 'border-rice-dim'}`}
      />
      {error && (
        <p id={`${id}-error`} className="font-bold text-sakura-line">
          <span aria-hidden="true">! </span>
          {error}
        </p>
      )}
    </div>
  )
}
