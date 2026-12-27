import { useId, type InputHTMLAttributes } from 'react'

type Props = InputHTMLAttributes<HTMLInputElement> & { label: string; hint?: string; error?: string }

/** A labelled input. Screen readers hear the hint and the error with it. */
export function Field({ label, hint, error, ...input }: Props) {
  const id = useId()
  const described = [hint && `${id}-hint`, error && `${id}-error`].filter(Boolean).join(' ')
  return (
    <div className="flex flex-col gap-1.5">
      <label htmlFor={id} className="font-bold">
        {label}
      </label>
      {hint && (
        <p id={`${id}-hint`} className="text-sm text-rice-dim">
          {hint}
        </p>
      )}
      <input
        id={id}
        aria-invalid={error ? true : undefined}
        aria-describedby={described || undefined}
        className={`min-h-12 w-full rounded-2xl border-2 bg-night-raised px-4 text-base placeholder:text-rice-dim ${
          error ? 'border-sakura-line' : 'border-rice-dim'
        }`}
        {...input}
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
