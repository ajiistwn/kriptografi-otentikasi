// src/types/auth.ts

export interface IUser {
  id: string
  name?: string
  nama?: string
  email: string
  avatar?: string
  foto?: string
  telepon?: string | null
  role?: string
  created_at?: string
  updated_at?: string
  createdAt?: string
  updatedAt?: string
}

export interface SessionData {
  token: string
  // Jika Anda ingin tambahkan data user (opsional)
  userId?: string
  email?: string
  role?: string
}

export type LoginRequest = {
  email: string
  password: string
}

export type LoginResponse = {
  otp_token: string
}

export type VerifyLoginOtpRequest = {
  otp: string
  otp_token: string
}
