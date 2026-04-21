import axios, { AxiosError, InternalAxiosRequestConfig } from 'axios'
import Cookies from 'js-cookie'

// Konfigurasi URL dasar API dengan fallback
// Mencoba mengambil dari environment variable, jika tidak ada gunakan localhost
const API_BASE_URL =
  import.meta.env.VITE_API_BASE_URL ?? 'http://localhost:8088/api'

console.log('VITE_API_BASE_URL from env:', import.meta.env.VITE_API_BASE_URL)
console.log('Final API_BASE_URL:', API_BASE_URL)

// Inisialisasi instance axios dengan konfigurasi dasar
const apiClient = axios.create({
  baseURL: API_BASE_URL,           // Base URL untuk semua request
  withCredentials: true,          // Mengizinkan pengiriman cookies
  headers: {
    'Content-Type': 'application/json',  // Header standar
  },
})

/**
 * REQUEST INTERCEPTOR
 * Menyisipkan access_token ke Authorization header sebelum setiap request
 * @param config - Konfigurasi request axios
 * @returns config dengan token yang sudah disisipkan
 */
apiClient.interceptors.request.use(
  (config: InternalAxiosRequestConfig) => {
    // Pastikan hanya berjalan di environment browser (bukan server-side rendering)
    if (typeof window !== 'undefined') {
      const token = localStorage.getItem('access_token')
      if (token) {
        // Menyisipkan token ke header Authorization dengan format Bearer
        config.headers.Authorization = `Bearer ${token}`
      }
    }
    return config
  },
  (error) => Promise.reject(error)
)

// Variabel untuk mencegah multiple refresh token calls
let isRefreshing = false
// Queue untuk menyimpan request yang gagal karena 401 dan menunggu refresh token
let failedQueue: Array<{
  resolve: (value: string | null) => void
  reject: (error: unknown) => void
}> = []

/**
 * Fungsi untuk memproses queue request yang menunggu token baru
 * @param error - Error object jika refresh token gagal
 * @param token - Token baru jika refresh berhasil
 */
const processQueue = (error: unknown, token: string | null = null) => {
  failedQueue.forEach((prom) => {
    if (error) {
      // Jika ada error, reject semua promise di queue
      prom.reject(error)
    } else {
      // Jika berhasil, resolve semua promise dengan token baru
      prom.resolve(token)
    }
  })
  // Kosongkan queue setelah diproses
  failedQueue = []
}

/**
 * RESPONSE INTERCEPTOR
 * Menangani response error, khususnya 401 Unauthorized untuk refresh token otomatis
 */
apiClient.interceptors.response.use(
  // Handler untuk response sukses
  (response) => response,

  // Handler untuk response error
  async (error: AxiosError) => {
    const originalRequest: any = error.config

    // Kondisi untuk trigger refresh token:
    // 1. Status response 401 (Unauthorized)
    // 2. Request belum di-retry sebelumnya (mencegah infinite loop)
    // 3. Bukan request refresh token itu sendiri (mencegah recursive call)
    if (
      error.response?.status === 401 &&
      !originalRequest._retry &&
      !originalRequest.url?.includes('/auth/refresh-token')
    ) {

      // Jika sedang ada proses refresh token berlangsung
      if (isRefreshing) {
        // Tunda request ini sampai refresh token selesai
        return new Promise((resolve, reject) => {
          failedQueue.push({ resolve, reject })
        }).then((token) => {
          // Setelah token baru didapat, coba kirim ulang request
          originalRequest.headers = originalRequest.headers || {}
          originalRequest.headers.Authorization = `Bearer ${token}`
          return apiClient(originalRequest)
        })
      }

      // Tandai bahwa refresh token sedang berlangsung
      originalRequest._retry = true
      isRefreshing = true

      try {
        // Kirim request refresh token ke server
        const response = await apiClient.post('/auth/refresh-token')
        const newAccessToken = response.data.access_token

        // Simpan token baru ke localStorage
        localStorage.setItem('access_token', newAccessToken)
        // Update default header axios instance
        apiClient.defaults.headers.Authorization = `Bearer ${newAccessToken}`

        // Proses semua request yang menunggu dengan token baru
        processQueue(null, newAccessToken)

        // Update header request original dengan token baru
        originalRequest.headers = originalRequest.headers || {}
        originalRequest.headers.Authorization = `Bearer ${newAccessToken}`

        // Kirim ulang request original dengan token baru
        return apiClient(originalRequest)
      } catch (refreshError) {
        // Jika refresh token gagal, proses queue dengan error
        processQueue(refreshError, null)
        // Hapus token yang tidak valid
        localStorage.removeItem('access_token')
        // Redirect ke halaman login
        window.location.href = '/'

        return Promise.reject(refreshError)
      } finally {
        // Pastikan untuk reset flag isRefreshing
        isRefreshing = false
      }
    }

    // Jika bukan 401 atau kondisi refresh tidak terpenuhi, reject error
    return Promise.reject(error)
  }
)

export default apiClient