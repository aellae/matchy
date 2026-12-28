export const languages = { en: 'English', it: 'Italiano' } as const
export type Language = keyof typeof languages

const cookie = 'matchy_language'
const known = (code = ''): code is Language => Object.hasOwn(languages, code)

/** The chosen language, or else the first one of the browser that we speak. The server follows the same steps. */
export function pickLanguage(cookies: string, preferred: readonly string[]): Language {
  const chosen = new RegExp(`(?:^|; )${cookie}=(\\w+)`).exec(cookies)?.[1]
  if (known(chosen)) return chosen
  return preferred.map((tag) => tag.split('-')[0]!.toLowerCase()).find(known) ?? 'en'
}

/** Stays the same until the page loads again, so texts can be plain constants. */
export const language = pickLanguage(document.cookie, navigator.languages)

/** Remembers a language and loads the page again in it. The cookie also tells the server, for errors and emails. */
export function chooseLanguage(next: Language) {
  const secure = location.protocol === 'https:' ? '; Secure' : ''
  document.cookie = `${cookie}=${next}; Path=/; Max-Age=31536000; SameSite=Lax${secure}`
  location.reload()
}
