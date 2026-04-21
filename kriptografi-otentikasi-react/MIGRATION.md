# Kata Web Admin - React + Vite ✨

Konversi dari Next.js ke React + Vite dengan arsitektur layer-based yang rapi.

## 📋 Fitur & Teknologi

- **Frontend Framework**: React 19 + TypeScript
- **Build Tool**: Vite (fast bundler)
- **Routing**: React Router v6
- **State Management**: Redux Toolkit
- **UI Components**: shadcn/ui + Radix UI + Tailwind CSS
- **API Client**: Axios (with interceptors)
- **Dark Mode**: Native support with localStorage
- **Forms**: React Hook Form + Zod validation
- **Icons**: Lucide React + Tabler Icons

## 📁 Struktur Folder (Layer-Based)

```
src/
├── pages/              # Route pages (login, register, dashboard, etc)
├── features/           # Feature modules dengan komponen terkait
│   ├── auth/          # Login, Register, Password reset
│   ├── dashboard/     # Dashboard pages
│   └── lingkungan/    # Lingkungan management
├── components/        # Reusable UI components
│   ├── layout/        # Layout components (AppSidebar, Header, etc)
│   ├── ui/            # Basic UI components (Button, Input, etc)
│   └── errors/        # Error components
├── hooks/             # Custom React hooks
│   ├── useRedux.ts   # Redux hooks
│   └── use-*.ts      # Other hooks
├── services/          # API service layer
│   ├── api.ts        # Axios instance & interceptors
│   ├── authService.ts # Auth API calls
│   └── *.ts          # Other services
├── store/             # Redux store
│   ├── index.ts      # Store configuration
│   └── slices/       # Redux slices
├── types/             # TypeScript type definitions
├── lib/               # Utility functions
├── styles/            # Global CSS files
└── App.tsx           # Main App component with routes
```

## 🚀 Cara Memulai

### 1. Install Dependencies

```bash
pnpm install
# atau
npm install
# atau
yarn install
```

### 2. Setup Environment Variables

Copy `.env.example` ke `.env.local`:

```bash
cp .env.example .env.local
```

Edit `.env.local` sesuai konfigurasi API Anda:

```
VITE_API_BASE_URL=http://localhost:3001/api
```

### 3. Jalankan Development Server

```bash
pnpm dev
# atau
npm run dev
```

Server akan jalan di `http://localhost:3000`

### 4. Build untuk Production

```bash
pnpm build
# atau
npm run build
```

Output akan di folder `dist/`

## 📝 Routing

Routing menggunakan **React Router v6**. Setiap route didefinisikan di `src/App.tsx`:

```typescript
<Routes>
  {/* Public Routes */}
  <Route path="/login" element={<LoginPage />} />
  
  {/* Protected Routes */}
  <Route
    path="/dashboard"
    element={
      <ProtectedRoute>
        <Dashboard1Page />
      </ProtectedRoute>
    }
  />
</Routes>
```

## 🔐 Authentication Flow

### Login/Register

1. User submit form di LoginPage/RegisterPage
2. Form data dikirim ke API via `authService`
3. Backend return user data + token
4. Token disimpan ke localStorage
5. Redux state diupdate dengan `loginSuccess` action
6. User redirect ke `/dashboard`

### Token Management

- Token otomatis ditambahkan ke semua request via axios interceptor
- Jika response 401 (Unauthorized), token dihapus dan redirect ke login
- Sesuaikan API endpoint di `src/services/authService.ts`

## 🎯 State Management (Redux)

### Store Structure

```
store/
├── index.ts              # Store configuration
└── slices/
    ├── authSlice.ts     # Auth state (login, user, token)
    └── userSlice.ts     # User profile state
```

### Menggunakan Redux

```typescript
import { useAppDispatch, useAppSelector } from '@/hooks/useRedux'
import { setLoading, loginSuccess } from '@/store/slices/authSlice'

function MyComponent() {
  const dispatch = useAppDispatch()
  const { user, isAuthenticated } = useAppSelector(state => state.auth)
  
  // Dispatch actions
  dispatch(loginSuccess({ user, token }))
}
```

## 🎨 Component Library

Menggunakan **shadcn/ui** dan **Radix UI** components. Semua komponen sudah diimport:

```typescript
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Card } from '@/components/ui/card'
// ... dll
```

## 🌙 Dark Mode

Dark mode terintegrasi dengan Tailwind CSS. Aktifkan dengan:

```typescript
import { useTheme } from '@/components/theme-provider'

function MyComponent() {
  const { theme, toggleTheme } = useTheme()
  
  return <button onClick={toggleTheme}>Toggle Theme</button>
}
```

## 📡 API Services

Membuat service baru untuk API calls:

```typescript
// src/services/lingkunganService.ts
import apiClient from './api'

const lingkunganService = {
  getList: async () => {
    const response = await apiClient.get('/lingkungan')
    return response.data
  },
  
  create: async (data) => {
    const response = await apiClient.post('/lingkungan', data)
    return response.data
  },
}

export default lingkunganService
```

## 📚 Important Files

| File | Tujuan |
|------|--------|
| `src/App.tsx` | Main routing & layout |
| `src/main.tsx` | Entry point |
| `src/store/index.ts` | Redux store config |
| `src/services/api.ts` | Axios instance + interceptors |
| `vite.config.ts` | Vite configuration |
| `tsconfig.json` | TypeScript configuration |
| `.env.local` | Environment variables |

## 🔄 Migration dari Next.js

Perubahan utama:

| Next.js | React + Vite |
|---------|--------------|
| `app/` folder routing | React Router |
| `next/link` | `react-router-dom/Link` |
| `next/image` | `<img>` atau library lain |
| `next-themes` | Custom ThemeProvider |
| `API Routes` | External backend API |
| Zustand | Redux Toolkit |

## 📦 Update Dependencies

```bash
# Check outdated packages
pnpm outdated

# Update semua dependencies
pnpm update
```

## 🐛 Troubleshooting

### Path alias `@/` tidak bekerja
Pastikan `tsconfig.json` dan `vite.config.ts` sudah benar dengan path configuration.

### Token tidak dikirim ke API
Pastikan token tersimpan di localStorage dengan key `auth_token`. Check axios interceptor di `src/services/api.ts`.

### Dark mode tidak work
Pastikan `ThemeProvider` membungkup seluruh app di `src/main.tsx`.

## 📖 Dokumentasi Lebih Lanjut

- [React Documentation](https://react.dev)
- [Vite Documentation](https://vitejs.dev)
- [React Router Documentation](https://reactrouter.com)
- [Redux Toolkit Documentation](https://redux-toolkit.js.org)
- [Tailwind CSS Documentation](https://tailwindcss.com)

## 🎓 Next Steps

1. ✅ Setup sudah complete
2. 📝 Update API endpoints di `src/services/`
3. 🎨 Customize components sesuai kebutuhan
4. 🧪 Tambahkan unit tests
5. 🚀 Deploy ke production

---

**Happy coding! 🚀**
