import { Card } from '@/components/ui/card'
import { OtpVerifyForm } from './components/login-otp-verify-form'

export default function OtpVerifyPage() {
  return (
    <Card className="p-6">
      <div className="mb-2 flex flex-col space-y-2 text-left">
        <h1 className="text-md font-semibold tracking-tight">OTP Verify</h1>
        <p className="text-muted-foreground text-sm">Enter your OTP to verify your account.</p>
      </div>
      <OtpVerifyForm />
    </Card>
  )
}
