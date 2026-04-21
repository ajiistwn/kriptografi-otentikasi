'use client'

import { useState, useEffect } from 'react'
import { useNavigate } from 'react-router-dom'
import { LogOut, Settings, MoreVertical } from 'lucide-react'
import { useAppSelector, useAppDispatch } from '@/hooks/useRedux'
import { useToast } from '@/hooks/use-toast'
import { logout } from '@/services/auth-service'
import { getUserData } from '@/services/profile-service'
import { setProfile } from '@/store/slices/userSlice'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar'
import { Button } from '@/components/ui/button'

export function SidebarProfile() {
  const navigate = useNavigate()
  const { toast } = useToast()
  const dispatch = useAppDispatch()
  const profile = useAppSelector((s) => s.user.profile)
  const [isLoggingOut, setIsLoggingOut] = useState(false)
  const [isLoadingProfile, setIsLoadingProfile] = useState(true)

  console.log('[SidebarProfile] Profile data:', profile)

  // Load profile data on mount
  useEffect(() => {
    const loadProfile = async () => {
      try {
        setIsLoadingProfile(true)
        const data = await getUserData()
        if (data) {
          dispatch(setProfile(data as any))
          console.log('[SidebarProfile] Profile loaded:', data)
        }
      } catch (error) {
        console.error('[SidebarProfile] Error loading profile:', error)
      } finally {
        setIsLoadingProfile(false)
      }
    }

    if (!profile) {
      loadProfile()
    } else {
      setIsLoadingProfile(false)
    }
  }, [profile, dispatch])

  const handleLogout = async () => {
    try {
      setIsLoggingOut(true)
      const result = await logout()

      if (result.success) {
        toast({
          title: 'Berhasil',
          description: 'Anda telah logout',
        })
        setTimeout(() => {
          navigate('/')
        }, 1000)
      } else {
        toast({
          title: 'Gagal',
          description: result.error || 'Gagal logout',
          variant: 'destructive',
        })
      }
    } catch (error) {
      console.error('Logout error:', error)
      toast({
        title: 'Gagal',
        description: 'Terjadi kesalahan saat logout',
        variant: 'destructive',
      })
    } finally {
      setIsLoggingOut(false)
    }
  }

  // Get user info from localStorage as fallback
  const getDefaultProfile = () => {
    try {
      const userData = localStorage.getItem('user')
      if (userData) {
        return JSON.parse(userData)
      }
    } catch (e) {
      console.error('Error parsing user from localStorage:', e)
    }
    return null
  }

  const displayProfile = profile || getDefaultProfile()

  // Show loading until we either get profile data or timeout
  if (!displayProfile && isLoadingProfile) {
    return (
      <div className="flex items-center justify-between gap-2 p-2 rounded-lg">
        <div className="flex items-center gap-3">
          <Avatar className="h-9 w-9">
            <AvatarFallback className="bg-sidebar-primary text-sidebar-primary-foreground text-xs font-semibold">
              A
            </AvatarFallback>
          </Avatar>
          <div className="text-sm">
            <p className="font-medium">Loading...</p>
            <p className="text-xs text-muted-foreground">Memuat profil</p>
          </div>
        </div>
      </div>
    )
  }

  // If still no profile after loading, show default
  if (!displayProfile) {
    return (
      <div className="flex items-center justify-between gap-2 p-2 rounded-lg">
        <div className="flex items-center gap-3">
          <Avatar className="h-9 w-9">
            <AvatarFallback className="bg-sidebar-primary text-sidebar-primary-foreground text-xs font-semibold">
              A
            </AvatarFallback>
          </Avatar>
          <div className="text-sm">
            <p className="font-medium">Admin</p>
            <p className="text-xs text-muted-foreground">user@example.com</p>
          </div>
        </div>
        <DropdownMenu>
          <DropdownMenuTrigger asChild>
            <Button variant="ghost" size="sm" className="h-8 w-8 p-0 hover:bg-sidebar-accent">
              <MoreVertical className="h-4 w-4" />
            </Button>
          </DropdownMenuTrigger>
          <DropdownMenuContent align="end" className="w-48">
            <DropdownMenuLabel>Akun</DropdownMenuLabel>
            <DropdownMenuSeparator />
            <DropdownMenuItem
              onClick={() => navigate('/settings')}
              className="cursor-pointer gap-2"
            >
              <Settings className="h-4 w-4" />
              <span>Pengaturan</span>
            </DropdownMenuItem>
            <DropdownMenuSeparator />
            <DropdownMenuItem
              onClick={handleLogout}
              disabled={isLoggingOut}
              className="cursor-pointer gap-2 text-red-600 hover:text-red-600 hover:bg-red-50 dark:hover:bg-red-950"
            >
              <LogOut className="h-4 w-4" />
              <span>{isLoggingOut ? 'Logging out...' : 'Logout'}</span>
            </DropdownMenuItem>
          </DropdownMenuContent>
        </DropdownMenu>
      </div>
    )
  }

  const initials = (displayProfile.nama || displayProfile.name || 'A')
    .split(' ')
    .slice(0, 2)
    .map((n: string) => n[0])
    .join('')
    .toUpperCase()

  return (
    <div className="flex items-center justify-between gap-2 p-2 rounded-lg hover:bg-sidebar-accent/50 transition-colors">
      <div className="flex items-center gap-3 min-w-0 flex-1">
        <Avatar className="h-9 w-9 border border-sidebar-border">
          <AvatarImage
            src={displayProfile.foto || displayProfile.avatar}
            alt={displayProfile.nama}
          />
          <AvatarFallback className="bg-sidebar-primary text-sidebar-primary-foreground text-xs font-semibold">
            {initials}
          </AvatarFallback>
        </Avatar>
        <div className="min-w-0 flex-1">
          <p className="text-sm font-medium truncate">
            {displayProfile.nama || displayProfile.name}
          </p>
          <p className="text-xs text-muted-foreground truncate">{displayProfile.email}</p>
        </div>
      </div>

      <DropdownMenu>
        <DropdownMenuTrigger asChild>
          <Button variant="ghost" size="sm" className="h-8 w-8 p-0 hover:bg-sidebar-accent">
            <MoreVertical className="h-4 w-4" />
          </Button>
        </DropdownMenuTrigger>
        <DropdownMenuContent align="end" className="w-48">
          <DropdownMenuLabel>Akun</DropdownMenuLabel>
          <DropdownMenuSeparator />
          <DropdownMenuItem onClick={() => navigate('/settings')} className="cursor-pointer gap-2">
            <Settings className="h-4 w-4" />
            <span>Pengaturan</span>
          </DropdownMenuItem>
          <DropdownMenuSeparator />
          <DropdownMenuItem
            onClick={handleLogout}
            disabled={isLoggingOut}
            className="cursor-pointer gap-2 text-red-600 hover:text-red-600 hover:bg-red-50 dark:hover:bg-red-950"
          >
            <LogOut className="h-4 w-4" />
            <span>{isLoggingOut ? 'Logging out...' : 'Logout'}</span>
          </DropdownMenuItem>
        </DropdownMenuContent>
      </DropdownMenu>
    </div>
  )
}
