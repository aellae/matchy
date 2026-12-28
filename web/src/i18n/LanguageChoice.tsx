import { chooseLanguage, language, languages, type Language } from './language'
import { t } from './t'

/** Each language is named in itself, for whoever can't read the current one. */
export const LanguageChoice = () => (
  <nav aria-label={t('Language')} className="flex gap-4">
    {(Object.keys(languages) as Language[]).map((code) => (
      <button
        key={code}
        type="button"
        lang={code}
        aria-pressed={code === language}
        onClick={() => code !== language && chooseLanguage(code)}
        className="min-h-11 cursor-pointer font-bold underline-offset-4 aria-pressed:text-matcha-deep aria-pressed:underline"
      >
        {languages[code]}
      </button>
    ))}
  </nav>
)
