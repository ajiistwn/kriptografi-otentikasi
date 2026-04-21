'use client'
import { DynamicNavGroup } from './dynamic-nav-group'; // Ganti dengan nama file kamu
import { NavUser } from './nav-user'
import { useEffect, useState } from 'react'
import { getUserData } from '@/services/profile-service'
import { useLocation } from 'react-router-dom';
import {
  Sidebar,
  SidebarContent,
  SidebarFooter,
  SidebarHeader,
  SidebarRail,
} from '@/components/ui/sidebar'

type ProfileResponse = {
  id: string
  nama: string
  email: string
  foto?: string
}



const AppSidebar = () => {
  const location = useLocation()
  const [profile, setProfile] = useState<ProfileResponse | null>(null)

  // Ekstrak ID lingkungan
  const environmentId = location.pathname.match(/\/lingkungan\/([^\/\?]+)/)?.[1];

  async function fetchProfile() {
    try {
      const profileData = await getUserData()
      setProfile({
        id: profileData.id,
        nama: profileData.name || '',
        email: profileData.email,
        // foto: profileData.photo || profileData.image,
      })
    } catch (error) {
      console.error("Error fetching profile:", error)
    }
  }

  useEffect(() => {
    fetchProfile()
  }, [])

  useEffect(() => {
    fetchProfile()
  }, [])

  return (
    <div className="relative">
      <Sidebar collapsible="icon">
        <SidebarHeader>
          <div className="flex items-center gap-3 group-data-[collapsible=icon]:px-1 group-data-[collapsible=icon]:ms-0 ms-2 mt-3">
            <div className="flex h-9 w-9 items-center justify-center rounded-md bg-primary text-primary-foreground  group-data-[collapsible=icon]:h-6 group-data-[collapsible=icon]:w-6 group-data-[collapsible=icon]:transition-all group-data-[collapsible=icon]:shrink-0 group-data-[collapsible-900">
              <img src="/images/Logo KATA.png" alt="Logo KawasanKita" width={100} height={100} className="object-contain" />
            </div>
            <div className="flex flex-col leading-tight group-data-[collapsible=icon]:hidden">
              <span className="text-sm font-semibold">Kawasan Kita</span>
              <span className="text-xs text-muted-foreground">Admin Dashboard</span>
            </div>
          </div>
        </SidebarHeader>
        <SidebarContent>
          {/* Gunakan satu komponen untuk semua skenario */}
          <DynamicNavGroup environmentId={environmentId} environmentName="Nama Lingkungan" />
        </SidebarContent>
        <SidebarFooter>
          {/* {profile ? <NavUser user={profile} /> : null} */}
        </SidebarFooter>
        <SidebarRail />
      </Sidebar>
    </div>
  )
}

export default AppSidebar