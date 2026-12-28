import { useEffect, useState } from 'react'
import { Link, useLocation } from 'react-router'
import type { Notification } from '../api/live'
import { useLiveEvents } from '../live/live'
import { describe } from '../pages/activity/texts'
import { Avatar } from './Avatar'
import { t } from '../i18n/t'

/** The latest news, for a moment, at the edge of every page: the top on a phone, where the bottom has the input of a chat. */
export function Toasts() {
  const [news, setNews] = useState<Notification | null>(null)
  const { pathname } = useLocation()
  useLiveEvents((event) => {
    if (event.kind !== 'notification') return
    // Whoever is already looking at it doesn't need to be told.
    const { to } = describe(event.notification)
    if (event.notification.kind !== 'message' || pathname !== to) setNews(event.notification)
  })
  useEffect(() => {
    if (!news) return
    const timer = setTimeout(() => setNews(null), 7000)
    return () => clearTimeout(timer)
  }, [news])

  return (
    <div role="status" className="pointer-events-none fixed inset-x-0 top-4 md:top-auto md:bottom-4 z-10 flex justify-center px-4">
      {/* The page of news already lists it. */}
      {news && pathname !== '/news' && (
        <div className="pointer-events-auto flex max-w-full items-center gap-3 rounded-3xl border-2 border-sakura-line bg-cream-high p-3">
          <Avatar username={news.username} photo={news.photo} className="size-12 shrink-0" />
          <Link to={describe(news).to} onClick={() => setNews(null)} className="min-w-0 py-2 font-bold break-words">
            {describe(news).text}
          </Link>
          <button
            type="button"
            aria-label={t('Hide')}
            onClick={() => setNews(null)}
            className="size-11 shrink-0 cursor-pointer text-xl"
          >
            ×
          </button>
        </div>
      )}
    </div>
  )
}
