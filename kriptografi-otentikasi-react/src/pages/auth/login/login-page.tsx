import { Link } from 'react-router-dom'
import { Card } from '@/components/ui/card'
import { UserAuthForm } from './components/user-auth-form'

export default function LoginPage() {
  return (
    <Card className="p-6">
      <div className="flex flex-col space-y-2 text-left">
        <h1 className="text-2xl font-semibold tracking-tight">Masuk ke Akun</h1>

        <p className="text-muted-foreground text-sm">
          masukkan email dan kata sandi Anda <br />
          untuk masuk ke akun Anda
        </p>
      </div>
      <UserAuthForm />
      <p className="text-muted-foreground mt-4 px-8 text-center text-sm">
        Belum punya akun?{' '}
        <Link to="/register" className="hover:text-primary underline underline-offset-4">
          Daftar
        </Link>
        .
      </p>
      <p className="text-muted-foreground mt-4 px-8 text-center text-sm">
        Dengan menekan tombol masuk, Anda menyetujui{' '}
        <a href="/terms" className="hover:text-primary underline underline-offset-4">
          Syarat & Ketentuan
        </a>{' '}
        dan{' '}
        <a href="/privacy" className="hover:text-primary underline underline-offset-4">
          Kebijakan Privasi
        </a>
        .
      </p>
    </Card>
  )
}
