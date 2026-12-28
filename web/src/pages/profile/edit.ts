import type { PhotoEdit } from '../../api/profile'

/**
 * The colour matrices of the filters: for red, green and blue, the shares of
 * red, green and blue and a constant. They match internal/adapter/photos/edit.go,
 * which makes the real picture, and a test compares the two.
 */
export const filters = {
  none: null,
  mono: [0.299, 0.587, 0.114, 0, 0.299, 0.587, 0.114, 0, 0.299, 0.587, 0.114, 0],
  warm: [1.1, 0.05, 0, 0.02, 0, 1.02, 0, 0.01, 0, 0, 0.85, 0],
  cool: [0.88, 0, 0, 0, 0, 1, 0.03, 0, 0, 0.05, 1.1, 0.02],
  bright: [1.15, 0, 0, 0.03, 0, 1.15, 0, 0.03, 0, 0, 1.15, 0.03],
  faded: [0.75, 0.05, 0.05, 0.12, 0.05, 0.75, 0.05, 0.12, 0.05, 0.05, 0.75, 0.12],
} as const
export type Filter = keyof typeof filters

/** The matrix as SVG wants it, with a column for transparency. */
export const svgMatrix = (m: readonly number[]) =>
  [0, 4, 8].map((row) => [m[row], m[row + 1], m[row + 2], 0, m[row + 3]].join(' ')).join(' ') + ' 0 0 0 1 0'

/** Width divided by height. "whole" keeps the shape of the picture. */
const ratios = { whole: 0, square: 1, tall: 3 / 4, wide: 4 / 3 }
export type Shape = keyof typeof ratios

/** What the controls hold. Size is a share of the largest frame that fits; left and top are 0 to 1. */
export type Draft = { turns: number; shape: Shape; size: number; left: number; top: number; filter: Filter }
export const untouched: Draft = { turns: 0, shape: 'whole', size: 1, left: 0.5, top: 0.5, filter: 'none' }

export type Size = { width: number; height: number }

/** The picture's size after the turns. */
export const turned = ({ width, height }: Size, turns: number): Size =>
  turns % 2 === 0 ? { width, height } : { width: height, height: width }

function largest(picture: Size, shape: Shape): Size {
  const own = picture.width / picture.height
  const wanted = ratios[shape] || own
  return wanted > own ? { width: 1, height: own / wanted } : { width: wanted / own, height: 1 }
}

/** The part to keep, as shares of the turned picture, the way the server wants it. */
export function toEdit(draft: Draft, original: Size): PhotoEdit {
  const fit = largest(turned(original, draft.turns), draft.shape)
  const width = fit.width * draft.size
  const height = fit.height * draft.size
  return { turns: draft.turns, x: draft.left * (1 - width), y: draft.top * (1 - height), width, height, filter: draft.filter }
}

/** The smallest size that still leaves the 100 pixels the server asks for, with one to spare. */
export function smallest(draft: Draft, original: Size) {
  const picture = turned(original, draft.turns)
  const fit = largest(picture, draft.shape)
  return 101 / Math.min(fit.width * picture.width, fit.height * picture.height)
}

/** The list with one item moved to another place. */
export function moved<T>(list: readonly T[], from: number, to: number): T[] {
  const rest = list.filter((_, index) => index !== from)
  return [...rest.slice(0, to), ...list.slice(from, from + 1), ...rest.slice(to)]
}
