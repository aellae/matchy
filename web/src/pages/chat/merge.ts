import type { Message } from '../../api/chat'

/** Puts messages from several answers and events together: each once, in order. */
export const merge = (...lists: Message[][]) =>
  [...new Map(lists.flat().map((message) => [message.id, message])).values()].sort((a, b) => a.id - b.id)
