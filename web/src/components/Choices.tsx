type Props<T extends string> = {
  legend: string
  hint?: string
  error?: string
  name: string
  /** One answer or several. */
  type: 'radio' | 'checkbox'
  options: readonly { value: T; label: string }[]
  chosen: readonly string[]
}

/** A row of pills. Underneath they are ordinary radio buttons or checkboxes. */
export function Choices<T extends string>({ legend, hint, error, name, type, options, chosen }: Props<T>) {
  return (
    <fieldset className="flex flex-col gap-2">
      <legend className="mb-1 font-bold">{legend}</legend>
      {hint && <p className="text-sm text-ink-dim">{hint}</p>}
      <div className="flex flex-wrap gap-2">
        {options.map(({ value, label }) => (
          <label
            key={value}
            className="blob flex min-h-11 cursor-pointer items-center gap-2 border-2 border-ink-dim px-4 font-bold has-checked:border-matcha-deep has-checked:bg-matcha has-checked:text-ink has-focus-visible:outline-3 has-focus-visible:outline-offset-3 has-focus-visible:outline-matcha-deep"
          >
            <input
              type={type}
              name={name}
              value={value}
              defaultChecked={chosen.includes(value)}
              required={type === 'radio'}
              className="size-4 accent-ink outline-none"
            />
            {label}
          </label>
        ))}
      </div>
      {error && <p className="font-bold text-sakura-deep">! {error}</p>}
    </fieldset>
  )
}
