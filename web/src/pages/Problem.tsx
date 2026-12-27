import { Layout } from '../components/Layout'

export function NotFound() {
  return (
    <Layout>
      <h1 className="text-4xl font-bold">There is nothing here</h1>
      <p className="text-rice-dim">The page may have moved, or the address has a typo.</p>
      {/* A real link: it also starts the app afresh. */}
      <p>
        <a href="/" className="text-matcha underline">
          Back to the start
        </a>
      </p>
    </Layout>
  )
}

/** Replaces a page that crashed, so that nobody is left with an empty screen. */
export function Crashed() {
  return (
    <Layout>
      <h1 className="text-4xl font-bold">Something went wrong</h1>
      <p className="text-rice-dim">This page stopped working. Loading it again usually helps.</p>
      <p>
        <a href="/" className="text-matcha underline">
          Back to the start
        </a>
      </p>
    </Layout>
  )
}
