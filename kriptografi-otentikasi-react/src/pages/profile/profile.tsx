import React, { useState, useEffect } from 'react'
import { getUserData } from '@/services/profile-service'
import { UserData } from '@/types/profile-type'
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { Avatar, AvatarFallback, AvatarImage } from "@/components/ui/avatar"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { logout } from "@/services/auth-service"
import { EyeIcon, EyeOffIcon } from "lucide-react"
import { useNavigate } from 'react-router-dom'
import { useSidebar } from '@/components/ui/sidebar'

export default function ProfilePage() {
    const [userData, setUserData] = useState<UserData | null>(null)
    const [loading, setLoading] = useState(true)
    const [error, setError] = useState<string | null>(null)
    const [showTokens, setShowTokens] = useState(false)
    const accessToken = localStorage.getItem('access_token') || ''
    const refreshToken = localStorage.getItem('refresh_token') || ''

    const navigate = useNavigate(); // Gunakan hook navigasi Anda
    // const { isMobile } = useSidebar();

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

    useEffect(() => {
        const fetchUserData = async () => {
            try {
                const data = await getUserData()
                console.log('Fetched user data:', data)
                setUserData(data)
            } catch (err) {
                setError('Gagal memuat data pengguna')
                console.error('Error fetching user data:', err)
            } finally {
                setLoading(false)
            }
        }

        fetchUserData()
    }, [])

    if (loading) {
        return (
            <div className="flex justify-center items-center h-64">
                <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-primary"></div>
            </div>
        )
    }

    if (error) {
        return (
            <Card className="max-w-2xl mx-auto mt-8">
                <CardContent className="p-6 text-center">
                    <p className="text-red-500">{error}</p>
                </CardContent>
            </Card>
        )
    }

    return (
        <div className="max-w-4xl mx-auto py-8 px-4 sm:px-6 lg:px-8">
            <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
                {/* Profile Card */}
                <div className="md:col-span-1">
                    <Card>
                        <CardHeader className="text-center">
                            <Avatar className="w-24 h-24 mx-auto">
                                <AvatarImage
                                    src="https://via.placeholder.com/150x150/4f46e5/ffffff?text=U"
                                    alt={userData?.name || "User"}
                                />
                                <AvatarFallback>{userData?.name?.charAt(0) || "U"}</AvatarFallback>
                            </Avatar>
                            <CardTitle className="mt-4">{userData?.name}</CardTitle>
                            <h1 className="text-lg font-semibold">{userData?.name}</h1>
                            <Badge variant="secondary" className="w-fit mx-auto mt-2">
                                {userData?.email}
                            </Badge>
                        </CardHeader>
                        <CardContent>
                            <div className="space-y-2 text-sm">
                                <div className="flex justify-between">
                                    <span className="text-muted-foreground">ID:</span>
                                    <span className="font-medium">{userData?.id}</span>
                                </div>
                                <div className="flex justify-between">
                                    <span className="text-muted-foreground">Terdaftar:</span>
                                    <span className="font-medium">
                                        {new Date(userData?.created_at || '').toLocaleDateString('id-ID')}
                                    </span>
                                </div>
                                <div className="flex justify-between">
                                    <span className="text-muted-foreground">Terakhir Update:</span>
                                    <span className="font-medium">
                                        {new Date(userData?.updated_at || '').toLocaleDateString('id-ID')}
                                    </span>
                                </div>
                            </div>
                            {/*Button Logout*/}
                            <div className="mt-6 text-center">
                                <Button variant="outline" color="destructive" className='bg-amber-700 text-white' onClick={handleLogout}>
                                    Logout
                                </Button>
                            </div>

                        </CardContent>
                    </Card>
                </div>

                {/* Token Information Card */}
                <div className="md:col-span-2 space-y-6">
                    <Card>
                        <CardHeader>
                            <CardTitle>Token Informasi (Demo)</CardTitle>
                        </CardHeader>
                        <CardContent>
                            <div className="space-y-4">
                                <div className="space-y-2">
                                    <div className="flex justify-between items-center">
                                        <label className="text-sm font-medium text-muted-foreground">Access Token</label>
                                        <Button
                                            variant="ghost"
                                            size="sm"
                                            onClick={() => setShowTokens(!showTokens)}
                                        >
                                            {showTokens ? <EyeOffIcon className="h-4 w-4" /> : <EyeIcon className="h-4 w-4" />}
                                        </Button>
                                    </div>
                                    <div className="relative">
                                        <textarea
                                            value={showTokens ? accessToken : '*'.repeat(accessToken.length)}
                                            readOnly
                                            rows={4}
                                            className="w-full text-xs font-mono bg-muted rounded-md p-3 resize-none"
                                        />
                                        <div className="absolute top-2 right-2">
                                            <Button
                                                variant="outline"
                                                size="sm"
                                                onClick={() => navigator.clipboard.writeText(accessToken)}
                                                className="text-xs"
                                            >
                                                Salin
                                            </Button>
                                        </div>
                                    </div>
                                </div>

                                <div className="space-y-2">
                                    <label className="text-sm font-medium text-muted-foreground">Refresh Token</label>
                                    <div className="relative">
                                        <textarea
                                            value={showTokens ? refreshToken : '*'.repeat(refreshToken.length)}
                                            readOnly
                                            rows={4}
                                            className="w-full text-xs font-mono bg-muted rounded-md p-3 resize-none"
                                        />
                                        <div className="absolute top-2 right-2">
                                            <Button
                                                variant="outline"
                                                size="sm"
                                                onClick={() => navigator.clipboard.writeText(refreshToken)}
                                                className="text-xs"
                                            >
                                                Salin
                                            </Button>
                                        </div>
                                    </div>
                                </div>

                                <div className="bg-blue-50 border border-blue-200 rounded-md p-4">
                                    <h3 className="font-medium text-blue-800 mb-2">Informasi Keamanan</h3>
                                    <ul className="text-sm text-blue-700 list-disc pl-5 space-y-1">
                                        <li>Access token berlaku selama 24 jam</li>
                                        <li>Refresh token berlaku selama 7 hari</li>
                                        <li>Token disimpan sementara di browser</li>
                                        <li>Jangan bagikan token kepada siapapun</li>
                                    </ul>
                                </div>
                            </div>
                        </CardContent>
                    </Card>

                    {/* Additional Info Card */}
                    <Card>
                        <CardHeader>
                            <CardTitle>Detail Akun</CardTitle>
                        </CardHeader>
                        <CardContent>
                            <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                                <div>
                                    <h4 className="text-sm font-medium text-muted-foreground mb-1">Status</h4>
                                    <Badge variant="default">Aktif</Badge>
                                </div>
                                <div>
                                    <h4 className="text-sm font-medium text-muted-foreground mb-1">Metode Login</h4>
                                    <Badge variant="outline">OTP</Badge>
                                </div>
                                <div>
                                    <h4 className="text-sm font-medium text-muted-foreground mb-1">Waktu Login Terakhir</h4>
                                    <p className="text-sm">{new Date().toLocaleString('id-ID')}</p>
                                </div>
                                <div>
                                    <h4 className="text-sm font-medium text-muted-foreground mb-1">Perangkat</h4>
                                    <p className="text-sm">Browser Web</p>
                                </div>
                            </div>
                        </CardContent>
                    </Card>
                </div>
            </div>
        </div>
    )
}