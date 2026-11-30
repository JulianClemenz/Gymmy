import React, { useEffect, useMemo, useState } from 'react';
import { Search, Shield, User } from 'lucide-react';
import { apiFetch, formatExperience, formatObjetive } from '../../lib/api';
import type { UserProfile } from '../../types/api';

export const AdminUsersPage: React.FC = () => {
  const [users, setUsers] = useState<UserProfile[]>([]);
  const [search, setSearch] = useState('');
  const [roleFilter, setRoleFilter] = useState<'all' | 'client' | 'admin'>('all');
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    apiFetch<{ total: number; users: UserProfile[] }>('/api/admin/stats/users')
      .then((res) => setUsers(res?.users || []))
      .finally(() => setLoading(false));
  }, []);

  const filtered = useMemo(() => {
    return users.filter((u) => {
      if (roleFilter !== 'all' && u.role !== roleFilter) return false;
      const q = search.trim().toLowerCase();
      if (!q) return true;
      return (
        (u.name || '').toLowerCase().includes(q) ||
        (u.last_name || '').toLowerCase().includes(q) ||
        (u.email || '').toLowerCase().includes(q) ||
        (u.user_name || '').toLowerCase().includes(q)
      );
    });
  }, [users, search, roleFilter]);

  return (
    <div className="space-y-6">
      <div>
        <p className="text-xs font-semibold uppercase tracking-wider text-[var(--text-secondary)]">
          Directorio & Estado de Sesión
        </p>
        <h1 className="text-2xl sm:text-3xl font-bold tracking-tight mt-0.5">
          Usuarios Registrados ({users.length})
        </h1>
      </div>

      <div className="apple-card p-4 flex flex-col sm:flex-row gap-3">
        <div className="relative flex-1">
          <Search className="w-4 h-4 text-[var(--text-tertiary)] absolute left-3.5 top-1/2 -translate-y-1/2" />
          <input
            value={search}
            onChange={(e) => setSearch(e.target.value)}
            placeholder="Buscar por nombre, usuario o email..."
            className="w-full pl-10 pr-4 py-2 text-sm apple-pill-input"
          />
        </div>
        <div className="flex gap-1.5">
          {[
            { id: 'all', label: 'Todos' },
            { id: 'client', label: 'Clientes' },
            { id: 'admin', label: 'Admins' },
          ].map((opt) => (
            <button
              key={opt.id}
              onClick={() => setRoleFilter(opt.id as any)}
              className={`px-3.5 py-2 rounded-full text-xs font-semibold cursor-pointer ${
                roleFilter === opt.id
                  ? 'bg-[#007AFF] text-white'
                  : 'bg-[var(--bg-subtle)] text-[var(--text-secondary)]'
              }`}
            >
              {opt.label}
            </button>
          ))}
        </div>
      </div>

      {loading ? (
        <div className="apple-card p-12 text-center text-sm text-[var(--text-secondary)]">
          Cargando directorio de usuarios...
        </div>
      ) : (
        <div className="apple-card overflow-hidden">
          <div className="overflow-x-auto">
            <table className="w-full text-left text-xs">
              <thead>
                <tr className="border-b border-[var(--border-hairline)] bg-[var(--bg-subtle)]/50 text-[10px] uppercase text-[var(--text-tertiary)]">
                  <th className="p-4 font-bold">Usuario</th>
                  <th className="p-4 font-bold">Rol</th>
                  <th className="p-4 font-bold">Experiencia & Objetivo</th>
                  <th className="p-4 font-bold">Biometría / IMC</th>
                  <th className="p-4 font-bold text-right">Sesión Activa</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-[var(--border-hairline)]">
                {filtered.map((u) => (
                  <tr key={u.id} className="hover:bg-[var(--bg-subtle)]/35">
                    <td className="p-4">
                      <p className="font-bold text-sm">
                        {u.name} {u.last_name}
                      </p>
                      <p className="text-[11px] text-[var(--text-secondary)]">
                        @{u.user_name} · {u.email}
                      </p>
                    </td>
                    <td className="p-4">
                      {u.role === 'admin' ? (
                        <span className="inline-flex items-center gap-1 px-2.5 py-1 rounded-full bg-[#5856D6]/15 text-[#5856D6] font-bold">
                          <Shield className="w-3 h-3" /> Admin
                        </span>
                      ) : (
                        <span className="inline-flex items-center gap-1 px-2.5 py-1 rounded-full bg-[var(--bg-subtle)] text-[var(--text-secondary)] font-semibold">
                          <User className="w-3 h-3" /> Atleta
                        </span>
                      )}
                    </td>
                    <td className="p-4 text-[var(--text-secondary)]">
                      {formatExperience(u.experience)} · {formatObjetive(u.objetive)}
                    </td>
                    <td className="p-4 tabular-nums">
                      {u.weight > 0 ? `${u.weight} kg · ${u.height} cm` : '—'}
                      {u.bmi > 0 && (
                        <span className="ml-1.5 text-[11px] text-[var(--text-secondary)]">
                          (IMC {u.bmi})
                        </span>
                      )}
                    </td>
                    <td className="p-4 text-right">
                      <span
                        className={`inline-flex items-center gap-1.5 px-2.5 py-1 rounded-full text-[10px] font-bold ${
                          u.is_active
                            ? 'bg-[#34C759]/15 text-[#34C759]'
                            : 'bg-[var(--bg-subtle)] text-[var(--text-tertiary)]'
                        }`}
                      >
                        <span
                          className={`w-2 h-2 rounded-full ${
                            u.is_active ? 'bg-[#34C759]' : 'bg-[var(--text-tertiary)]'
                          }`}
                        />
                        {u.is_active ? 'Online' : 'Inactiva'}
                      </span>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>
      )}
    </div>
  );
};
