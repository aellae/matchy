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
      {hint && <p className="text-sm text-rice-dim">{hint}</p>}
      <div className="flex flex-wrap gap-2">
        {options.map(({ value, label }) => (
          <label
            key={value}
            className="blob flex min-h-11 cursor-pointer items-center gap-2 border-2 border-rice-dim px-4 font-bold has-checked:border-matcha has-checked:bg-matcha has-checked:text-night has-focus-visible:outline-3 has-focus-visible:outline-offset-3 has-focus-visible:outline-matcha-line"
          >
            <input
              type={type}
              name={name}
              value={value}
              defaultChecked={chosen.includes(value)}
              required={type === 'radio'}
              className="size-4 accent-night outline-none"
            />
            {label}
          </label>
        ))}
      </div>
      {error && <p className="font-bold text-sakura-line">! {error}</p>}
    </fieldset>
  )
}
