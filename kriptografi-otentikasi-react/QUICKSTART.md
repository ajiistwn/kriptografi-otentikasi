# 🚀 Quick Start Guide - Kata Web Admin React

## Step 1: Install Dependencies

```bash
pnpm install
```

## Step 2: Configure Environment

1. File `.env.local` sudah tersedia di root directory
2. Update `VITE_API_BASE_URL` sesuai backend API Anda:

```env
VITE_API_BASE_URL=http://localhost:3001/api
```

## Step 3: Update API Endpoints

Update service files sesuai backend API:

**File: `src/services/authService.ts`**
- `/auth/login`
- `/auth/register`
- `/auth/forgot-password`
- `/auth/reset-password`

**File: `src/services/api.ts`**
- Axios interceptor sudah siap mengirim token
- Otomatis logout jika 401 response

## Step 4: Start Development Server

```bash
pnpm dev
```

Aplikasi akan buka di: `http://localhost:3000`

## Step 5: Test Login Flow

1. Buka `http://localhost:3000/login`
2. Pastikan backend API running di `VITE_API_BASE_URL`
3. Setelah login berhasil, redirect ke dashboard
4. Token tersimpan di localStorage

## 📱 Default Pages

| Path | Komponen | Status |
|------|----------|--------|
| `/login` | LoginPage | ✅ Ready |
| `/register` | RegisterPage | ✅ Ready |
| `/forgot-password` | ForgotPasswordPage | ✅ Ready |
| `/dashboard` | Dashboard1Page | ✅ Placeholder |
| `/dashboard-2` | Dashboard2Page | ✅ Placeholder |
| `/dashboard-3` | Dashboard3Page | ✅ Placeholder |
| `/lingkungan` | LingkunganPage | ✅ Placeholder |

## 🔧 Struktur Folder Penting

```
src/
├── pages/              ← Route pages
├── features/           ← Feature-specific components
├── components/         ← Reusable UI components
├── services/           ← API calls (authService, etc)
├── store/              ← Redux state management
├── hooks/              ← Custom React hooks
├── types/              ← TypeScript interfaces
├── lib/                ← Utility functions
├── styles/             ← Global CSS
└── App.tsx             ← Main routing
```

## 🎯 Next Steps

### 1. Setup Backend API
Pastikan backend API running dan accessible dari `VITE_API_BASE_URL`

### 2. Customize Pages
Update placeholder pages sesuai kebutuhan:
- `src/pages/dashboard/Dashboard1Page.tsx`
- `src/pages/lingkungan/LingkunganPage.tsx`

### 3. Add Features
Buat fitur baru di `src/features/` dengan struktur:
```
src/features/newFeature/
├── components/         ← Feature-specific UI components
├── hooks/              ← Feature-specific hooks
├── services/           ← Feature-specific API calls
└── types/              ← Feature-specific types
```

### 4. Add More Services
Buat service file baru untuk setiap API endpoint:
```typescript
// src/services/lingkunganService.ts
const lingkunganService = {
  getList: async () => { ... },
  create: async (data) => { ... },
  update: async (id, data) => { ... },
  delete: async (id) => { ... },
}
export default lingkunganService
```

### 5. Add Redux Slices
Untuk setiap feature, buat Redux slice:
```typescript
// src/store/slices/lingkunganSlice.ts
const lingkunganSlice = createSlice({
  name: 'lingkungan',
  initialState,
  reducers: { ... },
})
```

## 🐛 Common Issues

### Port 3000 already in use
```bash
# macOS/Linux
lsof -i :3000 | grep LISTEN | awk '{print $2}' | xargs kill -9

# Windows (PowerShell)
netstat -ano | findstr :3000
taskkill /PID <PID> /F
```

### Static assets not loading
Pastikan file di folder `public/` dan import dengan:
```typescript
import logo from '@/public/logo.png'
```

### API calls not working
1. Check `VITE_API_BASE_URL` di `.env.local`
2. Pastikan backend API running
3. Check CORS configuration di backend
4. Open DevTools → Network tab untuk debug

### Redux state tidak update
Pastikan menggunakan typed hooks:
```typescript
import { useAppDispatch, useAppSelector } from '@/hooks/useRedux'
```

## 📞 Support Commands

```bash
# Check for style/lint errors
pnpm lint

# Fix style/lint issues
pnpm lint:fix

# Format code
pnpm format:fix

# Type check
pnpm type-check

# Build for production
pnpm build

# Preview production build locally
pnpm preview
```

---

**Selamat mencoding! 🎉**
