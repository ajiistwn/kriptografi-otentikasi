import { HTMLAttributes, useEffect, useState } from 'react'
import { z } from 'zod'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { Link, useNavigate } from 'react-router-dom'
import { login } from '@/services/auth-service'
import { cn } from '@/lib/utils'
import { Button } from '@/components/ui/button'
import {
  Form,
  FormControl,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import { PasswordInput } from '@/components/password-input'
import { useToast } from '@/hooks/use-toast'

const formSchema = z.object({
  email: z
    .string()
    .min(1, { message: 'Masukkan email Anda' })
    .email({ message: 'Email tidak valid' }),
  password: z
    .string()
    .min(1, { message: 'Masukkan kata sandi Anda' })
    .min(8, { message: 'Kata sandi minimal 8 karakter' }),
})

type FormValues = z.infer<typeof formSchema>

export function UserAuthForm({ className, ...props }: HTMLAttributes<HTMLDivElement>) {
  const navigate = useNavigate()
  const { toast } = useToast()
  const [isLoading, setIsLoading] = useState(false)
  const [isGoogleLoading, setIsGoogleLoading] = useState(false)

  const form = useForm<FormValues>({
    resolver: zodResolver(formSchema),
    defaultValues: {
      email: '',
      password: '',
    },
  })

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
      navigate('/profile')
      return
    }

    if (otpToken && tmpToken && !accessToken) {
      toast({
        title: 'Lanjutkan Verifikasi OTP',
        description: 'Silakan lanjutkan ke verifikasi OTP.',
      })
      navigate('/otp-verify')
    }
  }, [navigate, toast])

  async function onSubmit(data: FormValues) {
    setIsLoading(true)
    try {
      const result = await login(data)

      // ✅ Simpan tokens untuk verifikasi OTP
      sessionStorage.setItem('login_otp_token', result.otp_token)
      sessionStorage.setItem('login_tmp_token', result.tmp_token)

      toast({
        title: 'Login Berhasil',
        description: 'Silakan lanjutkan ke verifikasi OTP.',
      })
      navigate('/otp-verify')
    } catch (err: any) {
      console.error('Login failed:', err)
      const message = err.response?.data?.message || err.message || 'Email atau password salah'
      toast({
        title: 'Login Gagal',
        description: message,
        variant: 'destructive',
      })
    } finally {
      setIsLoading(false)
    }
  }

  const handleGoogleLogin = () => {
    setIsGoogleLoading(true)
    toast({
      title: 'Google Login',
      description: 'Google login belum tersedia.',
      variant: 'destructive',
    })
    setIsGoogleLoading(false)
  }

  return (
    <div className={cn('grid gap-6', className)} {...props}>
      <Form {...form}>
        <form onSubmit={form.handleSubmit(onSubmit)}>
          <div className="grid gap-4">
            <FormField
              control={form.control}
              name="email"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>Email</FormLabel>
                  <FormControl>
                    <Input placeholder="name@example.com" autoComplete="email" {...field} />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />

            <FormField
              control={form.control}
              name="password"
              render={({ field }) => (
                <FormItem>
                  <div className="flex items-center justify-between">
                    <FormLabel>Password</FormLabel>
                    <Link
                      to="/forgot-password"
                      className="text-muted-foreground text-sm hover:opacity-75"
                    >
                      Lupa password?
                    </Link>
                  </div>
                  <FormControl>
                    <PasswordInput
                      placeholder="********"
                      autoComplete="current-password"
                      {...field}
                    />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />

            <Button disabled={isLoading} >
              {isLoading ? 'Memproses...' : 'Login'}
            </Button>
          </div>
        </form>
      </Form>


      {/* Google Login Button */}

    </div>
  )
}
