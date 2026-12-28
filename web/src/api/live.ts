import type { Message } from './chat'
import type { Signal } from './call'
import { api } from './client'

export type NotificationKind = 'squish' | 'visit' | 'message' | 'match' | 'unmatch' | DateNews
type DateNews = 'date' | 'date-changed' | 'date-accepted' | 'date-declined' | 'date-cancelled'
export type Notification = {
  id: number
  kind: NotificationKind
  username: string
  firstName: string
  photo: string
  at: string
  read: boolean
}
export type Unread = { notifications: number; messages: number }

/** What the server tells open pages. Everything in it can also be loaded. */
export type LiveEvent =
  | { kind: 'notification'; username: string; notification: Notification }
  /** A line in the chat with this person, written by either of you. */
  | { kind: 'message'; username: string; message: Message }
  /** A step of a call with this person. */
  | { kind: 'call'; username: string; signal: Signal }
  /** This person is writing to you right now. */
  | { kind: 'typing'; username: string }
  /** Something about this person changed. Without a name: something of your own. */
  | { kind: 'changed'; username: string }
  /** The first event on every line. After a pause, events may have been missed. */
  | { kind: 'connected'; username: '' }

/** Calls and typing pass by without changing anything that a page could load. */
export const isPassing = ({ kind }: LiveEvent) => kind === 'call' || kind === 'typing'

export const getUnread = () => api<Unread>('/unread')
export const getNotifications = (signal?: AbortSignal) => api<Notification[]>('/notifications', { signal })
export const markRead = (ids: number[]) => api<Unread>('/notifications/read', { method: 'POST', body: { ids } })
