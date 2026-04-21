import type { RootState, AppDispatch } from "@/store"
import { useDispatch, useSelector, TypedUseSelectorHook } from "react-redux"

/**
 * Pre-typed `useDispatch` hook for Redux
 * Use this instead of `useDispatch` to get proper typing
 */
export const useAppDispatch = () => useDispatch<AppDispatch>()

/**
 * Pre-typed `useSelector` hook for Redux
 * Use this instead of `useSelector` to get proper typing
 */
export const useAppSelector: TypedUseSelectorHook<RootState> = useSelector
