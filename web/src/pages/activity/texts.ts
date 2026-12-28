import type { Notification } from '../../api/live'

/** A notification in words, and where it leads. */
export const describe = ({ kind, firstName, username }: Notification) => {
  const to = `/people/${username}`
  switch (kind) {
    case 'squish':
      return { text: `${firstName} squished you`, to }
    case 'visit':
      return { text: `${firstName} looked at your profile`, to }
    case 'match':
      return { text: `It’s a match with ${firstName}!`, to }
    case 'unmatch':
      return { text: `${firstName} ended your match`, to }
    case 'message':
      return { text: `${firstName} wrote to you`, to: `/chat/${username}` }
    case 'date':
      return { text: `${firstName} asked you out`, to: '/dates' }
    case 'date-changed':
      return { text: `${firstName} wants to change your date`, to: '/dates' }
    case 'date-accepted':
      return { text: `${firstName} said yes to your date`, to: '/dates' }
    case 'date-declined':
      return { text: `${firstName} said no to your date`, to: '/dates' }
    case 'date-cancelled':
      return { text: `${firstName} cancelled your date`, to: '/dates' }
  }
}
