import React from 'react';
import { BrowserRouter, Navigate, Route, Routes } from 'react-router-dom';
import { ThemeProvider } from './context/ThemeContext';
import { AuthProvider, useAuth } from './context/AuthContext';
import { LiveWorkoutProvider } from './context/LiveWorkoutContext';
import { AdminLayout, UserLayout } from './components/AppleLayouts';
import { LoginPage, RegisterPage } from './pages/AuthPages';
import { UserHomePage } from './pages/user/UserHomePage';
import { ExercisesCatalogPage } from './pages/user/ExercisesCatalogPage';
import { RoutinesPage } from './pages/user/RoutinesPage';
import { LiveWorkoutPage } from './pages/user/LiveWorkoutPage';
import { UserProgressPage } from './pages/user/UserProgressPage';
import { UserProfilePage } from './pages/user/UserProfilePage';
import { AdminOverviewPage } from './pages/admin/AdminOverviewPage';
import { AdminCatalogPage } from './pages/admin/AdminCatalogPage';
import { AdminDemographicsPage } from './pages/admin/AdminDemographicsPage';
import { AdminExercisesManagePage } from './pages/admin/AdminExercisesManagePage';
import { AdminTemplatesPage } from './pages/admin/AdminTemplatesPage';
import { AdminUsersPage } from './pages/admin/AdminUsersPage';

const RequireAuth: React.FC<{ role?: 'admin' | 'client'; children: React.ReactNode }> = ({
  role,
  children,
}) => {
  const { user, loading } = useAuth();
  if (loading) {
    return (
      <div className="min-h-screen flex items-center justify-center bg-[var(--bg-canvas)] text-xs text-[var(--text-secondary)]">
        Sincronizando sesión...
      </div>
    );
  }
  if (!user) return <Navigate to="/login" replace />;
  if (role === 'admin' && user.role !== 'admin') return <Navigate to="/app" replace />;
  if (role === 'client' && user.role === 'admin') return <Navigate to="/admin" replace />;
  return <>{children}</>;
};

const RootRedirect: React.FC = () => {
  const { user, loading } = useAuth();
  if (loading) return null;
  if (!user) return <Navigate to="/login" replace />;
  return <Navigate to={user.role === 'admin' ? '/admin' : '/app'} replace />;
};

export const App: React.FC = () => {
  return (
    <ThemeProvider>
      <AuthProvider>
        <LiveWorkoutProvider>
          <BrowserRouter>
            <Routes>
              <Route path="/" element={<RootRedirect />} />
              <Route path="/login" element={<LoginPage />} />
              <Route path="/register" element={<RegisterPage />} />

              {/* User Mobile-First Experience */}
              <Route
                path="/app"
                element={
                  <RequireAuth role="client">
                    <UserLayout />
                  </RequireAuth>
                }
              >
                <Route index element={<UserHomePage />} />
                <Route path="exercises" element={<ExercisesCatalogPage />} />
                <Route path="routines" element={<RoutinesPage />} />
                <Route path="workout/live/:id" element={<LiveWorkoutPage />} />
                <Route path="progress" element={<UserProgressPage />} />
                <Route path="profile" element={<UserProfilePage />} />
              </Route>

              {/* Admin PC-First Studio Console */}
              <Route
                path="/admin"
                element={
                  <RequireAuth role="admin">
                    <AdminLayout />
                  </RequireAuth>
                }
              >
                <Route index element={<AdminOverviewPage />} />
                <Route path="catalog" element={<AdminCatalogPage />} />
                <Route path="demographics" element={<AdminDemographicsPage />} />
                <Route path="exercises" element={<AdminExercisesManagePage />} />
                <Route path="templates" element={<AdminTemplatesPage />} />
                <Route path="users" element={<AdminUsersPage />} />
              </Route>

              <Route path="*" element={<Navigate to="/" replace />} />
            </Routes>
          </BrowserRouter>
        </LiveWorkoutProvider>
      </AuthProvider>
    </ThemeProvider>
  );
};

export default App;
