import { createContext, use } from 'react'
import type { Someone } from './engine'

/** Opens the question before a call. */
export const CallContext = createContext<(who: Someone) => void>(() => {})
export const useCall = () => use(CallContext)
