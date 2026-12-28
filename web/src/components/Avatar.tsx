import { photoUrl } from '../api/profile'
import { Portrait, portraits } from '../mochi/Mochi'

/** Someone's profile picture, or one of the painted portraits: always the same one for the same person. */
export function Avatar({ username, photo, className = 'size-16' }: { username: string; photo: string; className?: string }) {
  if (photo) return <img src={photoUrl(photo)} alt="" loading="lazy" className={`blob aspect-square object-cover ${className}`} />
  const sum = [...username.toLowerCase()].reduce((total, letter) => total + letter.charCodeAt(0), 0)
  return (
    <span className={`blob grid aspect-square place-items-center bg-night-high ${className}`}>
      <Portrait name={portraits[sum % portraits.length]!} className="w-4/5" />
    </span>
  )
}
