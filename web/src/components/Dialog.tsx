import { useEffect, useId, useRef, type ReactNode } from 'react'

type Props = { title: string; onClose: () => void; children: ReactNode }

/** A question or an event in front of the page. Escape closes it. */
export function Dialog({ title, onClose, children }: Props) {
  const ref = useRef<HTMLDialogElement>(null)
  const id = useId()
  useEffect(() => {
    const dialog = ref.current
    dialog?.showModal()
    return () => dialog?.close()
  }, [])
  return (
    <dialog
      ref={ref}
      aria-labelledby={id}
      onCancel={(event) => {
        event.preventDefault()
        onClose()
      }}
      className="m-auto w-[min(34rem,calc(100vw-2rem))] rounded-3xl bg-night-high p-5 text-rice backdrop:bg-night/80 sm:p-8"
    >
      <div className="flex flex-col gap-5">
        <h2 id={id} className="text-3xl">
          {title}
        </h2>
        {children}
      </div>
    </dialog>
  )
}
