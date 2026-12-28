import { api } from './client'
import type { Gender, Place } from './profile'

/** Someone else, as lists show them. */
export type Person = {
  username: string
  firstName: string
  age: number
  gender: Gender
  place: string
  /** Whole kilometres to the middle of their area, or null when one of you has no location. */
  km: number | null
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

/** Someone on the map, at a shifted point in their area. */
export type Mapped = Person & { latitude: number; longitude: number }
export type PeopleMap = { home: { latitude: number; longitude: number }; people: Mapped[] }
export const getMap = (signal?: AbortSignal) => api<PeopleMap>('/map', { signal })

/** A whole profile of someone else. */
export type Stranger = Person & {
  lastName: string
  bio: string
  /** Empty means everyone. */
  seeks: Gender[]
  photos: string[]
  online: boolean
  lastSeen: string | null
  reported: boolean
}

export type EncounterList = 'squished-you' | 'visited-you' | 'you-squished' | 'you-visited' | 'you-blocked'
export type Encounter = Person & { at: string }

const at = (username: string, action = '') => `/people/${encodeURIComponent(username)}${action}`

/** Shows a profile without counting as a visit, for keeping an open page fresh. */
export const getPerson = (username: string, signal?: AbortSignal) => api<Stranger>(at(username), { signal })
export const visit = (username: string, signal?: AbortSignal) =>
  api<Stranger>(at(username, '/visits'), { method: 'POST', signal })
export const squish = (username: string) => api<Stranger>(at(username, '/squish'), { method: 'PUT' })
export const unsquish = (username: string) => api<Stranger>(at(username, '/squish'), { method: 'DELETE' })
export const report = (username: string) => api<Stranger>(at(username, '/report'), { method: 'PUT' })
export const block = (username: string) => api<void>(at(username, '/block'), { method: 'PUT' })
export const unblock = (username: string) => api<void>(at(username, '/block'), { method: 'DELETE' })
export const getEncounters = (list: EncounterList, signal?: AbortSignal) =>
  api<Encounter[]>(`/encounters/${list}`, { signal })
