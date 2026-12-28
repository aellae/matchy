import { t } from '../i18n/t'
const files = import.meta.glob<string>('./assets/*-*.png', { eager: true, import: 'default' })

export const poses = ['calm', 'curious', 'squeeze', 'flat', 'peek', 'hop', 'wonder', 'starry'] as const
export type Pose = (typeof poses)[number]
/** Green is always you and pink the other person. It never means a gender. */
export type Who = 'you' | 'them'

type Props = { who: Who; pose: Pose; className?: string }

/** One of the painted characters. Decoration only: say the same thing in words nearby. */
export function Mochi({ who, pose, className = 'size-24' }: Props) {
  return <img src={files[`./assets/${who}-${pose}.png`]} alt="" width={320} height={320} className={className} />
}

export const portraits = [
  'sky', 'blue', 'indigo', 'mint', 'violet', 'green', 'pink', 'lemon', 'coral', 'peach',
] as const
export type PortraitName = (typeof portraits)[number]

/** One of the ten painted portraits, for people without a picture of their own. */
export function Portrait({ name, className = 'size-24' }: { name: PortraitName; className?: string }) {
  return <img src={files[`./assets/portrait-${name}.png`]} alt="" width={320} height={320} className={className} />
}

/** A mochi bouncing in place, with words for people who can't see it. */
export function Loading({ label = t('Loading…') }: { label?: string }) {
  return (
    <div role="status" className="flex flex-col items-center gap-2 text-rice-dim">
      <div className="bounce grid *:col-start-1 *:row-start-1">
        <Mochi who="you" pose="squeeze" />
        <Mochi who="you" pose="flat" />
      </div>
      {label}
    </div>
  )
}
