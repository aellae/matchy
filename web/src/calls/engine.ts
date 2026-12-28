import { getRelays, sendSignal, type Signal, type SignalKind } from '../api/call'
import { ApiError } from '../api/client'
import { t } from '../i18n/t'

export type Someone = { username: string; firstName: string; photo: string }

/**
 * asking: about to call. ringing: waiting for them. incoming: they wait for you.
 * joining: the browsers look for each other. talking. over: says how it ended.
 */
export type Phase = 'asking' | 'ringing' | 'incoming' | 'joining' | 'talking' | 'over'

export type Call = {
  id: string
  phase: Phase
  who: Someone
  video: boolean
  mine?: MediaStream
  theirs?: MediaStream
  muted: boolean
  hidden: boolean
  since?: number
  note?: string
}

const patience = { ring: 45_000, join: 20_000, lost: 10_000, gather: 2000 }

/**
 * One call at a time, from the first question to the last word. It knows nothing
 * about the page: that listens through subscribe and reads `now`.
 *
 * The caller rings. Whoever answers creates the connection and sends an offer
 * along with "accept". The caller replies with "answer", and from then on sound
 * and picture go straight from one browser to the other.
 */
export class CallEngine {
  now: Call | null = null
  #line: RTCPeerConnection | null = null
  #timer: ReturnType<typeof setTimeout> | undefined
  readonly #listeners = new Set<() => void>()

  subscribe = (listener: () => void) => {
    this.#listeners.add(listener)
    return () => void this.#listeners.delete(listener)
  }

