import { t } from '../../i18n/t'

/** For something both like. */
const shared = [
  (tag: string) => t('Two mochi who both like #{tag}? Tell me how it started for you.', { tag }),
  (tag: string) => t('My eyes went all starry when I saw #{tag}. What do you love about it?', { tag }),
  (tag: string) => t('I have a soft spot for #{tag} too. What should I try next?', { tag }),
  (tag: string) => t('If we squished #{tag} into one perfect day, what would it look like?', { tag }),
  (tag: string) => t('Quick, before I go flat: what’s your best #{tag} story?', { tag }),
  (tag: string) => t('You like #{tag} too! Will you teach me something?', { tag }),
]
/** For two people without a tag in common. */
const anything = [
  () => t('Hi! What made you jump for joy this week?'),
  () => t('I’m a little shy, so you choose: sweet or savoury mochi?'),
  () => t('One small adventure this weekend: where do we roll?'),
]

const atOnce = 3

/** Three first lines for a chat. Each round has others, and the same person always starts with the same ones. */
export function icebreakers(username: string, common: readonly string[], round = 0): string[] {
  const from = common.length > 0 ? shared : anything
  const start = [...username].reduce((sum, letter) => sum + letter.charCodeAt(0), 0) + round * atOnce
  return Array.from({ length: atOnce }, (_, index) => {
    const at = start + index
    return from[at % from.length]!(common[at % common.length] ?? '')
  })
}

/** Whether asking for another round would bring anything new. */
export const hasMore = (common: readonly string[]) => common.length > 0
