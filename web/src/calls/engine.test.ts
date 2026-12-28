import { beforeEach, expect, test, vi } from 'vitest'
import type { Signal, Step } from '../api/call'
import { CallEngine } from './engine'

const sent: [string, Step][] = []
vi.mock('../api/call', () => ({
  getRelays: () => Promise.resolve([]),
  sendSignal: (to: string, step: Step) => {
    sent.push([to, step])
    return Promise.resolve({ reached: true })
  },
}))

const momo = { username: 'momo', firstName: 'Momo', photo: '' }
const lookUp = (username: string) => Promise.resolve({ ...momo, username })
const signal = (kind: Signal['kind'], call: string, more: Partial<Signal> = {}): Signal => ({ kind, call, video: false, mine: false, ...more })
const steps = () => sent.map(([to, { kind, call }]) => `${kind} ${to} ${call}`)
const stop = vi.fn()

beforeEach(() => {
  sent.length = 0
  stop.mockClear()
  const track = { stop, enabled: true }
  const stream = { getTracks: () => [track], getAudioTracks: () => [track], getVideoTracks: () => [] }
  vi.stubGlobal('navigator', { mediaDevices: { getUserMedia: () => Promise.resolve(stream) } })
  vi.stubGlobal('RTCPeerConnection', class {
    iceGatheringState = 'complete'
    localDescription = { sdp: 'v=0' }
    addTrack() {}
    close() {}
    createOffer = () => Promise.resolve({})
    setLocalDescription = () => Promise.resolve()
  })
})

async function ringing() {
  vi.spyOn(crypto, 'randomUUID').mockReturnValue('5-5-5-5-5')
  const engine = new CallEngine()
  engine.ask(momo)
  await engine.ring(false)
  expect(steps()).toEqual(['ring momo 5-5-5-5-5'])
  return engine
}

test('of two crossed calls, both sides keep the same one', async () => {
  const keeps = await ringing()
  await keeps.hear('momo', signal('ring', '7'), lookUp)
  expect(keeps.now).toMatchObject({ id: '5-5-5-5-5', phase: 'ringing' })

  sent.length = 0
  const joins = await ringing()
  await joins.hear('momo', signal('ring', '3'), lookUp)
  expect(joins.now).toMatchObject({ id: '3', phase: 'joining' })
  expect(steps()).toContain('accept momo 3')
})

test('someone else hears that the line is busy', async () => {
  const engine = await ringing()
  await engine.hear('eve', signal('ring', '1'), lookUp)
  expect(steps()).toContain('busy eve 1')
  expect(engine.now?.who.username).toBe('momo')
})

test('answering in another page stops the ringing here', async () => {
  const engine = new CallEngine()
  await engine.hear('momo', signal('ring', '1'), lookUp)
  expect(engine.now?.phase).toBe('incoming')
  await engine.hear('momo', signal('accept', '1', { mine: true }), lookUp)
  expect(engine.now).toBeNull()
  expect(sent).toEqual([])
})

test('the end turns the microphone off, and only for its own call', async () => {
  const engine = await ringing()
  await engine.hear('momo', signal('end', 'another'), lookUp)
  await engine.hear('eve', signal('end', ''), lookUp)
  expect(engine.now?.phase).toBe('ringing')
  await engine.hear('momo', signal('end', ''), lookUp)
  expect(engine.now).toMatchObject({ phase: 'over', mine: undefined })
  expect(stop).toHaveBeenCalled()
  expect(steps()).toHaveLength(1)
})
