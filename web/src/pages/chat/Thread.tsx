import { useCallback, useEffect, useLayoutEffect, useRef, useState } from 'react'
import { Link } from 'react-router'
import { getMessages, markChatRead, say, type Chat, type Message } from '../../api/chat'
import { ApiError } from '../../api/client'
import { Avatar } from '../../components/Avatar'
import { Button, ButtonLink } from '../../components/Button'
import { Notice } from '../../components/Notice'
import { TextLink } from '../../components/TextLink'
import { when } from '../../components/when'
import { useAction } from '../../forms/useAction'
import { useCall } from '../../calls/call'
import { useLive, useLiveEvents } from '../../live/live'
import stitches from '../../mochi/assets/heart-stitched.png'
import { merge } from './merge'

const maxLength = 2000

export function Thread({ chat }: { chat: Chat }) {
  const { username, firstName } = chat
  const [messages, setMessages] = useState<Message[] | null>(null)
  const [more, setMore] = useState(false)
  const [text, setText] = useState('')
  const [lost, setLost] = useState('')
  const sending = useAction()
  const loading = useAction()
  const { setUnread } = useLive()
  const call = useCall()
  const box = useRef<HTMLDivElement>(null)
  /** Whether to follow new messages: not while reading old ones. */
  const follow = useRef(true)

  const load = useCallback(
    (signal?: AbortSignal) => {
      getMessages(username, undefined, signal).then(
        (page) => {
          setLost('')
          setMessages((known) => {
            // After a long pause there may be a gap. Then start from the end again.
            const joined = known?.length && (!page.more || known.at(-1)!.id >= (page.messages[0]?.id ?? 0))
            if (!joined) setMore(page.more)
            return joined ? merge(known, page.messages) : page.messages
          })
        },
        (reason: unknown) => {
          if (!signal?.aborted) setLost(reason instanceof ApiError ? reason.message : 'Something went wrong. Please try again.')
        },
      )
    },
    [username],
  )
  useEffect(() => {
    const request = new AbortController()
    load(request.signal)
    return () => request.abort()
  }, [load])
  useLiveEvents((event) => {
    if (event.kind === 'message' && event.username === username) {
      setMessages((known) => known && merge(known, [event.message]))
    }
    if (event.kind === 'connected') load()
  })

  const newest = messages?.at(-1)?.id
  const newestTheirs = messages?.findLast((message) => !message.mine)?.id
  useLayoutEffect(() => {
    if (follow.current && box.current) box.current.scrollTop = box.current.scrollHeight
  }, [newest])

  // Only a page somebody can see has read anything.
  useEffect(() => {
    if (!newestTheirs) return
    const read = () => {
      if (document.visibilityState !== 'visible') return
      document.removeEventListener('visibilitychange', read)
      markChatRead(username, newestTheirs).then(setUnread, () => {})
    }
    document.addEventListener('visibilitychange', read)
    read()
    return () => document.removeEventListener('visibilitychange', read)
  }, [username, newestTheirs, setUnread])

  const earlier = () =>
    loading.run(async () => {
      const page = await getMessages(username, messages?.[0]?.id)
      const height = box.current?.scrollHeight ?? 0
      setMessages((known) => merge(page.messages, known ?? []))
      setMore(page.more)
      // Keep what was on screen where it was.
      requestAnimationFrame(() => {
        if (box.current) box.current.scrollTop += box.current.scrollHeight - height
      })
    })

  const send = () => {
    if (!text.trim()) return
    void sending.run(async () => {
      const sent = await say(username, text)
      follow.current = true
      // Keeps what was typed while this one was on its way.
      setText((now) => (now === text ? '' : now))
      setMessages((known) => merge(known ?? [], [sent]))
    })
  }

  return (
    <section aria-label={`Chat with ${firstName}`} className="flex min-w-0 flex-col gap-4">
      <div className="flex items-center gap-3">
        <span className="md:hidden">
          <TextLink to="/chat">Back</TextLink>
        </span>
        <Avatar username={username} photo={chat.photo} className="size-12 shrink-0" />
        <h2 className="min-w-0 flex-1 truncate text-2xl">
          <Link to={`/people/${username}`}>{firstName}</Link>
        </h2>
        <img src={stitches} alt="" className="size-10 shrink-0" />
      </div>
      <div className="flex flex-wrap gap-3">
        <Button look="quiet" size="small" aria-label={`Call ${firstName}`} onClick={() => call(chat)}>
          Call
        </Button>
        <ButtonLink to={`/dates?with=${username}`} look="quiet" size="small">
          Plan a date
        </ButtonLink>
      </div>
      <div
        ref={box}
        role="log"
        aria-label="Messages"
        tabIndex={0}
        onScroll={({ currentTarget: at }) => {
          follow.current = at.scrollHeight - at.scrollTop - at.clientHeight < 80
        }}
        className="flex h-[55dvh] min-h-64 flex-col gap-3 overflow-y-auto rounded-3xl bg-night-raised p-4"
      >
        {more && (
          <Button look="quiet" size="small" className="self-center" busy={loading.busy} onClick={() => void earlier()}>
            Earlier messages
          </Button>
        )}
        {messages?.length === 0 && (
          <p className="m-auto text-center text-rice-dim">You are a match since {when(chat.since)}. Say hello!</p>
        )}
        {messages?.map((message) => (
          <div key={message.id} className={`flex max-w-[85%] flex-col gap-1 ${message.mine ? 'items-end self-end' : 'self-start'}`}>
            <p
              className={`blob px-4 py-2.5 break-words whitespace-pre-wrap text-night [overflow-wrap:anywhere] ${message.mine ? 'bg-matcha' : 'bg-sakura'}`}
            >
              <span className="sr-only">{message.mine ? 'You: ' : `${firstName}: `}</span>
              {message.text}
            </p>
            <time dateTime={message.at} className="px-2 text-xs text-rice-dim">
              {when(message.at)}
            </time>
          </div>
        ))}
      </div>
      {(lost || loading.problem || sending.problem) && (
        <Notice kind="problem">{sending.problem || lost || loading.problem}</Notice>
      )}
      <form
        onSubmit={(event) => {
          event.preventDefault()
          send()
        }}
        className="flex items-end gap-3"
      >
        <textarea
          aria-label="Message"
          value={text}
          rows={2}
          maxLength={maxLength}
          placeholder={`Write to ${firstName}`}
          onChange={(event) => setText(event.target.value)}
          onKeyDown={(event) => {
            // Shift and Enter make a new line. Enter also confirms a word while
            // composing Japanese or Chinese, and then it doesn't send.
            if (event.key !== 'Enter' || event.shiftKey || event.nativeEvent.isComposing) return
            event.preventDefault()
            send()
          }}
          className="min-w-0 flex-1 resize-none rounded-2xl border-2 border-rice-dim bg-night-raised px-4 py-3 text-base placeholder:text-rice-dim"
        />
        <Button type="submit" busy={sending.busy}>
          Send
        </Button>
      </form>
    </section>
  )
}
