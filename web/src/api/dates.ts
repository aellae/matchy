import { api } from './client'

export type DateStatus = 'proposed' | 'accepted' | 'declined' | 'cancelled'
export type Plan = {
  id: number
  username: string
  firstName: string
  photo: string
  /** Whether you made the latest proposal. */
  mine: boolean
  place: string
  startsAt: string
  /** The time zone of the place, such as Europe/Rome. */
  zone: string
  status: DateStatus
  /** Sent back with every answer, so that a yes is to what you saw. */
  revision: number
}
/** `at` is what the clock at the place shows, as 2027-01-31T19:30. */
export type Proposal = { place: string; at: string; zone: string }

const path = (username: string, id?: number) => `/dates/${encodeURIComponent(username)}${id === undefined ? '' : `/${id}`}`

export const getDates = (signal?: AbortSignal) => api<Plan[]>('/dates', { signal })
export const proposeDate = (username: string, proposal: Proposal) =>
  api<Plan[]>(path(username), { method: 'POST', body: proposal })
export const moveDate = ({ username, id, revision }: Plan, proposal: Proposal) =>
  api<Plan[]>(path(username, id), { method: 'PUT', body: { ...proposal, revision } })
export const answerDate = ({ username, id, revision }: Plan, status: DateStatus) =>
  api<Plan[]>(path(username, id), { method: 'POST', body: { status, revision } })
