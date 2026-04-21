import { HTMLAttributes, useState, useEffect } from 'react'
import { z } from 'zod'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { useNavigate, Link } from 'react-router-dom'
import { register } from '@/services/auth-service'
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

const formSchema = z
  .object({
    email: z
      .string()
      .min(1, 'Email wajib diisi')
      .email('Format email tidak valid'),
    nama: z.string().min(1, 'Nama wajib diisi'),
    password: z.string().min(8, 'Password minimal 8 karakter'),
    confirmPassword: z.string(),
  })
  .refine((data) => data.password === data.confirmPassword, {
    message: 'Password tidak cocok',
    path: ['confirmPassword'],
  })

type FormValues = z.infer<typeof formSchema>

export function RegisterForm({
  className,
  ...props
}: HTMLAttributes<HTMLDivElement>) {
  const navigate = useNavigate()
  const { toast } = useToast()
  const [isLoading, setIsLoading] = useState(false)

  const form = useForm<FormValues>({
    resolver: zodResolver(formSchema),
    defaultValues: {
      email: '',
      nama: '',
      password: '',
      confirmPassword: '',
    },
  })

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

    if (otpToken && tmpToken && !accessToken) {
      toast({
        title: 'Lanjutkan Verifikasi OTP',
        description: 'Silakan lanjutkan ke verifikasi OTP.',
      })
      navigate('/register/otp-verify')
    }
  }, [navigate, toast])

  async function onSubmit(data: FormValues) {
    setIsLoading(true)

    try {
      const result = await register({
        email: data.email,
        nama: data.nama,
        password: data.password,
      })
      // Simpan tokens untuk verifikasi OTP
      sessionStorage.setItem('register_otp_token', result.otp_token)
      sessionStorage.setItem('register_tmp_token', result.tmp_token)
      toast({
        title: 'Pendaftaran Berhasil',
        description: 'Silakan verifikasi OTP yang telah dikirim ke email Anda.',
      })

      navigate('/register/otp-verify')
    } catch (err: any) {
      console.error('Registration error:', err)
      const message =
        err.response?.data?.message || err.message || 'Gagal terhubung ke server'
      toast({
        title: 'Pendaftaran Gagal',
        description: message,
        variant: 'destructive',
      })
    } finally {
      setIsLoading(false)
    }
  }

  return (
    <div className={cn('grid gap-6', className)} {...props}>
      <Form {...form}>
        <form onSubmit={form.handleSubmit(onSubmit)}>
          <div className="grid gap-4">
            <FormField
              control={form.control}
              name="nama"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>Nama</FormLabel>
                  <FormControl>
                    <Input placeholder="John Doe" {...field} />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />
            <FormField
              control={form.control}
              name="email"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>Email</FormLabel>
                  <FormControl>
                    <Input placeholder="name@example.com" type="email" {...field} />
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
                  <FormLabel>Password</FormLabel>
                  <FormControl>
                    <PasswordInput placeholder="••••••••" {...field} />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />
            <FormField
              control={form.control}
              name="confirmPassword"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>Konfirmasi Password</FormLabel>
                  <FormControl>
                    <PasswordInput placeholder="••••••••" {...field} />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />

            <Button disabled={isLoading}>
              {isLoading ? 'Memproses...' : 'Daftar'}
            </Button>
          </div>
        </form>
      </Form>
    </div>
  )
}