  #set(call: Call | null) {
    this.now = call
    for (const listener of this.#listeners) listener()
  }
  #change(part: Partial<Call>) {
    if (this.now) this.#set({ ...this.now, ...part })
  }
  /** Whether this call is still the one going on, after waiting for something. */
  #still = (id: string) => this.now?.id === id && this.now.phase !== 'over'

  #within(time: number, then: () => void) {
    clearTimeout(this.#timer)
    this.#timer = setTimeout(then, time)
  }

  /** Opens the question before a call. Camera and microphone stay off until it is answered. */
  ask(who: Someone) {
    if (this.now && this.now.phase !== 'over') return
    this.#set({ id: crypto.randomUUID(), phase: 'asking', who, video: false, muted: false, hidden: false })
  }

  async ring(video: boolean) {
    const call = this.now
    if (call?.phase !== 'asking') return
    this.#change({ phase: 'ringing', video })
    this.#within(patience.ring, () => this.hangUp(t('{name} didn’t answer.', { name: call.who.firstName })))
    try {
      if (!(await this.#listen(call.id, video))) return
      const { reached } = await sendSignal(call.who.username, { kind: 'ring', call: call.id, video })
      if (!reached && this.#still(call.id)) this.#finish(t('{name} isn’t online right now.', { name: call.who.firstName }))
    } catch (error) {
      if (this.#still(call.id)) this.#finish(explain(error))
    }
  }

  async accept(video: boolean) {
    const call = this.now
    if (call?.phase !== 'incoming') return
    clearTimeout(this.#timer)
    this.#change({ phase: 'joining' })
    try {
      if (!(await this.#listen(call.id, video))) return
      const line = await this.#connect(call.id)
      if (!line) return
      // Without a camera of our own we still want to see theirs.
      if (call.video && !video) line.addTransceiver('video', { direction: 'recvonly' })
      await line.setLocalDescription(await line.createOffer())
      await this.#describe(call, line, 'accept')
    } catch (error) {
      if (!this.#still(call.id)) return
      this.#tell('end')
      this.#finish(explain(error))
    }
  }

  decline() {
    if (this.now?.phase !== 'incoming') return
    this.#tell('decline')
    this.close()
  }

  /** Ends the call from this side. */
  hangUp(note = t('The call has ended.')) {
    const phase = this.now?.phase
    if (!phase || phase === 'over') return
    if (phase === 'asking') return this.close()
    this.#tell('end')
    this.#finish(note)
  }

  /** Puts the last words away. */
  close() {
    this.#stop()
    this.#set(null)
  }

  /** The page goes away. Someone else's ringing goes on in other pages. */
  leave() {
    const phase = this.now?.phase
    if (phase && !['asking', 'incoming', 'over'].includes(phase)) this.#tell('end')
    if (phase) this.close()
  }

  mute() {
    const muted = !this.now?.muted
    this.now?.mine?.getAudioTracks().forEach((track) => (track.enabled = !muted))
    this.#change({ muted })
  }
  hide() {
    const hidden = !this.now?.hidden
    this.now?.mine?.getVideoTracks().forEach((track) => (track.enabled = !hidden))
    this.#change({ hidden })
  }

  /** A step from the other side. `lookUp` finds the name and picture of who rings. */
  async hear(username: string, signal: Signal, lookUp: (username: string) => Promise<Someone>) {
    const call = this.now
    const known = call?.phase !== 'over' && call?.who.username === username ? call : null
    if (signal.kind === 'ring') {
      // Both called at the same time: one of the two calls goes on, the same for both.
      const crossed = known?.phase === 'ringing' && signal.call < known.id
      if (known?.phase === 'ringing' && !crossed) return
      if (call && !crossed && call.phase !== 'over' && call.phase !== 'asking') {
        await sendSignal(username, { kind: 'busy', call: signal.call }).catch(() => {})
        return
      }
      const who = crossed ? known.who : await lookUp(username)
      const video = crossed ? !!known.mine?.getVideoTracks().length : false
      this.#stop()
      this.#set({ id: signal.call, phase: 'incoming', who, video: signal.video, muted: false, hidden: false })
      // The caller gives up first. This is for when that never arrives.
      this.#within(patience.ring + 5000, () => this.close())
      // They already said yes, by calling.
      if (crossed) await this.accept(video)
      return
    }
    if (!known || (signal.call && signal.call !== known.id)) return
    const name = known.who.firstName
    if (signal.mine) {
      // Answered or declined in another page.
      if (known.phase === 'incoming') this.close()
      return
    }
    switch (signal.kind) {
      case 'decline':
        return this.#finish(t('{name} can’t talk right now.', { name }))
      case 'busy':
        return this.#finish(t('{name} is in another call.', { name }))
      case 'end':
        return known.phase === 'incoming' || known.phase === 'asking' ? this.close() : this.#finish(t('The call has ended.'))
      case 'accept':
        if (known.phase === 'ringing') await this.#reply(known, signal.description ?? '')
        return
      case 'answer':
        try {
          if (this.#line?.signalingState === 'have-local-offer') await this.#line.setRemoteDescription({ type: 'answer', sdp: signal.description })
        } catch {
          if (this.#still(known.id)) this.hangUp(unreadable)
        }
    }
  }

  async #reply(call: Call, offer: string) {
    this.#change({ phase: 'joining' })
    try {
      const line = await this.#connect(call.id, offer)
      if (!line) return
      await line.setLocalDescription(await line.createAnswer())
      await this.#describe(call, line, 'answer')
    } catch {
      if (this.#still(call.id)) this.hangUp(unreadable)
    }
  }

  /** Asks for microphone and camera. False when the call ended meanwhile. */
  async #listen(id: string, video: boolean) {
    if (!('mediaDevices' in navigator)) throw new DOMException('', 'SecurityError')
    const mine = await navigator.mediaDevices.getUserMedia({ audio: true, video: video && { facingMode: 'user' } })
    if (!this.#still(id)) {
      mine.getTracks().forEach((track) => track.stop())
      return false
    }
    this.#change({ mine })
    return true
  }

  async #connect(id: string, offer?: string) {
    const iceServers = await getRelays()
    const mine = this.now?.mine
    if (!this.#still(id) || !mine) return null
    const line = new RTCPeerConnection({ iceServers })
    this.#line = line
    line.ontrack = ({ streams }) => this.#line === line && this.#change({ theirs: streams[0] })
    line.onconnectionstatechange = () => {
      if (this.#line !== line) return
      const state = line.connectionState
      if (state === 'connected') {
        clearTimeout(this.#timer)
        this.#change({ phase: 'talking', since: this.now?.since ?? Date.now() })
      }
      if (state === 'disconnected') this.#within(patience.lost, () => this.hangUp(t('The connection was lost.')))
      if (state === 'failed') this.hangUp(this.now?.since ? t('The connection was lost.') : apart)
    }
    this.#within(patience.join, () => this.hangUp(apart))
    if (offer) await line.setRemoteDescription({ type: 'offer', sdp: offer })
    mine.getTracks().forEach((track) => line.addTrack(track, mine))
    return line
  }

  /**
   * Sends our side of the connection, once it lists the addresses to reach us.
   * Sending each address as it is found would start a little sooner, with many
   * more steps to pass on and to get wrong.
   */
  async #describe(call: Call, line: RTCPeerConnection, kind: 'accept' | 'answer') {
    await new Promise<void>((resolve) => {
      if (line.iceGatheringState === 'complete') return resolve()
      const timer = setTimeout(resolve, patience.gather)
      line.addEventListener('icegatheringstatechange', () => {
        if (line.iceGatheringState !== 'complete') return
        clearTimeout(timer)
        resolve()
      })
    })
    if (!this.#still(call.id)) return
    const { reached } = await sendSignal(call.who.username, { kind, call: call.id, description: line.localDescription?.sdp })
    if (!reached && this.#still(call.id)) this.#finish(t('The call has ended.'))
  }

  #tell(kind: SignalKind) {
    if (this.now) sendSignal(this.now.who.username, { kind, call: this.now.id }, true).catch(() => {})
  }

  #finish(note: string) {
    this.#stop()
    this.#change({ phase: 'over', note, mine: undefined, theirs: undefined })
  }

  #stop() {
    clearTimeout(this.#timer)
    const line = this.#line
    this.#line = null
    line?.close()
    // The light of the camera must go out.
    this.now?.mine?.getTracks().forEach((track) => track.stop())
  }
}

const apart = t('Your two networks don’t let you reach each other. Try another connection.')
const unreadable = t('The call couldn’t start. Please try again.')

function explain(error: unknown) {
  if (error instanceof ApiError) return error.message
  switch (error instanceof DOMException && error.name) {
    case 'NotAllowedError':
      return t('Your browser didn’t give us the microphone or camera. Allow them in the address bar, then call again.')
    case 'NotFoundError':
      return t('We found no microphone or camera on this device.')
    case 'NotReadableError':
      return t('Another program is using your microphone or camera.')
    case 'SecurityError':
      return t('Calls only work over a secure connection.')
    default:
      return unreadable
  }
}
