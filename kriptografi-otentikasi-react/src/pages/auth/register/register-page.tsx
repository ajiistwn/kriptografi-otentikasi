import { Link } from 'react-router-dom'
import { Card } from '@/components/ui/card'
import { RegisterForm } from './components/register-form'

export default function RegisterPage() {
  return (
    <Card className="border border-slate-200 bg-white p-8 shadow-lg dark:border-slate-700 dark:bg-slate-900">
      <div className="mb-6 flex flex-col space-y-2 text-left">
        <h1 className="text-3xl font-bold tracking-tight text-slate-900 dark:text-white">
          Buat Akun Baru
        </h1>
        <p className="text-slate-600 dark:text-slate-400 text-sm">
          Masukkan email dan kata sandi untuk membuat akun. <br />
          Sudah punya akun?{' '}
          <Link
            to="/login"
            className="hover:text-primary underline underline-offset-4"
          >
            Masuk
          </Link>
        </p>
      </div>

      <RegisterForm />
      <p className="text-slate-600 dark:text-slate-400 mt-4 px-2 text-center text-sm">
        Sudah punya akun?{' '}
        <Link
          to="/"
          className="hover:text-primary underline underline-offset-4"
        >
          Login
        </Link>
        .
      </p>
      <p className="text-slate-600 dark:text-slate-400 mt-4 px-2 text-center text-xs">
        Dengan membuat akun, Anda menyetujui{' '}
        <a
          href="/terms"
          className="hover:text-primary underline underline-offset-4"
        >
          Syarat & Ketentuan
        </a>{' '}
        serta{' '}
        <a
          href="/privacy"
          className="hover:text-primary underline underline-offset-4"
        >
          Kebijakan Privasi
        </a>
        .
      </p>
    </Card>
  )
}
