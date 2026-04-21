import { IUser } from '@/types/auth-type'
import { createSlice, PayloadAction } from '@reduxjs/toolkit'

interface AuthState {
  isAuthenticated: boolean
  user: IUser | null
  loading: boolean
  error: string | null
  token: string | null
}

const initialState: AuthState = {
  isAuthenticated: false,
  user: null,
  loading: false,
  error: null,
  token: localStorage.getItem('auth_token') || null,
}

const authSlice = createSlice({
  name: 'auth',
  initialState,
  reducers: {
    setLoading: (state: AuthState, action: PayloadAction<boolean>) => {
      state.loading = action.payload
    },
    setError: (state: AuthState, action: PayloadAction<string | null>) => {
      state.error = action.payload
    },
    loginSuccess: (state: AuthState, action: PayloadAction<{ user: IUser; token: string }>) => {
      state.isAuthenticated = true
      state.user = action.payload.user
      state.token = action.payload.token
      state.error = null
      localStorage.setItem('auth_token', action.payload.token)
    },
    registerSuccess: (state: AuthState, action: PayloadAction<{ user: IUser; token: string }>) => {
      state.isAuthenticated = true
      state.user = action.payload.user
      state.token = action.payload.token
      state.error = null
      localStorage.setItem('auth_token', action.payload.token)
    },
    logout: (state: AuthState) => {
      state.isAuthenticated = false
      state.user = null
      state.token = null
      state.error = null
      localStorage.removeItem('auth_token')
    },
    setUser: (state: AuthState, action: PayloadAction<IUser>) => {
      state.user = action.payload
    },
  },
})

export const { setLoading, setError, loginSuccess, registerSuccess, logout, setUser } =
  authSlice.actions
export default authSlice.reducer
