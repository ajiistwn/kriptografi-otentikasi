'use client'

import { HTMLAttributes, useRef, useState, useEffect } from 'react'
import { z } from 'zod'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { useNavigate } from 'react-router-dom'
import { useDispatch } from 'react-redux'
import axios, { AxiosError } from 'axios'
import { cn } from '@/lib/utils'
import { Button } from '@/components/ui/button'
import { Form, FormControl, FormField, FormItem, FormMessage } from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import { requestLoginOtp, verifyLoginOtp } from '@/services/auth-service'
import { useToast } from '@/hooks/use-toast'
import { loginSuccess } from '@/store/slices/authSlice'
import apiClient from '@/lib/axios'

const formSchema = z.object({
  OTP: z.string().length(6, {
    message: 'OTP harus 6 digit',
  }),
})

const formatTime = (seconds: number) => {
  const mins = Math.floor(seconds / 60)
  const secs = seconds % 60
  return `${mins.toString().padStart(2, '0')}:${secs.toString().padStart(2, '0')}`
}


type FormValues = z.infer<typeof formSchema>

export function OtpVerifyForm({ className, ...props }: HTMLAttributes<HTMLDivElement>) {
  const [isLoading, setIsLoading] = useState(false)
  const [isResendingOTP, setIsResendingOTP] = useState(false)
  const [errorMessage, setErrorMessage] = useState<string | null>(null)
  const navigate = useNavigate()
  const dispatch = useDispatch()
  const { toast } = useToast()
  const inputsRef = useRef<Array<HTMLInputElement | null>>([])

  // Timer state - Changed to 60 seconds
  const [timerActive, setTimerActive] = useState<boolean>(true)
  const [timeLeft, setTimeLeft] = useState<number>(60)

  const form = useForm<FormValues>({
    resolver: zodResolver(formSchema),
    defaultValues: { OTP: '' },
  })

  // Timer effect - Changed to 60 seconds
  useEffect(() => {
    if (timerActive && timeLeft > 0) {
      const interval = setInterval(() => {
        setTimeLeft((prevTime) => {
          const newTime = prevTime - 1
          if (newTime <= 0) {
            setTimerActive(false)
          }
          return newTime
        })
      }, 1000)

      return () => clearInterval(interval)
    }
  }, [timerActive, timeLeft])

  // Check session on mount
  useEffect(() => {
    const accessToken = localStorage.getItem('access_token')
    const otpToken = sessionStorage.getItem('login_otp_token')
    const tmpToken = sessionStorage.getItem('login_tmp_token')

    if (accessToken) {
      if (otpToken) {
        sessionStorage.removeItem('login_otp_token')
      }
      if (tmpToken) {
        sessionStorage.removeItem('login_tmp_token')
      }
      toast({
        title: 'Sudah Login',
        description: 'Anda sudah dalam keadaan login.',
      })
      navigate('/lingkungan')
      return
    }

    if (!otpToken || !tmpToken) {
      toast({
        title: 'Session Expired',
        description: 'Sesi login Anda telah kedaluwarsa. Silakan login kembali.',
      })
      navigate('/')
    }
  }, [navigate, toast])

  const handleResendOTP = async () => {
    setIsResendingOTP(true)

    const pendingTmpToken = sessionStorage.getItem('login_tmp_token')

    if (!pendingTmpToken) {
      toast({
        title: 'Session Expired',
        description: 'Sesi login Anda telah kedaluwarsa. Silakan login kembali.',
      })
      setErrorMessage('Session expired. Redirecting to login...')
      setTimeout(() => {
        navigate('/')
      }, 2000)
      setIsResendingOTP(false)
      return
    }

    try {
      const response = await requestLoginOtp({
        tmp_token: pendingTmpToken,
      })

      const { otp_token, tmp_token } = response

      sessionStorage.setItem('login_otp_token', otp_token)
      sessionStorage.setItem('login_tmp_token', tmp_token)
      form.reset({ OTP: '' })

      toast({
        title: 'OTP Sent',
        description: 'OTP baru telah dikirim ke email Anda.',
      })

      setTimeLeft(60) // Reset timer to 60 seconds
      setTimerActive(true)
    } catch (error) {
      let errorMsg = 'Gagal mengirim ulang OTP.'
      if (axios.isAxiosError(error)) {
        const axiosError = error as AxiosError<{ message?: string }>
        const serverMsg = axiosError.response?.data?.message
        toast({
          title: 'Session Expired',
          description: 'Sesi login Anda telah kedaluwarsa. Silakan login kembali.',
          variant: 'destructive',
        })
        sessionStorage.removeItem('login_otp_token')
        sessionStorage.removeItem('login_tmp_token')
        navigate('/')
      } else if (error instanceof Error) {
        setErrorMessage(error.message)
      }
    } finally {
      setIsResendingOTP(false)
    }
  }

  const otpValue = form.watch('OTP') || ''

  const handleChange = (value: string, index: number) => {
    if (!/^\d?$/.test(value)) return

    const otpArray = otpValue.split('')
    otpArray[index] = value

    const newOtp = otpArray.join('').slice(0, 6) // Changed to 6 digits
    form.setValue('OTP', newOtp, { shouldValidate: true })

    if (value && index < 5) { // Changed from 3 to 5
      inputsRef.current[index + 1]?.focus()
    }
  }

  const handleKeyDown = (e: React.KeyboardEvent<HTMLInputElement>, index: number) => {
    if (e.key === 'Backspace' && !otpValue[index] && index > 0) {
      inputsRef.current[index - 1]?.focus()
    }
  }

  const handlePaste = (e: React.ClipboardEvent<HTMLInputElement>) => {
    e.preventDefault()

    const pasted = e.clipboardData.getData('text').replace(/\D/g, '').slice(0, 6) // Changed to 6 digits

    if (!pasted) return

    form.setValue('OTP', pasted, { shouldValidate: true })

    const focusIndex = Math.min(pasted.length - 1, 5) // Changed from 3 to 5
    inputsRef.current[focusIndex]?.focus()
  }

  async function onSubmit(data: FormValues) {
    setIsLoading(true)
    setErrorMessage(null)

    const pendingOtpToken = sessionStorage.getItem('login_otp_token')
    const pendingTmpToken = sessionStorage.getItem('login_tmp_token')

    if (!pendingOtpToken || !pendingTmpToken) {
      setErrorMessage('Session expired. Redirecting to login...')
      setTimeout(() => {
        navigate('/')
      }, 2000)
      setIsLoading(false)
      return
    }

    try {
      const payload = {
        otp: data.OTP,
        otp_token: pendingOtpToken,
        tmp_token: pendingTmpToken,
      }

      const response = await verifyLoginOtp(payload)

      const accessToken = response.access_token
      const refreshToken = response.refresh_token

      if (!accessToken || accessToken.length === 0 || !refreshToken || refreshToken.length === 0) {
        toast({
          title: 'Verification Failed',
          description: 'Access token atau refresh token tidak ditemukan dalam respons.',
          variant: 'destructive',
        })
        throw new Error('Access token tidak ditemukan dalam respons')
      }

      toast({
        title: 'Verification Successful',
        description: 'OTP berhasil diverifikasi. Anda akan diarahkan ke halaman utama.',
      })

      localStorage.setItem('access_token', accessToken)
      localStorage.setItem('refresh_token', refreshToken)

      // Fetch user data after successful login
      let userId = null
      let userName = 'User'
      let userEmail = 'unknown@example.com'

      try {
        console.log('[OtpVerify] 🔍 Getting access_token from localStorage...')
        const savedToken = localStorage.getItem('access_token')
        console.log('[OtpVerify] 🔍 Token saved:', savedToken ? 'YES' : 'NO')

        console.log('[OtpVerify] 🔍 Fetching user data from /profil...')
        const userResponse = await apiClient.get('/profil')

        console.log('[OtpVerify] 📦 RAW Response:', userResponse)
        console.log('[OtpVerify] 📦 Response status:', userResponse.status)
        console.log('[OtpVerify] 📦 Response data:', userResponse.data)

        // Try to extract user data - might be nested or direct
        let userData = userResponse.data

        // If response is nested as { data: {...} }
        if (userData && userData.data && typeof userData.data === 'object') {
          console.log('[OtpVerify] 📦 Response was nested, extracting data field')
          userData = userData.data
        }

        console.log('[OtpVerify] 🔎 Final userData:', userData)
        console.log('[OtpVerify] 🔎 userData type:', typeof userData)
        console.log('[OtpVerify] 🔎 userData.id:', userData?.id)
        console.log('[OtpVerify] 🔎 userData.nama:', userData?.nama)
        console.log('[OtpVerify] 🔎 userData.email:', userData?.email)

        if (userData && userData.id) {
          userId = userData.id
          userName = userData.nama || userData.name || 'User'
          userEmail = userData.email || userEmail
          console.log('[OtpVerify] ✅ SUCCESS! Got user ID:', userId)
          console.log('[OtpVerify] ✅ User name:', userName)
          console.log('[OtpVerify] ✅ User email:', userEmail)
        } else {
          console.error('[OtpVerify] ❌ FAILED! userData missing id field')
          console.error('[OtpVerify] ❌ userData keys:', userData ? Object.keys(userData) : 'null')
        }
      } catch (userError) {
        console.error('[OtpVerify] ❌ ERROR: Failed to fetch user data')
        console.error('[OtpVerify] ❌ Error type:', (userError as any).constructor.name)
        console.error('[OtpVerify] ❌ Error message:', (userError as any)?.message)
        console.error('[OtpVerify] ❌ Error response status:', (userError as any)?.response?.status)
        console.error('[OtpVerify] ❌ Error response data:', (userError as any)?.response?.data)
        console.error('[OtpVerify] ❌ Full error:', userError)
      }

      // Validate admin_id before dispatch
      if (!userId || userId === 'unknown') {
        console.warn('[OtpVerify] ⚠️ No valid admin_id found! Using temp ID')
        toast({
          title: 'Warning',
          description: 'User ID tidak ditemukan. Fitur berita/agenda mungkin tidak berfungsi.',
          variant: 'destructive',
        })
      } else {
        // Store to localStorage as fallback
        localStorage.setItem('user_id', userId)
        localStorage.setItem(
          'user',
          JSON.stringify({ id: userId, name: userName, email: userEmail })
        )
        console.log('[OtpVerify] ✅ Saved user to localStorage')
      }

      // Dispatch loginSuccess to update Redux state
      dispatch(
        loginSuccess({
          user: {
            id: userId || 'unknown',
            name: userName,
            email: userEmail,
            role: 'admin',
          },
          token: accessToken,
        })
      )

      console.log('[OtpVerify] ✅ Redux state updated')

      sessionStorage.removeItem('login_otp_token')
      sessionStorage.removeItem('login_tmp_token')

      navigate('/profile')
    } catch (error) {
      toast({
        title: 'Verification Failed',
        description: 'Terjadi kesalahan saat verifikasi OTP. Silakan coba lagi.',
        variant: 'destructive',
      })

      let errorMsg = 'An unexpected error occurred during OTP verification.'
      if (axios.isAxiosError(error)) {
        const axiosError = error as AxiosError<{ message?: string }>
        errorMsg =
          axiosError.response?.data?.message || `Verification failed: ${axiosError.message}`
        if (axiosError.response?.status === 401) {
          setErrorMessage('OTP atau sesi tidak valid. Silakan minta OTP baru atau login kembali.')
        }
      } else if (error instanceof Error) {
        errorMsg = error.message
      }
      setErrorMessage(errorMsg)
    } finally {
      setIsLoading(false)
    }
  }

  return (
    <div className={cn('grid gap-6', className)} {...props}>
      {errorMessage && (
        <div className="rounded-md bg-destructive/15 p-3 text-sm text-destructive">
          {errorMessage}
        </div>
      )}

      <Form {...form}>
        <form onSubmit={form.handleSubmit(onSubmit)}>
          <div className="grid gap-4">
            {timeLeft > 0 ? (
              <>
                <FormField
                  control={form.control}
                  name="OTP"
                  render={({ field: { ...field } }) => (
                    <FormItem>
                      <div className="flex flex-wrap justify-center gap-2 md:flex-nowrap"> {/* Responsive layout */}
                        {[0, 1, 2, 3, 4, 5].map((index) => (
                          <FormControl key={index}>
                            <Input
                              {...field}
                              ref={(el) => {
                                inputsRef.current[index] = el
                              }}
                              type="text"
                              inputMode="numeric"
                              maxLength={1}
                              placeholder="0"
                              value={otpValue[index] || ''}
                              onChange={(e) => handleChange(e.target.value, index)}
                              onKeyDown={(e) => handleKeyDown(e, index)}
                              onPaste={handlePaste}
                              className="h-14 w-10 text-center text-2xl md:h-16 md:w-14 lg:w-13 lg:h-14" // Responsive sizing
                              disabled={isLoading}
                            />
                          </FormControl>
                        ))}
                      </div>
                      <div className="flex justify-between mt-2">
                        <FormMessage />
                        <span className="text-sm text-muted-foreground">
                          Berlaku: {formatTime(timeLeft)}
                        </span>
                      </div>
                    </FormItem>
                  )}
                />

                <Button
                  type="submit"
                  disabled={isLoading || !form.formState.isValid || timeLeft === 0}
                  className="mt-2"
                >
                  {isLoading ? 'Memverifikasi...' : 'Verifikasi OTP'}
                </Button>
              </>
            ) : (
              <div className="space-y-4">
                <p className="text-center text-sm text-muted-foreground">
                  Waktu verifikasi telah habis. Silakan minta kode OTP baru.
                </p>
                <Button
                  onClick={handleResendOTP}
                  disabled={isLoading}
                  variant="outline"
                  className="w-full"
                >
                  {isLoading ? 'Mengirim...' : 'Kirim Ulang OTP'}
                </Button>
              </div>
            )}
          </div>
        </form>
      </Form>
    </div>
  )
}