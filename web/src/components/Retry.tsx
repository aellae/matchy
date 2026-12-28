import type { ApiError } from '../api/client'
import { Button } from './Button'
import { Notice } from './Notice'

/** For a page that couldn't load. */
export const Retry = ({ error, onRetry }: { error: ApiError; onRetry: () => void }) => (
  <>
    <Notice kind="problem">{error.message}</Notice>
    <Button look="quiet" className="self-center" onClick={onRetry}>
      Try again
    </Button>
  </>
)
