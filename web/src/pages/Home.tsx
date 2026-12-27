import { Mochi } from '../mochi/Mochi'

/** You arrive from the left, someone new from the right. */
export function Home() {
  return (
    <div className="grid grid-cols-2 items-end gap-x-4 gap-y-8 md:grid-cols-[1fr_auto_1fr] md:items-center">
      <Mochi who="you" pose="wonder" className="arrive-you w-full max-w-60 justify-self-end md:justify-self-center" />
      <Mochi
        who="them"
        pose="wonder"
        className="arrive-them w-full max-w-60 md:order-last md:justify-self-center"
      />
      <div className="col-span-2 flex max-w-md flex-col gap-4 justify-self-center text-center md:col-span-1">
        <h1 className="text-4xl leading-tight sm:text-5xl">Two mochi, one heart</h1>
        <p className="text-lg text-rice-dim">
          Meet people nearby who like what you like. Squish each other, and it’s a match.
        </p>
      </div>
    </div>
  )
}
