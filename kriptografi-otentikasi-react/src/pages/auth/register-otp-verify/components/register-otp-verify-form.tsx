'use client'

import { HTMLAttributes, useRef, useState, useEffect } from 'react'
import { z } from 'zod'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { useNavigate } from 'react-router-dom'
import { useToast } from '@/hooks/use-toast'
import { cn } from '@/lib/utils'
import { Button } from '@/components/ui/button'
import {
  Form,
  FormControl,
  FormField,
  FormItem,
  FormMessage,
} from '@/components/ui/form'
import { Input } from '@/components/ui/input'

// Import API functions (assuming they're in the same file or properly exported)
import {
  verifyRegisterOtp,
  requestRegisterOtp,
  MustVerifyOtpResponse,

} from '@/services/auth-service'

const formSchema = z.object({
  OTP: z.string().length(6, {
    message: 'OTP harus 6 digit',
  }),
})

type FormValues = z.infer<typeof formSchema>

export function RegisterOtpVerifyForm({
  className,
  ...props
}: HTMLAttributes<HTMLDivElement>) {
  const [isLoading, setIsLoading] = useState(false)
  const [errorMessage, setErrorMessage] = useState<string | null>(null)
  const [timeLeft, setTimeLeft] = useState(60)
  const [isResendEnabled, setIsResendEnabled] = useState(false)
  const navigate = useNavigate()
  const { toast } = useToast()
  const inputsRef = useRef<Array<HTMLInputElement | null>>([])

  const form = useForm<FormValues>({
    resolver: zodResolver(formSchema),
    defaultValues: { OTP: '' },
  })

  // Initialize countdown timer
  useEffect(() => {
    const otpToken = sessionStorage.getItem('register_otp_token')
    const tmpToken = sessionStorage.getItem('register_tmp_token')

    // Check if session is valid
    if (!otpToken || !tmpToken) {
      toast({
        title: 'Sesi Kadaluwarsa',
        description: 'Sesi pendaftaran Anda telah kedaluwarsa. Silakan daftar kembali.',
        variant: 'destructive',
      })
      navigate('/register')
      return
    }

    // Initialize countdown
    const timer = setInterval(() => {
      setTimeLeft(prev => {
        if (prev <= 1) {
          clearInterval(timer)
          setIsResendEnabled(true)
          return 0
        }
        return prev - 1
      })
    }, 1000)

    return () => clearInterval(timer)
  }, [navigate, toast])

  useEffect(() => {
    const accessToken = localStorage.getItem('access_token')
    const otpToken = sessionStorage.getItem('register_otp_token')
    const tmpToken = sessionStorage.getItem('register_tmp_token')

    if (accessToken) {
      if (otpToken) {
        sessionStorage.removeItem('register_otp_token')
      }
      if (tmpToken) {
        sessionStorage.removeItem('register_tmp_token')
      }
      toast({
        title: 'Sudah Login',
        description: 'Anda sudah dalam keadaan login.',
      })
      navigate('/profile')
      return
    }
  }, [navigate, toast])

  // Format time as MM:SS
  const formatTime = (seconds: number) => {
    const mins = Math.floor(seconds / 60)
    const secs = seconds % 60
    return `${mins.toString().padStart(2, '0')}:${secs.toString().padStart(2, '0')}`
  }

  // Handle OTP resend
  const handleResendOtp = async () => {
    setIsLoading(true)
    setErrorMessage(null)

    try {
      const tmpToken = sessionStorage.getItem('register_tmp_token')
      if (!tmpToken) {
        throw new Error('Session expired')
      }

      const response: MustVerifyOtpResponse = await requestRegisterOtp({
        tmp_token: tmpToken
      })

      // Update tokens in session storage
      sessionStorage.setItem('register_otp_token', response.otp_token)
      sessionStorage.setItem('register_tmp_token', response.tmp_token)

      // Reset countdown
      setTimeLeft(60)
      setIsResendEnabled(false)
      form.reset({ OTP: '' })

      toast({
        title: 'OTP Terkirim',
        description: 'Kode verifikasi baru telah dikirim ke email Anda',
      })
    } catch (error) {
      // Hapus token jika pengiriman ulang gagal
      sessionStorage.removeItem('register_otp_token')
      sessionStorage.removeItem('register_tmp_token')

      toast({
        title: 'Gagal Mengirim Ulang OTP',
        description: 'Sesi pendaftaran telah kedaluwarsa. Silakan daftar kembali.',
        variant: 'destructive',
      })

      // Arahkan ke halaman root
      navigate('/register')
    } finally {
      setIsLoading(false)
    }
  }

  const otpValue = form.watch('OTP') || ''

  const handleChange = (value: string, index: number) => {
    if (!/^\d?$/.test(value)) return

    const otpArray = otpValue.split('')
    otpArray[index] = value

    const newOtp = otpArray.join('').slice(0, 6)
    form.setValue('OTP', newOtp, { shouldValidate: true })

    if (value && index < 5) {
      inputsRef.current[index + 1]?.focus()
    }
  }

  const handleKeyDown = (
    e: React.KeyboardEvent<HTMLInputElement>,
    index: number
  ) => {
    if (e.key === 'Backspace' && !otpValue[index] && index > 0) {
      inputsRef.current[index - 1]?.focus()
    }
  }

  const handlePaste = (e: React.ClipboardEvent<HTMLInputElement>) => {
    e.preventDefault()

    const pasted = e.clipboardData.getData('text').replace(/\D/g, '').slice(0, 6)

    if (!pasted) return

    form.setValue('OTP', pasted, { shouldValidate: true })

    const focusIndex = Math.min(pasted.length - 1, 5)
    inputsRef.current[focusIndex]?.focus()
  }

  async function onSubmit(data: FormValues) {
    if (timeLeft === 0) {
      toast({
        title: 'OTP Kadaluwarsa',
        description: 'Waktu verifikasi telah habis. Silakan minta OTP baru.',
        variant: 'destructive',
      })
      return
    }

    setIsLoading(true)
    setErrorMessage(null)

    const pendingOtpToken = sessionStorage.getItem('register_otp_token')
    const pendingTmpToken = sessionStorage.getItem('register_tmp_token')

    if (!pendingOtpToken || !pendingTmpToken) {
      setErrorMessage('Sesi kadaluwarsa. Mengarahkan ke halaman pendaftaran...')
      setTimeout(() => {
        navigate('/register')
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

      const response = await verifyRegisterOtp(payload)

      toast({
        title: 'Verifikasi Berhasil',
        description: 'OTP berhasil diverifikasi. Silakan login dengan akun Anda.',
      })

      sessionStorage.removeItem('register_otp_token')
      sessionStorage.removeItem('register_tmp_token')

      navigate('/')

    } catch (error) {
      toast({
        title: 'Verifikasi Gagal',
        description: 'Kode OTP tidak valid atau telah kadaluwarsa',
        variant: 'destructive',
      })

      let errorMsg = 'Terjadi kesalahan saat verifikasi OTP'
      if (error instanceof Error) {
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
                  onClick={handleResendOtp}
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