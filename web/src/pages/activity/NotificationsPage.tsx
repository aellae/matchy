import { useEffect } from 'react'
import { Link } from 'react-router'
import { getNotifications, isPassing, markRead } from '../../api/live'
import { Avatar } from '../../components/Avatar'
import { Retry } from '../../components/Retry'
import { when } from '../../components/when'
import { useLoad } from '../../forms/useLoad'
import { useLive, useLiveEvents } from '../../live/live'
import { Ticks } from '../../mochi/marks'
import { Loading, Mochi } from '../../mochi/Mochi'
import { describe } from './texts'
import { t } from '../../i18n/t'

export function NotificationsPage() {
  const { data: news, error, reload } = useLoad(getNotifications)
  const { setUnread } = useLive()
  useLiveEvents((event) => {
    if (event.kind !== 'changed' && !isPassing(event)) reload()
  })
  useEffect(() => {
    const ids = news?.filter((one) => !one.read).map((one) => one.id) ?? []
    // Showing them is reading them. They keep their "new" mark until the list
    // loads again.
    if (ids.length > 0) markRead(ids).then(setUnread, () => {})
  }, [news, setUnread])

  if (error) return <Retry error={error} onRetry={reload} />
  if (!news) return <Loading />
  return (
    <div className="flex w-full max-w-2xl flex-1 flex-col gap-6 self-center">
      <h1 className="text-4xl">{t('News')}</h1>
      {news.length === 0 && (
        <div className="flex flex-col items-center gap-3 text-center">
          <Mochi who="them" pose="peek" className="size-32" />
          <p>{t('Nothing yet. Visit a few people, and they will notice you.')}</p>
        </div>
      )}
      <ul className="flex flex-col gap-2">
        {news.map((one) => {
          const { text, to } = describe(one)
          return (
            <li key={one.id}>
              <Link to={to} className="flex items-center gap-4 rounded-2xl bg-night-raised p-3 hover:bg-night-high">
                <Avatar username={one.username} photo={one.photo} className="size-14 shrink-0" />
                <span className="min-w-0 flex-1">
                  <span className="block font-bold break-words">{text}</span>
                  <time dateTime={one.at} className="text-sm text-rice-dim">
                    {when(one.at)}
                  </time>
                </span>
                {!one.read && (
                  <span className="flex shrink-0 items-center gap-1 text-sm font-bold text-sakura">
                    <Ticks who="them" /> {t('New')}
                  </span>
                )}
              </Link>
            </li>
          )
        })}
      </ul>
    </div>
  )
}
