import { Card } from '@/components/ui/card'
import { RegisterOtpVerifyForm } from './components/register-otp-verify-form'


export default function RegisterOtpVerifyPage() {
  return (
    <Card className="border border-slate-200 bg-white p-8 shadow-lg dark:border-slate-700 dark:bg-slate-900">
      <div className="mb-6 flex flex-col space-y-2 text-left">
        <h1 className="text-2xl font-bold tracking-tight text-slate-900 dark:text-white">
          Verifikasi OTP Pendaftaran
        </h1>
        <p className="text-slate-600 dark:text-slate-400 text-sm">
          Masukkan kode OTP yang telah dikirim ke email Anda untuk menyelesaikan pendaftaran.
        </p>
      </div>
      <RegisterOtpVerifyForm />
    </Card>
  )
}

