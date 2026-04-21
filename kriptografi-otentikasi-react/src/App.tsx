
import { Toaster } from "@/components/ui/toaster"
// Pages
import LoginPage from '@/pages/auth/login/login-page'
import RegisterPage from '@/pages/auth/register/register-page'
import OtpVerifyPage from '@/pages/auth/login-otp-verify/login-otp-verify-page'
import RegisterOtpVerifyPage from '@/pages/auth/register-otp-verify/register-otp-verify-page'
import ProfilePage from "./pages/profile/profile"

import { RootState } from '@/store'
import { useSelector } from 'react-redux'
import { BrowserRouter as Router, Routes, Route, Navigate } from 'react-router-dom'
import { useState } from 'react'
// Layout
import AuthLayout from '@/components/layout/auth-layout'
// import DashboardLayout from '@/components/layout/dashboard-layout'
import { ThemeProvider } from '@/components/theme-provider'
import SearchProvider from '@/components/search-provider'


interface ProtectedRouteProps {
  children: React.ReactNode
}

const ProtectedRoute = ({ children }: ProtectedRouteProps) => {
  // Check localStorage untuk access_token (dari OTP verification)
  const accessToken = localStorage.getItem('access_token')

  // Fallback ke Redux state untuk backward compatibility
  const { isAuthenticated } = useSelector((state: RootState) => state.auth)

  if (!accessToken && !isAuthenticated) {
    return <Navigate to="/login" replace />
  }

  return <>{children}</>
}

function App() {
  const [open, setOpen] = useState(false)

  return (
    <Router>
      <ThemeProvider>
        <SearchProvider value={{ open, setOpen }}>
          <Routes>


            {/* Auth Routes */}
            <Route element={<AuthLayout />}>
              <Route path="/" element={<LoginPage />} />
              <Route path="/register" element={<RegisterPage />} />
              <Route path="/otp-verify" element={<OtpVerifyPage />} />
              <Route path="/register/otp-verify" element={<RegisterOtpVerifyPage />} />
            </Route>

            {/* <Route element={<ProtectedRoute />}> */}
            {/* Dashboard Routes */}
            <Route path="/profile" element={<ProfilePage />} />
            {/* </Route> */}



          </Routes>
        </SearchProvider>
      </ThemeProvider>
      <Toaster />
    </Router>
  )
}

export default App
