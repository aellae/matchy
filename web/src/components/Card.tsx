import type { ComponentPropsWithoutRef } from 'react'

export function Card(props: Omit<ComponentPropsWithoutRef<'section'>, 'className'>) {
  return <section {...props} className="flex flex-col gap-5 rounded-3xl bg-night-raised p-5 sm:p-8" />
}
