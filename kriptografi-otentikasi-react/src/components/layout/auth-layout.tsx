import { Outlet } from 'react-router-dom'

const AuthLayout = () => {
  return (
    <div className="bg-primary-foreground container grid h-svh flex-col items-center justify-center lg:max-w-none lg:px-0">
      <div className="mx-auto flex w-full flex-col justify-center space-y-2 sm:w-[480px] lg:p-8">
        <div className="mb-4 flex items-center justify-center">
        </div>
        <Outlet />
      </div>
    </div>
  )
}

export default AuthLayout
