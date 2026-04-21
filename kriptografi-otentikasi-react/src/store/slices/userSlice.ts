import { IUser } from '@/types/auth-type'
import { createSlice, PayloadAction } from '@reduxjs/toolkit'

interface UserState {
  profile: IUser | null
  loading: boolean
  error: string | null
}

const initialState: UserState = {
  profile: null,
  loading: false,
  error: null,
}

const userSlice = createSlice({
  name: 'user',
  initialState,
  reducers: {
    setLoading: (state: UserState, action: PayloadAction<boolean>) => {
      state.loading = action.payload
    },
    setError: (state: UserState, action: PayloadAction<string | null>) => {
      state.error = action.payload
    },
    setProfile: (state: UserState, action: PayloadAction<IUser>) => {
      state.profile = action.payload
    },
    clearError: (state: UserState) => {
      state.error = null
    },
  },
})

export const { setLoading, setError, setProfile, clearError } = userSlice.actions
export default userSlice.reducer
