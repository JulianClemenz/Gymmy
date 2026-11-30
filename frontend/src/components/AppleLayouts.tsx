import React, { useState } from 'react';
import { NavLink, Outlet, useLocation, useNavigate } from 'react-router-dom';
import {
  Activity,
  BarChart3,
  BookOpen,
  Clock,
  Dumbbell,
  Flame,
  Home,
  Layers,
  LogOut,
  Menu,
  Moon,
  Play,
  Sparkles,
  Sun,
  User,
  Users,
  X,
} from 'lucide-react';
import { useAuth } from '../context/AuthContext';
import { useTheme } from '../context/ThemeContext';
import { useLiveWorkout } from '../context/LiveWorkoutContext';

const formatTimer = (sec: number) => {
  const m = Math.floor(sec / 60);
  const s = sec % 60;
  return `${String(m).padStart(2, '0')}:${String(s).padStart(2, '0')}`;
};

export const ThemeSwitchButton: React.FC<{ compact?: boolean }> = ({ compact }) => {
  const { theme, toggleTheme } = useTheme();
  return (
    <button
      onClick={toggleTheme}
      aria-label="Cambiar tema claro u oscuro"
      className={`inline-flex items-center gap-2 rounded-full border border-[var(--border-hairline)] bg-[var(--bg-subtle)] text-[var(--text-primary)] transition-all hover:scale-[1.03] active:scale-95 cursor-pointer ${
        compact ? 'p-2.5' : 'px-3.5 py-2 text-xs font-medium'
      }`}
    >
      {theme === 'dark' ? (
        <>
          <Sun className="w-4 h-4 text-[#FF9F0A]" />
          {!compact && <span>Claro</span>}
        </>
      ) : (
        <>
          <Moon className="w-4 h-4 text-[#007AFF]" />
          {!compact && <span>Oscuro</span>}
        </>
      )}
    </button>
  );
};

