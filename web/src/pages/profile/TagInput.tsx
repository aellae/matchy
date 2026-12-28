import { useState } from 'react'
import { searchTags } from '../../api/profile'
import { Button } from '../../components/Button'
import { Field } from '../../components/Field'
import { useSuggestions } from '../../forms/useSuggestions'
import { t } from '../../i18n/t'

const maxTags = 10
const clean = (text: string) => text.trim().replace(/^#/, '').toLowerCase()

type Props = { label?: string; hint?: string; tags: string[]; onChange: (tags: string[]) => void; error?: string }

/** Tags as removable pills, with popular ones suggested while typing. */
export function TagInput({
  label = t('Interests'),
  hint = t('Up to {n}, such as #vegan or #geek. Press Enter after each one.', { n: maxTags }),
  tags,
  onChange,
  error,
}: Props) {
  const [text, setText] = useState('')
  const [problem, setProblem] = useState('')
  const suggestions = useSuggestions(text, searchTags).filter((tag) => !tags.includes(tag))

  const add = (value: string) => {
    const tag = clean(value)
    if (!tag) return
    if (!/^[\p{L}\p{N}][\p{L}\p{M}\p{N}_-]{1,29}$/u.test(tag)) {
      setProblem(t('Tags have 2 to 30 letters, numbers, dashes or underscores.'))
      return
    }
    setProblem('')
    setText('')
    if (!tags.includes(tag)) onChange([...tags, tag])
  }

  return (
    <div className="flex flex-col gap-3">
      {tags.length < maxTags ? (
        <div className="flex items-end gap-2">
          <div className="min-w-0 flex-1">
            <Field
              label={label}
              hint={hint}
              error={problem || error}
              name="newTag"
              value={text}
              maxLength={31}
              autoCapitalize="none"
              autoComplete="off"
              onChange={(event) => setText(event.target.value)}
              onKeyDown={(event) => {
                // Enter confirms a word while composing Japanese or Chinese.
                if (event.nativeEvent.isComposing) return
                if ((event.key === 'Enter' && text.trim()) || event.key === ',') {
                  event.preventDefault()
                  add(text)
                }
              }}
            />
          </div>
          {!problem && !error && (
            <Button look="quiet" onClick={() => add(text)}>
              {t('Add')}
            </Button>
          )}
        </div>
      ) : (
        <p className="text-sm text-rice-dim">{t('That’s all {n}. Remove one to add another.', { n: maxTags })}</p>
      )}
      {tags.length > 0 && (
        <ul aria-label={label === t('Interests') ? t('Your interests') : label} className="flex flex-wrap gap-2">
          {tags.map((tag) => (
            <li key={tag}>
              <button
                type="button"
                aria-label={t('Remove {tag}', { tag })}
                onClick={() => onChange(tags.filter((other) => other !== tag))}
                className="blob flex min-h-10 max-w-full cursor-pointer items-center gap-2 bg-matcha px-3 font-bold break-all text-night"
              >
                #{tag} <span aria-hidden="true">×</span>
              </button>
            </li>
          ))}
        </ul>
      )}
      {suggestions.length > 0 && tags.length < maxTags && (
        <ul aria-label={t('Suggested interests')} className="flex flex-wrap gap-2">
          {suggestions.map((tag) => (
            <li key={tag}>
              <button
                type="button"
                onClick={() => add(tag)}
                className="blob min-h-10 cursor-pointer border-2 border-rice-dim px-3 font-bold"
              >
                + #{tag}
              </button>
            </li>
          ))}
        </ul>
      )}
    </div>
  )
}
