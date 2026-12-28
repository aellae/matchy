import type { Notification } from '../../api/live'
import { t } from '../../i18n/t'

/** A notification in words, and where it leads. */
export const describe = ({ kind, firstName: name, username }: Notification) => {
  const to = `/people/${username}`
  switch (kind) {
    case 'squish':
      return { text: t('{name} squished you', { name }), to }
    case 'visit':
      return { text: t('{name} looked at your profile', { name }), to }
    case 'match':
      return { text: t('It’s a match with {name}!', { name }), to }
    case 'unmatch':
      return { text: t('{name} ended your match', { name }), to }
    case 'message':
      return { text: t('{name} wrote to you', { name }), to: `/chat/${username}` }
    case 'date':
      return { text: t('{name} asked you out', { name }), to: '/dates' }
    case 'date-changed':
      return { text: t('{name} wants to change your date', { name }), to: '/dates' }
    case 'date-accepted':
      return { text: t('{name} said yes to your date', { name }), to: '/dates' }
    case 'date-declined':
      return { text: t('{name} said no to your date', { name }), to: '/dates' }
    case 'date-cancelled':
      return { text: t('{name} cancelled your date', { name }), to: '/dates' }
  }
}