// ============================================================================
// 1. USER LAYOUT — Mobile-First iOS Liquid Glass Floating Pill Dock
// ============================================================================
export const UserLayout: React.FC = () => {
  const { user, logout } = useAuth();
  const { session, elapsedSeconds, restRemaining } = useLiveWorkout();
  const location = useLocation();
  const navigate = useNavigate();

  const navItems = [
    { to: '/app', label: 'Inicio', icon: Home, end: true },
    { to: '/app/routines', label: 'Rutinas', icon: Layers },
    { to: '/app/exercises', label: 'Ejercicios', icon: Dumbbell },
    { to: '/app/progress', label: 'Progreso', icon: Activity },
    { to: '/app/profile', label: 'Perfil', icon: User },
  ];

  const isOnLiveScreen = location.pathname.startsWith('/app/workout/live');
  const completedSetsCount = session
    ? session.exercises.reduce((acc, ex) => acc + ex.sets.filter((s) => s.completed).length, 0)
    : 0;
  const totalSetsCount = session
    ? session.exercises.reduce((acc, ex) => acc + ex.sets.length, 0)
    : 0;

  return (
    <div className="min-h-screen pb-32 bg-[var(--bg-canvas)] text-[var(--text-primary)]">
      {/* Top Translucent iOS Status Header */}
      <header className="sticky top-0 z-30 border-b border-[var(--border-hairline)] bg-[var(--bg-elevated)] backdrop-blur-2xl">
        <div className="max-w-4xl mx-auto px-4 sm:px-6 h-14 flex items-center justify-between">
          <button
            onClick={() => navigate('/app')}
            className="flex items-center gap-2.5 cursor-pointer group"
          >
            <div className="w-8 h-8 rounded-[10px] bg-gradient-to-br from-[#FA114F] via-[#FF375F] to-[#FF9500] flex items-center justify-center shadow-sm group-hover:scale-105 transition-transform">
              <Flame className="w-4 h-4 text-white fill-white/90" />
            </div>
            <span className="font-bold tracking-tight text-lg">Gymmy</span>
          </button>

          <div className="flex items-center gap-2">
            <ThemeSwitchButton compact />
            <button
              onClick={async () => {
                await logout();
                navigate('/login');
              }}
              title="Cerrar sesión"
              className="p-2.5 rounded-full border border-[var(--border-hairline)] bg-[var(--bg-subtle)] text-[var(--text-secondary)] hover:text-[#FF3B30] transition-colors cursor-pointer"
            >
              <LogOut className="w-4 h-4" />
            </button>
          </div>
        </div>
      </header>

      {/* Main Content Container */}
      <main className="max-w-4xl mx-auto px-4 sm:px-6 pt-5">
        <Outlet />
      </main>

      {/* Dynamic Island Live Workout Pill (when workout is running in background) */}
      {session && !isOnLiveScreen && (
        <div className="fixed bottom-24 inset-x-0 z-40 flex justify-center px-4 pointer-events-none">
          <button
            onClick={() => navigate(`/app/workout/live/${session.routine_id}`)}
            className="pointer-events-auto flex items-center gap-3.5 px-4 py-2.5 rounded-full bg-[#1C1C1E]/95 dark:bg-white/95 text-white dark:text-[#1D1D1F] shadow-2xl border border-white/15 backdrop-blur-2xl transition-transform hover:scale-[1.02] active:scale-95 cursor-pointer max-w-md w-full justify-between"
          >
            <div className="flex items-center gap-3 min-w-0">
              <span className="relative flex h-3 w-3 shrink-0">
                <span className="animate-ping absolute inline-flex h-full w-full rounded-full bg-[#34C759] opacity-75" />
                <span className="relative inline-flex rounded-full h-3 w-3 bg-[#34C759]" />
              </span>
              <div className="text-left truncate">
                <p className="text-xs font-semibold truncate">{session.routine_name}</p>
                <p className="text-[11px] opacity-75 tabular-nums">
                  {completedSetsCount}/{totalSetsCount} series
                  {restRemaining > 0 ? ` · Descanso ${formatTimer(restRemaining)}` : ''}
                </p>
              </div>
            </div>
            <div className="flex items-center gap-2 shrink-0">
              <span className="text-xs font-mono font-bold tabular-nums px-2.5 py-1 rounded-full bg-white/15 dark:bg-black/10">
                {formatTimer(elapsedSeconds)}
              </span>
              <Play className="w-3.5 h-3.5 fill-current" />
            </div>
          </button>
        </div>
      )}

      {/* Apple Liquid Glass Floating Rounded Dock */}
      <nav
        aria-label="Navegación principal"
        className="fixed bottom-4 inset-x-0 z-40 flex justify-center px-3 pointer-events-none"
      >
        <div className="pointer-events-auto apple-glass rounded-full p-1.5 flex items-center gap-1 sm:gap-2 max-w-md w-full justify-between">
          {navItems.map((item) => {
            const Icon = item.icon;
            return (
              <NavLink
                key={item.to}
                to={item.to}
                end={item.end}
                className={({ isActive }) =>
                  `flex-1 flex flex-col items-center justify-center py-2 px-2 rounded-full transition-all duration-200 select-none ${
                    isActive
                      ? 'bg-[#007AFF] text-white shadow-[0_4px_14px_rgba(0,122,255,0.38)] scale-[1.02]'
                      : 'text-[var(--text-secondary)] hover:text-[var(--text-primary)] hover:bg-[var(--bg-subtle)]'
                  }`
                }
              >
                <Icon className="w-5 h-5 stroke-[2.1]" />
                <span className="text-[10px] font-semibold mt-0.5 tracking-tight">
                  {item.label}
                </span>
              </NavLink>
            );
          })}
        </div>
      </nav>
    </div>
  );
};

