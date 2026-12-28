import type { Preferences } from '../../api/profile'

/** The two ages belong together: half from here and half from there could exclude everyone. */
const groups = [['minAge', 'maxAge'], ['maxKm']] as const

/**
 * What to ask the server for: the address, completed with the saved preferences.
 * The address always wins. An empty value in it, as in ?maxKm=, means no limit.
 */
export function withPreferences(query: URLSearchParams, preferences: Preferences): URLSearchParams {
  const all = new URLSearchParams(query)
  for (const group of groups) {
    if (group.some((name) => query.has(name))) continue
    for (const name of group) if (preferences[name] !== null) all.set(name, String(preferences[name]))
  }
  return all
}

export const none: Preferences = { minAge: null, maxAge: null, maxKm: null }
export const hasAny = (preferences: Preferences) => Object.values(preferences).some((limit) => limit !== null)
