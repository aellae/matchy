import type { Found } from '../../api/people'
import type { Preferences } from '../../api/profile'

/** What a list looked like when it was left. */
export type Remembered = { found: Found; preferences: Preferences; open: boolean; y: number }

const max = 10
/** In memory only: a reloaded page starts fresh, and nothing about others stays in the browser. */
const lists = new Map<string, Remembered>()

export const recall = (id: string) => lists.get(id)

export function remember(id: string, change: Remembered) {
  lists.delete(id)
  lists.set(id, change)
  // A Map keeps its order, so the first one is the oldest.
  if (lists.size > max) lists.delete(lists.keys().next().value!)
}

/** Changes a part of a list that is already known. */
export function amend(id: string, change: Partial<Remembered>) {
  const known = lists.get(id)
  if (known) Object.assign(known, change)
}