// ============================================================================
// 2. ADMIN LAYOUT — PC-First macOS / visionOS Floating Glass Sidebar & Capsule
// ============================================================================
export const AdminLayout: React.FC = () => {
  const { user, logout } = useAuth();
  const navigate = useNavigate();
  const [mobileOpen, setMobileOpen] = useState(false);

  const adminNav = [
    { to: '/admin', label: 'Resumen & Retención', icon: BarChart3, end: true },
    { to: '/admin/catalog', label: 'Inteligencia Catálogo', icon: Sparkles },
    { to: '/admin/demographics', label: 'Demografía & Horarios', icon: Clock },
    { to: '/admin/exercises', label: 'Gestión Ejercicios', icon: Dumbbell },
    { to: '/admin/templates', label: 'Plantillas Oficiales', icon: BookOpen },
    { to: '/admin/users', label: 'Usuarios & Sesiones', icon: Users },
  ];

  const SidebarContent = () => (
    <div className="flex flex-col h-full justify-between p-4">
      <div>
        {/* Brand */}
        <div className="flex items-center gap-3 px-3 py-2 mb-6">
          <div className="w-10 h-10 rounded-2xl bg-gradient-to-br from-[#007AFF] via-[#5856D6] to-[#FA114F] flex items-center justify-center shadow-md">
            <Flame className="w-5 h-5 text-white fill-white/90" />
          </div>
          <div>
            <h1 className="font-bold tracking-tight text-base leading-tight">Gymmy Studio</h1>
            <p className="text-[11px] text-[var(--text-secondary)] font-medium">Admin Console</p>
          </div>
        </div>

        {/* Navigation Links */}
        <div className="space-y-1">
          <p className="px-3 pb-1.5 text-[11px] font-semibold uppercase tracking-wider text-[var(--text-tertiary)]">
            Analítica & Control
          </p>
          {adminNav.map((item) => {
            const Icon = item.icon;
            return (
              <NavLink
                key={item.to}
                to={item.to}
                end={item.end}
                onClick={() => setMobileOpen(false)}
                className={({ isActive }) =>
                  `flex items-center gap-3 px-3.5 py-2.5 rounded-2xl text-sm font-medium transition-all duration-200 ${
                    isActive
                      ? 'bg-[#007AFF] text-white shadow-[0_6px_18px_rgba(0,122,255,0.32)]'
                      : 'text-[var(--text-secondary)] hover:text-[var(--text-primary)] hover:bg-[var(--bg-subtle)]'
                  }`
                }
              >
                <Icon className="w-4 h-4 shrink-0" />
                <span className="truncate">{item.label}</span>
              </NavLink>
            );
          })}
        </div>
      </div>

      {/* Bottom Profile & Theme Controls */}
      <div className="pt-4 border-t border-[var(--border-hairline)] space-y-3">
        <div className="flex items-center justify-between px-2">
          <span className="text-xs text-[var(--text-secondary)] font-medium">Apariencia</span>
          <ThemeSwitchButton />
        </div>
        <div className="flex items-center justify-between gap-2 p-2.5 rounded-2xl bg-[var(--bg-subtle)]">
          <div className="min-w-0">
            <p className="text-xs font-semibold truncate">
              {user?.name ? `${user.name} ${user.last_name}` : user?.user_name || 'Administrador'}
            </p>
            <p className="text-[11px] text-[var(--text-secondary)] truncate">{user?.email}</p>
          </div>
          <button
            onClick={async () => {
              await logout();
              navigate('/login');
            }}
            title="Cerrar sesión"
            className="p-2 rounded-xl hover:bg-black/5 dark:hover:bg-white/10 text-[var(--text-secondary)] hover:text-[#FF3B30] transition-colors cursor-pointer"
          >
            <LogOut className="w-4 h-4" />
          </button>
        </div>
      </div>
    </div>
  );

  return (
    <div className="min-h-screen bg-[var(--bg-canvas)] text-[var(--text-primary)] flex">
      {/* Desktop Floating Glass Sidebar */}
      <aside className="hidden lg:block w-72 shrink-0 p-4 sticky top-0 h-screen">
        <div className="apple-glass rounded-[28px] h-full overflow-y-auto">
          <SidebarContent />
        </div>
      </aside>

      {/* Mobile Drawer Overlay */}
      {mobileOpen && (
        <div className="fixed inset-0 z-50 lg:hidden flex">
          <div
            className="fixed inset-0 bg-black/45 backdrop-blur-sm"
            onClick={() => setMobileOpen(false)}
          />
          <div className="relative w-72 max-w-[85vw] m-3 apple-glass rounded-[28px] z-10 overflow-y-auto">
            <button
              onClick={() => setMobileOpen(false)}
              className="absolute top-4 right-4 p-2 rounded-full bg-[var(--bg-subtle)]"
            >
              <X className="w-4 h-4" />
            </button>
            <SidebarContent />
          </div>
        </div>
      )}

      {/* Main Workspace */}
      <div className="flex-1 min-w-0 flex flex-col">
        {/* Mobile/Tablet Top Floating Bar */}
        <header className="lg:hidden sticky top-3 z-30 mx-4 mt-3 apple-glass rounded-full px-4 py-2.5 flex items-center justify-between">
          <button
            onClick={() => setMobileOpen(true)}
            className="p-2 rounded-full bg-[var(--bg-subtle)]"
          >
            <Menu className="w-4 h-4" />
          </button>
          <span className="font-bold text-sm tracking-tight">Gymmy Studio</span>
          <ThemeSwitchButton compact />
        </header>

        <main className="flex-1 px-4 sm:px-6 lg:px-8 py-6 max-w-[1440px] w-full mx-auto">
          <Outlet />
        </main>
      </div>
    </div>
  );
};
