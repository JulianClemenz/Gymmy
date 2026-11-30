import React, { createContext, useCallback, useContext, useEffect, useState } from 'react';
import { apiFetch } from '../lib/api';
import type { LoginResponse, UserProfile } from '../types/api';

interface AuthContextValue {
  user: UserProfile | null;
  loading: boolean;
  login: (email: string, password: string) => Promise<UserProfile>;
  logout: () => Promise<void>;
  refreshProfile: () => Promise<void>;
  setUserState: (u: UserProfile) => void;
}

const AuthContext = createContext<AuthContextValue>({
  user: null,
  loading: true,
  login: async () => ({} as UserProfile),
  logout: async () => {},
  refreshProfile: async () => {},
  setUserState: () => {},
});

export const AuthProvider: React.FC<{ children: React.ReactNode }> = ({ children }) => {
  const [user, setUser] = useState<UserProfile | null>(() => {
    try {
      const raw = localStorage.getItem('gymmy_user');
      return raw ? JSON.parse(raw) : null;
    } catch {
      return null;
    }
  });
  const [loading, setLoading] = useState<boolean>(true);

  const setUserState = useCallback((u: UserProfile) => {
    setUser(u);
    localStorage.setItem('gymmy_user', JSON.stringify(u));
  }, []);

  const refreshProfile = useCallback(async () => {
    const stored = localStorage.getItem('gymmy_user');
    const token = localStorage.getItem('gymmy_access_token');
    if (!stored || !token) {
      setLoading(false);
      return;
    }
    try {
      const parsed: UserProfile = JSON.parse(stored);
      if (parsed?.id) {
        const fresh = await apiFetch<UserProfile>(`/api/users/${parsed.id}`);
        setUserState(fresh);
      }
    } catch {
      // Si expira definitivamente, el evento unauthorized limpiará el estado
    } finally {
      setLoading(false);
    }
  }, [setUserState]);

  useEffect(() => {
    refreshProfile();
    const handleUnauth = () => setUser(null);
    window.addEventListener('gymmy:unauthorized', handleUnauth);
    return () => window.removeEventListener('gymmy:unauthorized', handleUnauth);
  }, [refreshProfile]);

  const login = async (email: string, password: string): Promise<UserProfile> => {
    const res = await apiFetch<LoginResponse>('/login', {
      method: 'POST',
      body: JSON.stringify({ email, password }),
    });
    localStorage.setItem('gymmy_access_token', res.access_token);
    localStorage.setItem('gymmy_refresh_token', res.refresh_token);
    // Traer perfil completo con IMC e historial de peso
    try {
      const fullProfile = await apiFetch<UserProfile>(`/api/users/${res.user.id}`);
      setUserState(fullProfile);
      return fullProfile;
    } catch {
      setUserState(res.user);
      return res.user;
    }
  };

  const logout = async () => {
    const refreshToken = localStorage.getItem('gymmy_refresh_token');
    if (refreshToken) {
      try {
        await apiFetch('/logout', {
          method: 'POST',
          body: JSON.stringify({ refresh_token: refreshToken }),
        });
      } catch {
        // Ignorar errores de red al salir
      }
    }
    localStorage.removeItem('gymmy_access_token');
    localStorage.removeItem('gymmy_refresh_token');
    localStorage.removeItem('gymmy_user');
    setUser(null);
  };

  return (
    <AuthContext.Provider value={{ user, loading, login, logout, refreshProfile, setUserState }}>
      {children}
    </AuthContext.Provider>
  );
};

export const useAuth = () => useContext(AuthContext);
