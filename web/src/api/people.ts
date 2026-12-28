import { api } from './client'
import type { Gender, Place } from './profile'

/** Someone else, as lists show them. */
export type Person = {
  username: string
  firstName: string
  age: number
  gender: Gender
  place: string
  /** Whole kilometres to the middle of their area. */
  km: number
  fame: number
  /** The profile picture, or '' without one. */
  photo: string
  tags: string[]
  common: string[]
  squished: boolean
  squishedYou: boolean
}

export type Found = { people: Person[]; total: number; near: Place | null }

export const sorts = ['best', 'distance', 'age', 'fame', 'tags'] as const

export const findPeople = (list: 'suggestions' | 'search', query: URLSearchParams, offset: number, signal?: AbortSignal) => {
  const params = new URLSearchParams(query)
  if (offset > 0) params.set('offset', String(offset))
  return api<Found>(`/${list}?${params}`, { signal })
}
