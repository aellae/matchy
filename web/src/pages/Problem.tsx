import type { ReactNode } from 'react'
import { Layout } from '../components/Layout'
import { Mochi, type Pose } from '../mochi/Mochi'
import { t } from '../i18n/t'

function Problem({ title, pose, children }: { title: string; pose: Pose; children: ReactNode }) {
  return (
    <Layout>
      <div className="flex flex-col items-center gap-4 text-center">
        <Mochi who="you" pose={pose} className="size-40" />
        <h1 className="text-4xl">{title}</h1>
        <p className="text-lg text-ink-dim">{children}</p>
        {/* A real link instead of a router one: it also starts the app afresh. */}
        <a href="/" className="font-bold text-matcha-deep underline underline-offset-4">
          {t('Back to the start')}
        </a>
      </div>
    </Layout>
  )
}

export const NotFound = () => (
  <Problem title={t('There is nothing here')} pose="peek">
    {t('The page may have moved, or the address has a typo.')}
  </Problem>
)

/** Replaces a page that crashed, so that nobody is left with an empty screen. */
export const Crashed = () => (
  <Problem title={t('Something went wrong')} pose="flat">
    {t('This page stopped working. Loading it again usually helps.')}
  </Problem>
)
