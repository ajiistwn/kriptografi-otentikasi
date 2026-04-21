# Kata Web Admin - React + Vite

Modern admin dashboard built with React 19, Vite, and TypeScript. Converted from Next.js with a clean layer-based architecture.

## 🚀 Quick Start

### Install Dependencies

```bash
pnpm install
# or npm install / yarn install
```

### Start Development Server

```bash
pnpm dev
```

Server runs at: `http://localhost:3000`

## 📋 Tech Stack

- **Framework**: React 19 + TypeScript
- **Build Tool**: Vite (fast bundler)
- **Routing**: React Router v6
- **State Management**: Redux Toolkit
- **UI Components**: shadcn/ui + Radix UI + Tailwind CSS v4
- **API Client**: Axios
- **Styling**: Tailwind CSS v4
- **Code Quality**: ESLint v9 + Prettier
- **Forms**: React Hook Form + Zod

## 📁 Project Structure

```
src/
├── pages/              # Route pages (login, dashboard, etc)
├── features/           # Feature modules
├── components/         # Reusable UI components
│   ├── layout/        # Layout components
│   └── ui/            # Basic UI components
├── services/           # API services
├── store/              # Redux state management
├── hooks/              # Custom React hooks
├── types/              # TypeScript types
├── lib/                # Utilities
└── styles/             # Global CSS
```

## 🔧 Available Scripts

```bash
pnpm dev          # Start development server
pnpm build        # Build for production
pnpm preview      # Preview production build
pnpm lint         # Check for lint errors
pnpm lint:fix     # Fix lint errors
pnpm format:fix   # Format code with Prettier
pnpm type-check   # Type check with TypeScript
```

## 🔐 Authentication

- **Flow**: Login → Token stored → Redux state
- **Token Management**: localStorage + Axios interceptor
- **Protected Routes**: Auto-redirect to login if not authenticated

## 🎨 Dark Mode

Enabled by default. Toggle with `useTheme()` hook:

```typescript
import { useTheme } from '@/components/theme-provider'

function MyComponent() {
  const { theme, toggleTheme } = useTheme()
  return <button onClick={toggleTheme}>Toggle</button>
}
```

## 📚 Environment Variables

Create `.env.local`:

```env
VITE_API_BASE_URL=http://localhost:3001/api
```

## 📖 Documentation

- [MIGRATION.md](./MIGRATION.md) - Complete migration guide from Next.js
- [QUICKSTART.md](./QUICKSTART.md) - Quick setup instructions

## 🎯 Pages

- `/login` - Login page
- `/register` - Registration page
- `/forgot-password` - Password reset
- `/dashboard` - Main dashboard
- `/lingkungan` - Lingkungan management

## 🔄 Key Differences from Next.js

| Next.js           | React + Vite         |
| ----------------- | -------------------- |
| App Router        | React Router         |
| Server Components | Client Components    |
| next/link         | react-router Link    |
| next-themes       | Custom ThemeProvider |
| Zustand           | Redux Toolkit        |
| API Routes        | External Backend API |

## 📦 License

MIT - See [LICENSE](./LICENSE) for details
