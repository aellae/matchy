import { api } from './client'
import type { Unread } from './live'

export type Message = { id: number; mine: boolean; text: string; at: string }
/** Every match has a chat, also before the first message. */
export type Chat = {
  username: string
  firstName: string
  photo: string
  online: boolean
  since: string
  last: Message | null
  unread: number
}

const at = (username: string) => `/chats/${encodeURIComponent(username)}`

export const getChats = (signal?: AbortSignal) => api<Chat[]>('/chats', { signal })
/** Oldest first. With `before`, the messages that came before that one. */
export const getMessages = (username: string, before?: number, signal?: AbortSignal) =>
  api<{ messages: Message[]; more: boolean }>(`${at(username)}${before ? `?before=${before}` : ''}`, { signal })
export const say = (username: string, text: string) =>
  api<Message>(at(username), { method: 'POST', body: { text } })
/** Says that you are writing. Nothing is lost if it doesn't arrive. */
export const tellTyping = (username: string) => api<void>(`${at(username)}/typing`, { method: 'POST' })
export const markChatRead = (username: string, upTo: number) =>
  api<Unread>(`${at(username)}/read`, { method: 'POST', body: { upTo } })
