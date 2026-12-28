import { language } from '../../i18n/language'

export const myZone = () => Intl.DateTimeFormat().resolvedOptions().timeZone || 'UTC'

export const zones = (...more: string[]) => [...new Set([...more, ...Intl.supportedValuesOf('timeZone')])].sort()

/** The server knows a few time zones that some browsers don't. */
function format(iso: string, zone: string, locale: string, options: Intl.DateTimeFormatOptions) {
  const date = new Date(iso)
  try {
    return new Intl.DateTimeFormat(locale, { ...options, timeZone: zone }).format(date)
  } catch {
    return `${new Intl.DateTimeFormat(locale, { ...options, timeZone: 'UTC' }).format(date)} UTC`
  }
}

/** The day and time on the clock of the place. */
export const there = (iso: string, zone: string) =>
  format(iso, zone, language, { weekday: 'long', day: 'numeric', month: 'long', year: 'numeric', hour: '2-digit', minute: '2-digit' })

/** The same as an input wants it: 2027-01-31T19:30. */
export const clock = (iso: string, zone: string) =>
  format(iso, zone, 'sv-SE', { year: 'numeric', month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit' })
    .replace(' ', 'T')
    .slice(0, 16)

export const zoneName = (zone: string) => zone.replaceAll('_', ' ')
