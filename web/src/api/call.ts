import { api } from './client'

export type SignalKind = 'ring' | 'accept' | 'answer' | 'decline' | 'busy' | 'end'

/** A step of a call, as it arrives from the other browser. */
export type Signal = {
  kind: SignalKind
  /** Empty when the server ends whatever is going on. */
  call: string
  video: boolean
  description?: string
  /** Sent by another page of your own. */
  mine: boolean
}

export type Step = { kind: SignalKind; call: string; video?: boolean; description?: string }

/** `reached` is false when the other person has no page open. */
export const sendSignal = (username: string, step: Step, keepalive = false) =>
  api<{ reached: boolean }>(`/calls/${encodeURIComponent(username)}`, { method: 'POST', body: step, keepalive })

/** Relays for networks that keep two browsers apart. Often there are none. */
export const getRelays = () => api<RTCIceServer[]>('/calls')
