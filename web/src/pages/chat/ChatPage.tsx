import { Link, useParams } from 'react-router'
import { getChats, type Chat } from '../../api/chat'
import { isPassing } from '../../api/live'
import { Avatar } from '../../components/Avatar'
import { ButtonLink } from '../../components/Button'
import { Retry } from '../../components/Retry'
import { useLoad } from '../../forms/useLoad'
import { useLiveEvents } from '../../live/live'
import { Ticks } from '../../mochi/marks'
import { Loading, Mochi } from '../../mochi/Mochi'
import { Thread } from './Thread'
import { t } from '../../i18n/t'

/** All matches, and next to them the chat with one. On a phone, one at a time. */
export function ChatPage() {
  const { username } = useParams()
  const { data: chats, error, reload } = useLoad(getChats)
  useLiveEvents((event) => {
    if (!isPassing(event)) reload()
  })

  if (error) return <Retry error={error} onRetry={reload} />
  if (!chats) return <Loading />
  // Asking the server for a chat without a match would only be refused.
  const open = chats.find((chat) => chat.username.toLowerCase() === username?.toLowerCase())
  return (
    <div className={`grid flex-1 gap-6 md:content-start md:grid-cols-[18rem_1fr] ${open ? 'max-md:min-h-0 max-md:grid-rows-[minmax(0,1fr)]' : 'content-start'}`}>
      <div className={`flex-col gap-4 ${username ? 'hidden md:flex' : 'flex'}`}>
        <div className="flex items-center justify-between gap-3">
          <h1 className="text-4xl">{t('Chat')}</h1>
          <ButtonLink to="/dates" look="quiet" size="small">
            {t('Dates')}
          </ButtonLink>
        </div>
        {chats.length === 0 && (
          <div className="flex flex-col items-start gap-4">
            <p>{t('You can chat with your matches. There are none yet.')}</p>
            <ButtonLink to="/browse">{t('Meet people')}</ButtonLink>
          </div>
        )}
        <ul className="flex flex-col gap-2">
          {chats.map((chat) => (
            <li key={chat.username}>
              <Entry chat={chat} current={chat === open} />
            </li>
          ))}
        </ul>
      </div>
      {username && open && <Thread key={open.username} chat={open} />}
      {username && !open && (
        <div className="flex flex-col items-center gap-4 text-center">
          <Mochi who="them" pose="curious" className="size-32" />
          <h2 className="text-2xl">{t('This chat is closed')}</h2>
          <p>{t('You can only talk while you are a match.')}</p>
          <ButtonLink to="/chat" look="quiet">
            {t('All chats')}
          </ButtonLink>
        </div>
      )}
      {!username && chats.length > 0 && (
        <div className="hidden flex-col items-center justify-center gap-3 text-center md:flex">
          <Mochi who="them" pose="wonder" className="size-32" />
          <p>{t('Choose somebody to talk to.')}</p>
        </div>
      )}
    </div>
  )
}

const Entry = ({ chat, current }: { chat: Chat; current: boolean }) => (
  <Link
    to={`/chat/${chat.username}`}
    aria-current={current ? 'page' : undefined}
    className="flex items-center gap-3 dough border-2 border-transparent bg-cream-raised p-3 hover:bg-cream-high aria-[current=page]:border-matcha-deep"
  >
    <Avatar username={chat.username} photo={chat.photo} className="size-12 shrink-0" />
    <span className="min-w-0 flex-1">
      <span className="flex items-center gap-2 font-bold">
        <span className="truncate">{chat.firstName}</span>
        {chat.online && (
          <span className="flex shrink-0 items-center gap-1 text-sm font-normal">
            <span aria-hidden="true" className="size-2.5 rounded-full bg-matcha-deep" /> {t('online')}
          </span>
        )}
      </span>
      <span className="block truncate text-sm text-ink-dim">
        {chat.last ? `${chat.last.mine ? `${t('You:')} ` : ''}${chat.last.text}` : t('It’s a match. Say hello!')}
      </span>
    </span>
    {chat.unread > 0 && (
      <span className="flex shrink-0 items-center gap-1 text-sm font-bold text-sakura-deep">
        <Ticks who="them" />
        {t('{n} new', { n: chat.unread })}
      </span>
    )}
  </Link>
)
