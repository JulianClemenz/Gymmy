import React, { useMemo, useState } from 'react';
import {
  Area,
  AreaChart,
  CartesianGrid,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from 'recharts';
import { Check, Lock, Plus, Scale, User } from 'lucide-react';
import { useAuth } from '../../context/AuthContext';
import { apiFetch, formatExperience, formatObjetive } from '../../lib/api';
import type { UserProfile } from '../../types/api';

export const UserProfilePage: React.FC = () => {
  const { user, setUserState } = useAuth();
  const [newWeight, setNewWeight] = useState('');
  const [weightNote, setWeightNote] = useState('');
  const [weightMsg, setWeightMsg] = useState('');

  // Profile Edit State
  const [editForm, setEditForm] = useState({
    name: user?.name || '',
    last_name: user?.last_name || '',
    user_name: user?.user_name || '',
    email: user?.email || '',
    height: String(user?.height || 170),
    weight: String(user?.weight || 70),
    experience: user?.experience || 'beginner',
    objetive: user?.objetive || 'maintain',
    weekly_goal: user?.weekly_goal || 3,
  });
  const [profileMsg, setProfileMsg] = useState('');
  const [savingProfile, setSavingProfile] = useState(false);

  // Password Change State
  const [pwForm, setPwForm] = useState({
    current_password: '',
    new_password: '',
    confirm_password: '',
  });
  const [pwMsg, setPwMsg] = useState('');

  const weightChartData = useMemo(() => {
    const hist = user?.weight_history || [];
    return hist.map((item) => ({
      date: new Date(item.date).toLocaleDateString('es-AR', { day: '2-digit', month: '2-digit' }),
      weight: item.weight,
    }));
  }, [user]);

  const weightDelta = useMemo(() => {
    const hist = user?.weight_history || [];
    if (hist.length < 2) return 0;
    return Math.round((hist[hist.length - 1].weight - hist[0].weight) * 10) / 10;
  }, [user]);

  const handleLogWeight = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!user || !newWeight) return;
    setWeightMsg('');
    try {
      const updated = await apiFetch<UserProfile>(`/api/users/${user.id}/weight`, {
        method: 'POST',
        body: JSON.stringify({
          weight: parseFloat(newWeight),
          note: weightNote.trim(),
        }),
      });
      setUserState(updated);
      setEditForm((prev) => ({ ...prev, weight: String(updated.weight) }));
      setNewWeight('');
      setWeightNote('');
      setWeightMsg('Pesaje registrado');
      setTimeout(() => setWeightMsg(''), 2500);
    } catch (err: any) {
      setWeightMsg(err?.message || 'Error al registrar peso');
    }
  };

  const handleSaveProfile = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!user) return;
    setSavingProfile(true);
    setProfileMsg('');
    try {
      const updated = await apiFetch<UserProfile>(`/api/users/${user.id}`, {
        method: 'PUT',
        body: JSON.stringify({
          name: editForm.name.trim(),
          last_name: editForm.last_name.trim(),
          user_name: editForm.user_name.trim(),
          email: editForm.email.trim(),
          height: parseFloat(editForm.height) || user.height,
          weight: parseFloat(editForm.weight) || user.weight,
          experience: editForm.experience,
          objetive: editForm.objetive,
          weekly_goal: Number(editForm.weekly_goal) || 3,
          role: user.role,
        }),
      });
      setUserState(updated);
      setProfileMsg('Perfil actualizado correctamente');
      setTimeout(() => setProfileMsg(''), 3000);
    } catch (err: any) {
      setProfileMsg(err?.message || 'Error al guardar cambios');
    } finally {
      setSavingProfile(false);
    }
  };

  const handlePasswordChange = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!user) return;
    setPwMsg('');
    try {
      await apiFetch(`/api/users/${user.id}/password`, {
        method: 'POST',
        body: JSON.stringify(pwForm),
      });
      setPwForm({ current_password: '', new_password: '', confirm_password: '' });
      setPwMsg('Contraseña actualizada con éxito');
    } catch (err: any) {
      setPwMsg(err?.message || 'Error al cambiar contraseña');
    }
  };

  if (!user) return null;

  return (
    <div className="space-y-6">
      <div>
        <p className="text-xs font-semibold uppercase tracking-wider text-[var(--text-secondary)]">
          Salud & Cuenta
        </p>
        <h1 className="text-2xl sm:text-3xl font-bold tracking-tight mt-0.5">Mi Perfil</h1>
      </div>

      {/* Apple Health Biometric Overview Card */}
      <section className="apple-card p-5 sm:p-6 flex flex-col sm:flex-row items-start sm:items-center justify-between gap-4">
        <div className="flex items-center gap-4">
          <div className="w-16 h-16 rounded-full bg-gradient-to-br from-[#007AFF] to-[#5856D6] text-white flex items-center justify-center text-xl font-bold shadow-md shrink-0">
            {(user.name?.[0] || user.user_name?.[0] || 'U').toUpperCase()}
          </div>
          <div>
            <h2 className="text-xl font-bold">
              {user.name} {user.last_name}
            </h2>
            <p className="text-xs text-[var(--text-secondary)]">
              @{user.user_name} · {user.email}
            </p>
            <div className="flex flex-wrap gap-1.5 mt-2">
              <span className="px-2.5 py-0.5 rounded-full text-[11px] font-semibold bg-[#007AFF]/12 text-[#007AFF]">
                {formatExperience(user.experience)}
              </span>
              <span className="px-2.5 py-0.5 rounded-full text-[11px] font-semibold bg-[#34C759]/12 text-[#34C759]">
                {formatObjetive(user.objetive)}
              </span>
            </div>
          </div>
        </div>

        <div className="grid grid-cols-3 gap-2.5 w-full sm:w-auto">
          <div className="p-3 rounded-2xl bg-[var(--bg-subtle)] text-center">
            <p className="text-[10px] font-semibold uppercase text-[var(--text-secondary)]">Peso</p>
            <p className="text-base font-bold tabular-nums mt-0.5">{user.weight} kg</p>
          </div>
          <div className="p-3 rounded-2xl bg-[var(--bg-subtle)] text-center">
            <p className="text-[10px] font-semibold uppercase text-[var(--text-secondary)]">Altura</p>
            <p className="text-base font-bold tabular-nums mt-0.5">{user.height} cm</p>
          </div>
          <div className="p-3 rounded-2xl bg-[var(--bg-subtle)] text-center">
            <p className="text-[10px] font-semibold uppercase text-[var(--text-secondary)]">IMC</p>
            <p className="text-base font-bold tabular-nums mt-0.5">{user.bmi || '—'}</p>
            <p className="text-[9px] text-[var(--text-secondary)]">{user.bmi_category}</p>
          </div>
        </div>
      </section>

      {/* Body Weight Evolution & Quick Weigh-in */}
      <section className="apple-card p-5 space-y-4">
        <div className="flex items-center justify-between">
          <div>
            <div className="flex items-center gap-1.5 text-[#34C759]">
              <Scale className="w-4 h-4" />
              <h2 className="text-base font-bold text-[var(--text-primary)]">Evolución de Peso Corporal</h2>
            </div>
            <p className="text-xs text-[var(--text-secondary)]">
              Seguimiento alineado a tu objetivo: <strong>{formatObjetive(user.objetive)}</strong>
            </p>
          </div>
          {weightDelta !== 0 && (
            <span className="px-3 py-1 rounded-full text-xs font-bold tabular-nums bg-[var(--bg-subtle)]">
              {weightDelta > 0 ? `+${weightDelta} kg` : `${weightDelta} kg`}
            </span>
          )}
        </div>

        {weightChartData.length > 0 && (
          <div className="h-48 w-full">
            <ResponsiveContainer width="100%" height="100%">
              <AreaChart data={weightChartData}>
                <defs>
                  <linearGradient id="gradWeight" x1="0" y1="0" x2="0" y2="1">
                    <stop offset="5%" stopColor="#34C759" stopOpacity={0.32} />
                    <stop offset="95%" stopColor="#34C759" stopOpacity={0} />
                  </linearGradient>
                </defs>
                <CartesianGrid strokeDasharray="3 3" stroke="rgba(134,134,139,0.16)" />
                <XAxis dataKey="date" tick={{ fontSize: 11, fill: '#86868b' }} />
                <YAxis domain={['auto', 'auto']} tick={{ fontSize: 11, fill: '#86868b' }} width={40} />
                <Tooltip
                  contentStyle={{
                    borderRadius: '14px',
                    border: 'none',
                    backgroundColor: '#1c1c1e',
                    color: '#fff',
                    fontSize: '12px',
                  }}
                />
                <Area
                  type="monotone"
                  dataKey="weight"
                  name="Peso (kg)"
                  stroke="#34C759"
                  strokeWidth={2.5}
                  fill="url(#gradWeight)"
                />
              </AreaChart>
            </ResponsiveContainer>
          </div>
        )}

        <form onSubmit={handleLogWeight} className="flex flex-col sm:flex-row gap-2 pt-2">
          <input
            type="number"
            step="0.1"
            required
            value={newWeight}
            onChange={(e) => setNewWeight(e.target.value)}
            placeholder="Nuevo pesaje (ej. 74.5 kg)"
            className="sm:w-48 px-3.5 py-2.5 text-xs apple-pill-input tabular-nums"
          />
          <input
            type="text"
            value={weightNote}
            onChange={(e) => setWeightNote(e.target.value)}
            placeholder="Nota opcional (ej. En ayunas)"
            className="flex-1 px-3.5 py-2.5 text-xs apple-pill-input"
          />
          <button
            type="submit"
            className="px-4 py-2.5 rounded-full bg-[#34C759] text-white text-xs font-semibold flex items-center justify-center gap-1.5 cursor-pointer shrink-0"
          >
            <Plus className="w-3.5 h-3.5" />
            <span>Registrar pesaje</span>
          </button>
        </form>
        {weightMsg && <p className="text-xs font-semibold text-[#34C759]">{weightMsg}</p>}
      </section>

      {/* Edit Personal Settings */}
      <section className="apple-card p-5 space-y-4">
        <div className="flex items-center gap-1.5">
          <User className="w-4 h-4 text-[#007AFF]" />
          <h2 className="text-base font-bold">Datos Personales y Objetivos</h2>
        </div>

        <form onSubmit={handleSaveProfile} className="space-y-4">
          <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
            <div>
              <label className="block text-xs font-semibold text-[var(--text-secondary)] mb-1">Nombre</label>
              <input
                value={editForm.name}
                onChange={(e) => setEditForm({ ...editForm, name: e.target.value })}
                className="w-full px-3.5 py-2.5 text-sm apple-pill-input"
              />
            </div>
            <div>
              <label className="block text-xs font-semibold text-[var(--text-secondary)] mb-1">Apellido</label>
              <input
                value={editForm.last_name}
                onChange={(e) => setEditForm({ ...editForm, last_name: e.target.value })}
                className="w-full px-3.5 py-2.5 text-sm apple-pill-input"
              />
            </div>
            <div>
              <label className="block text-xs font-semibold text-[var(--text-secondary)] mb-1">Usuario</label>
              <input
                value={editForm.user_name}
                onChange={(e) => setEditForm({ ...editForm, user_name: e.target.value })}
                className="w-full px-3.5 py-2.5 text-sm apple-pill-input"
              />
            </div>
            <div>
              <label className="block text-xs font-semibold text-[var(--text-secondary)] mb-1">Altura (cm)</label>
              <input
                type="number"
                value={editForm.height}
                onChange={(e) => setEditForm({ ...editForm, height: e.target.value })}
                className="w-full px-3.5 py-2.5 text-sm apple-pill-input tabular-nums"
              />
            </div>
            <div>
              <label className="block text-xs font-semibold text-[var(--text-secondary)] mb-1">
                Nivel de experiencia
              </label>
              <select
                value={editForm.experience}
                onChange={(e) => setEditForm({ ...editForm, experience: e.target.value })}
                className="w-full px-3.5 py-2.5 text-sm apple-pill-input"
              >
                <option value="beginner">Principiante</option>
                <option value="intermediate">Intermedio</option>
                <option value="advanced">Avanzado</option>
              </select>
            </div>
            <div>
              <label className="block text-xs font-semibold text-[var(--text-secondary)] mb-1">
                Objetivo principal
              </label>
              <select
                value={editForm.objetive}
                onChange={(e) => setEditForm({ ...editForm, objetive: e.target.value })}
                className="w-full px-3.5 py-2.5 text-sm apple-pill-input"
              >
                <option value="lose_weight">Perder peso</option>
                <option value="gain_weight">Ganar masa</option>
                <option value="maintain">Mantener</option>
              </select>
            </div>
          </div>

          <div>
            <div className="flex justify-between text-xs font-semibold mb-1">
              <span className="text-[var(--text-secondary)]">Meta semanal de entrenamientos</span>
              <span className="text-[#007AFF] tabular-nums">{editForm.weekly_goal} sesiones / semana</span>
            </div>
            <input
              type="range"
              min={1}
              max={7}
              value={editForm.weekly_goal}
              onChange={(e) => setEditForm({ ...editForm, weekly_goal: Number(e.target.value) })}
              className="w-full accent-[#007AFF]"
            />
          </div>

          {profileMsg && <p className="text-xs font-semibold text-[#007AFF]">{profileMsg}</p>}

          <button
            type="submit"
            disabled={savingProfile}
            className="px-6 py-2.5 rounded-full bg-[#007AFF] text-white text-xs font-semibold flex items-center gap-1.5 shadow-sm cursor-pointer"
          >
            <Check className="w-4 h-4" />
            <span>{savingProfile ? 'Guardando...' : 'Guardar cambios'}</span>
          </button>
        </form>
      </section>

      {/* Change Password */}
      <section className="apple-card p-5 space-y-4">
        <div className="flex items-center gap-1.5">
          <Lock className="w-4 h-4 text-[var(--text-secondary)]" />
          <h2 className="text-base font-bold">Seguridad y Contraseña</h2>
        </div>

        <form onSubmit={handlePasswordChange} className="grid grid-cols-1 sm:grid-cols-3 gap-3">
          <input
            type="password"
            required
            placeholder="Contraseña actual"
            value={pwForm.current_password}
            onChange={(e) => setPwForm({ ...pwForm, current_password: e.target.value })}
            className="px-3.5 py-2.5 text-xs apple-pill-input"
          />
          <input
            type="password"
            required
            minLength={7}
            placeholder="Nueva contraseña"
            value={pwForm.new_password}
            onChange={(e) => setPwForm({ ...pwForm, new_password: e.target.value })}
            className="px-3.5 py-2.5 text-xs apple-pill-input"
          />
          <input
            type="password"
            required
            minLength={7}
            placeholder="Confirmar nueva"
            value={pwForm.confirm_password}
            onChange={(e) => setPwForm({ ...pwForm, confirm_password: e.target.value })}
            className="px-3.5 py-2.5 text-xs apple-pill-input"
          />
          <div className="sm:col-span-3 flex items-center justify-between">
            <span className="text-xs text-[#007AFF] font-medium">{pwMsg}</span>
            <button
              type="submit"
              className="px-5 py-2 rounded-full bg-[var(--bg-subtle)] hover:bg-[#007AFF] hover:text-white text-xs font-semibold transition-colors cursor-pointer"
            >
              Actualizar contraseña
            </button>
          </div>
        </form>
      </section>
    </div>
  );
};
