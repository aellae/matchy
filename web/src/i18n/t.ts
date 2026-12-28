import { Fragment, createElement, type ReactNode } from 'react'
import { italian } from './italian'
import { language, type Language } from './language'

/** The English text itself is the key. One without a translation doesn't compile. */
export type Text = keyof typeof italian
type Values = Record<string, string | number>

const find = (text: Text, to: Language): string => (to === 'it' ? italian[text] : text)

/** A text in another language. {name} is replaced with the value called name. */
export const translate = (to: Language, text: Text, values: Values = {}) =>
  find(text, to).replace(/\{(\w+)\}/g, (hole, name: string) => String(values[name] ?? hole))

/** A text in the language of the page. */
export const t = (text: Text, values?: Values) => translate(language, text, values)

/** The same for texts with something more than words inside, such as a link. */
export const rich = (text: Text, parts: Record<string, ReactNode>): ReactNode =>
  find(text, language)
    .split(/\{(\w+)\}/)
    // Every second piece is a name.
    .map((piece, index) => createElement(Fragment, { key: index }, index % 2 ? parts[piece] : piece))
