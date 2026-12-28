import { useCallback, useEffect, useState } from 'react'
import { useBlocker } from 'react-router'
import { Button } from '../../components/Button'
import { Dialog } from '../../components/Dialog'
import { t } from '../../i18n/t'

export type EditedCard = 'about' | 'preferences' | 'names'

/** Which cards hold changes that nobody saved yet. */
export function useUnsaved() {
  const [cards, setCards] = useState<readonly EditedCard[]>([])
  const onEdited = useCallback((card: EditedCard, edited: boolean) => {
    setCards((known) => {
      if (known.includes(card) === edited) return known
      return edited ? [...known, card] : known.filter((other) => other !== card)
    })
  }, [])
  return { unsaved: cards.length > 0, onEdited }
}

/** Asks before unsaved changes are lost. The router allows one of these at a time, so the page has it and not each card. */
export function LeaveQuestion({ unsaved }: { unsaved: boolean }) {
  const blocker = useBlocker(({ currentLocation, nextLocation }) => unsaved && currentLocation.pathname !== nextLocation.pathname)
  useEffect(() => {
    if (!unsaved) return
    // Closing the tab or opening another site: here the browser asks, in its own words.
    const ask = (event: BeforeUnloadEvent) => event.preventDefault()
    window.addEventListener('beforeunload', ask)
    return () => window.removeEventListener('beforeunload', ask)
  }, [unsaved])

  if (blocker.state !== 'blocked') return null
  return (
    <Dialog title={t('Leave without saving?')} onClose={() => blocker.reset()}>
      <p>{t('Some changes in your profile aren’t saved yet. If you leave now, they are lost.')}</p>
      <div className="flex flex-wrap gap-3">
        <Button onClick={() => blocker.reset()}>{t('Stay here')}</Button>
        <Button look="danger" onClick={() => blocker.proceed()}>
          {t('Leave without saving')}
        </Button>
      </div>
    </Dialog>
  )
}
