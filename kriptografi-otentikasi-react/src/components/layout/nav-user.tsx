"use client"

import { access } from "fs"
import Cookies from "js-cookie"
import {
  BadgeCheck,
  Bell,
  ChevronsUpDown,
  CreditCard,
  LogOut,
} from "lucide-react"
import { logout } from "@/services/auth-service"
// import { UserData } from "@/services/profile-service"
type ProfileResponse = {
  id: string
  nama: string
  email: string
  foto?: string
}



import { Avatar, AvatarFallback, AvatarImage } from "@/components/ui/avatar"
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu"
import {
  SidebarMenu,
  SidebarMenuButton,
  SidebarMenuItem,
  useSidebar,
} from "@/components/ui/sidebar"

// Gantilah hook ini dengan fungsi navigasi dari router Anda
// Contoh berikut menggunakan window.location, Anda bisa ganti sesuai router pilihan
function useNavigate() {
  const navigate = (path: string) => {
    window.location.href = path; // atau gunakan history.pushState jika lebih disukai
  };
  return navigate;
}

interface Props {
  user: ProfileResponse
}

export function NavUser({ user }: Props) {
  const navigate = useNavigate(); // Gunakan hook navigasi Anda
  const { isMobile } = useSidebar();

  async function handleLogout() {
    try {
      await logout();

      const accessToken = localStorage.getItem("access_token");
      if (accessToken) {
        localStorage.removeItem("access_token");
      }

      navigate("/"); // Ganti router.push("/") dengan navigate("/")
    } catch (error) {
      // console.error("Error during logout:", error);
    }
  }

  // Fungsi untuk menangani klik link
  const handleLinkClick = (path: string) => {
    navigate(path);
  };

  return (
    <SidebarMenu>
      <SidebarMenuItem>
        <DropdownMenu>
          <DropdownMenuTrigger asChild>
            <SidebarMenuButton
              size="lg"
              className="data-[state=open]:bg-sidebar-accent data-[state=open]:text-sidebar-accent-foreground"
            >
              <Avatar className="h-8 w-8 rounded-lg">
                <AvatarImage src={user.foto || undefined} alt={user.nama} />
                <AvatarFallback className="rounded-lg">CN</AvatarFallback>
              </Avatar>
              <div className="grid flex-1 text-left text-sm leading-tight">
                <span className="truncate font-semibold">{user.nama}</span>
                <span className="truncate text-xs">{user.email}</span>
              </div>
              <ChevronsUpDown className="ml-auto size-4" />
            </SidebarMenuButton>
          </DropdownMenuTrigger>
          <DropdownMenuContent
            className="w-[--radix-dropdown-menu-trigger-width] min-w-56 rounded-lg" // Perbaiki typo: "(--" -> "[--"
            side={isMobile ? "bottom" : "right"}
            align="end"
            sideOffset={4}
          >
            <DropdownMenuLabel className="p-0 font-normal">
              <div className="flex items-center gap-2 px-1 py-1.5 text-left text-sm">
                <Avatar className="h-8 w-8 rounded-lg">
                  <AvatarImage src={user.foto || undefined} alt={user.nama} />
                  <AvatarFallback className="rounded-lg">SN</AvatarFallback>
                </Avatar>
                <div className="grid flex-1 text-left text-sm leading-tight">
                  <span className="truncate font-semibold">{user.nama}</span>
                  <span className="truncate text-xs">{user.email}</span>
                </div>
              </div>
            </DropdownMenuLabel>
            <DropdownMenuSeparator />
            <DropdownMenuGroup>
              <DropdownMenuItem onClick={() => handleLinkClick("/settings/profile")}>
                <BadgeCheck />
                Profile
              </DropdownMenuItem>
              {/* <DropdownMenuItem onClick={() => handleLinkClick("/settings/billing")}>
                <CreditCard />
                Billing
              </DropdownMenuItem>
              <DropdownMenuItem onClick={() => handleLinkClick("/settings/notifications")}>
                <Bell />
                Notifications
              </DropdownMenuItem> */}
            </DropdownMenuGroup>
            <DropdownMenuSeparator />
            <DropdownMenuItem onClick={handleLogout}>
              <LogOut />
              Log out
            </DropdownMenuItem>
          </DropdownMenuContent>
        </DropdownMenu>
      </SidebarMenuItem>
    </SidebarMenu>
  )
}