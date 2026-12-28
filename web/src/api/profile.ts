import { api } from './client'

export const genders = ['woman', 'man', 'non-binary'] as const
export type Gender = (typeof genders)[number]
export type Place = { id: number; label: string }
export type Missing = 'gender' | 'bio' | 'tags' | 'location'

/** Your own profile, with private parts such as your email address. */
export type OwnProfile = {
  username: string
  firstName: string
  lastName: string
  email: string
  age: number
  gender: Gender | ''
  /** Empty means everyone. */
  seeks: Gender[]
  bio: string
  tags: string[]
  preferences: Preferences
  location: { place: Place; gps: boolean } | null
  /** Whether others can find you on the map. */
  onMap: boolean
  /** The profile picture comes first. */
  photos: string[]
  /** From 0 to 100. Everyone can see it. */
  fame: number
  missing: Missing[]
}

/** Where your suggestions start from. null means no limit. Only you see them. */
export type Preferences = { minAge: number | null; maxAge: number | null; maxKm: number | null }

export type Details = { gender: string; seeks: string[]; bio: string; tags: string[] }

const change = (method: 'PUT' | 'POST' | 'DELETE', path: string, body?: unknown) =>
  api<OwnProfile>(`/profile${path}`, { method, body })

export const getProfile = (signal?: AbortSignal) => api<OwnProfile>('/profile', { signal })
export const saveDetails = (details: Details) => change('PUT', '', details)
export const savePreferences = (preferences: Preferences) => change('PUT', '/preferences', preferences)
export const saveNames = (firstName: string, lastName: string) => change('PUT', '/name', { firstName, lastName })
export const askNewEmail = (email: string, password: string) =>
  api<void>('/profile/email', { method: 'POST', body: { email, password } })

export const setPlace = (placeId: number) => change('PUT', '/location', { placeId })
export const setPosition = (latitude: number, longitude: number) =>
  change('PUT', '/location', { latitude, longitude })
export const removeLocation = () => change('DELETE', '/location')

export const showOnMap = (shown: boolean) => change('PUT', '/map', { shown })

export const addPhoto = (file: Blob) => change('POST', '/photos', file)
export const removePhoto = (id: string) => change('DELETE', `/photos/${id}`)
export const setMainPhoto = (id: string) => change('PUT', `/photos/${id}/main`)
export const orderPhotos = (ids: string[]) => change('PUT', '/photos/order', { ids })
/** Quarter turns to the right, then the part to keep as shares of the turned picture, then a filter. */
export type PhotoEdit = { turns: number; x: number; y: number; width: number; height: number; filter: string }
export const editPhoto = (id: string, edit: PhotoEdit) => change('POST', `/photos/${id}/edit`, edit)
export const photoUrl = (id: string) => `/api/photos/${id}`

export const searchTags = (text: string, signal?: AbortSignal) =>
  api<string[]>(`/tags?q=${encodeURIComponent(text)}`, { signal })
export const searchPlaces = (text: string, signal?: AbortSignal) =>
  api<Place[]>(`/places?q=${encodeURIComponent(text)}`, { signal })
