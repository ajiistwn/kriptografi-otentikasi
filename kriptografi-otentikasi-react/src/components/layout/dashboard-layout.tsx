import { Outlet } from 'react-router-dom'
import AppSidebar from './app-sidebar'
import { Header } from './header'
import { cn } from '@/lib/utils'
import { SidebarProvider } from '@/components/ui/sidebar'

const DashboardLayout = () => {
  return (
    <div className="border-grid flex flex-1 flex-col">
      <SidebarProvider defaultOpen={true}>
        <AppSidebar />
        <div
          id="content"
          className={cn(
            'flex h-full w-full flex-col',
            'has-[div[data-layout=fixed]]:h-svh',
            'group-data-[scroll-locked=1]/body:h-full',
            'has-[data-layout=fixed]:group-data-[scroll-locked=1]/body:h-svh'
          )}
        >

          {/* settup all layouts */}
          <Header />
          <main id="main-content" className="flex h-full flex-1 flex-col p-4">
            <Outlet />
          </main>
        </div>
      </SidebarProvider>
    </div>
  )
}

export default DashboardLayout
