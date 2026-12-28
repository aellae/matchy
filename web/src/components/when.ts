const full = new Intl.DateTimeFormat('en', { dateStyle: 'medium', timeStyle: 'short' })
/** A date and time, the way the reader's own clock shows it. */
export const when = (iso: string) => full.format(new Date(iso))
