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
  }
}
