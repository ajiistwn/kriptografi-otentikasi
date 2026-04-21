import apiClient from '../lib/axios'

export type RegisterRequest = {
  email: string
  nama: string
  password: string
}

export type LoginRequest = {
  email: string
  password: string
}

export type MustVerifyOtpResponse = {
  otp_token: string
  tmp_token: string
}

export type RequestOtpRequest = {
  tmp_token: string
}

export type VerifyOtpRequest = {
  otp: string
  otp_token: string
  tmp_token: string
}

export type VerifyOtpLoginResponse = {
  access_token: string
  refresh_token: string
}

export async function register(data: RegisterRequest): Promise<MustVerifyOtpResponse> {
  const response = await apiClient.post('/auth/register', data) // ✅
  return response.data
}

// src/lib/api/authApi.ts
export async function verifyRegisterOtp(data: VerifyOtpRequest): Promise<void> {
  await apiClient.post('/auth/register/otp/verify', data) // ✅
}

export async function requestRegisterOtp(data: RequestOtpRequest): Promise<MustVerifyOtpResponse> {
  const response = await apiClient.post('/auth/register/otp/resend', data)
  return response.data
}

export async function login(data: LoginRequest): Promise<MustVerifyOtpResponse> {
  // console.log('📤 Sending login request to /auth/login with:', data)
  const response = await apiClient.post('/auth/login', data)
  // console.log('✅ Login response:', response.data)
  return response.data
}

export async function verifyLoginOtp(data: VerifyOtpRequest): Promise<VerifyOtpLoginResponse> {
  // console.log("Verifying OTP with data:", data);
  const response = await apiClient.post('/auth/login/otp/verify', data)

  return response.data
}

export async function requestLoginOtp(
  data: RequestOtpRequest // Misalnya: { email: string; password: string; }
): Promise<MustVerifyOtpResponse> {
  // Sesuaikan dengan tipe respon sebenarnya dari API
  const response = await apiClient.post('/auth/login/otp/resend', data)
  // console.log("requestLoginOtp:", data) ;
  return response.data
}

export async function logout(): Promise<{ success: boolean; error?: string }> {
  try {
    await apiClient.post('/auth/logout')
    localStorage.removeItem('access_token')
    localStorage.removeItem('refresh_token')
    sessionStorage.clear()
    return { success: true }
  } catch (error: unknown) {
    const errorMessage =
      error instanceof Error && 'response' in error
        ? (error.response as any)?.data?.message || 'Gagal logout'
        : 'Gagal logout'
    return { success: false, error: errorMessage }
  }
}
