import type { ReactNode } from 'react'
import { Card } from '../../components/Card'
import { Mochi, type Pose } from '../../mochi/Mochi'

/** One narrow card with a mochi sitting on its edge. */
export function FormPage({ title, pose, children }: { title: string; pose: Pose; children: ReactNode }) {
  return (
    <div className="w-full max-w-md self-center">
      <Mochi who="you" pose={pose} className="-mb-3 ml-8 size-28" />
      <Card>
        <h1 className="text-3xl">{title}</h1>
        {children}
      </Card>
    </div>
  )
}
