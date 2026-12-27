import logo from './assets/logo.png'
import ticksThem from './assets/ticks-them.png'
import ticksYou from './assets/ticks-you.png'
import type { Who } from './Mochi'

/** The painted name. */
export function Logo({ className = 'h-14' }: { className?: string }) {
  return <img src={logo} alt="Matchy" width={566} height={284} className={`w-auto ${className}`} />
}

/** Little strokes that mean "new". Put the count or the word "new" in the text too. */
export function Ticks({ who }: { who: Who }) {
  return <img src={who === 'you' ? ticksYou : ticksThem} alt="" className="inline-block h-5 w-auto" />
}
