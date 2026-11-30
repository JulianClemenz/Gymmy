import React, { useState } from 'react';
import { Link, useNavigate } from 'react-router-dom';
import { ArrowRight, Check, Flame, Sparkles, ShieldCheck, UserCheck } from 'lucide-react';
import { useAuth } from '../context/AuthContext';
import { apiFetch } from '../lib/api';
import { ThemeSwitchButton } from '../components/AppleLayouts';

export const LoginPage: React.FC = () => {
  const { login } = useAuth();
  const navigate = useNavigate();
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [error, setError] = useState('');
  const [submitting, setSubmitting] = useState(false);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError('');
    setSubmitting(true);
    try {
      const loggedUser = await login(email.trim(), password);
      navigate(loggedUser.role === 'admin' ? '/admin' : '/app');
    } catch (err: any) {
      setError(err?.message || 'Credenciales inválidas. Revisá tu email y contraseña.');
    } finally {
      setSubmitting(false);
    }
  };

  const quickDemoLogin = async (demoEmail: string) => {
    setError('');
    setEmail(demoEmail);
    setPassword('Gymmy1234');
    setSubmitting(true);
    try {
      const loggedUser = await login(demoEmail, 'Gymmy1234');
      navigate(loggedUser.role === 'admin' ? '/admin' : '/app');
    } catch (err: any) {
      setError(err?.message || 'Asegurate de que el servidor Go esté encendido en localhost:8080');
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <div className="min-h-screen bg-[var(--bg-canvas)] text-[var(--text-primary)] flex flex-col justify-between p-4 sm:p-8 relative overflow-hidden">
      {/* Subtle Ambient Apple Glows */}
      <div className="pointer-events-none fixed -top-40 -right-32 w-96 h-96 rounded-full bg-[#007AFF]/15 blur-3xl" />
      <div className="pointer-events-none fixed -bottom-40 -left-32 w-96 h-96 rounded-full bg-[#FA114F]/15 blur-3xl" />

      <header className="max-w-5xl w-full mx-auto flex items-center justify-between z-10">
        <div className="flex items-center gap-2.5">
          <div className="w-9 h-9 rounded-2xl bg-gradient-to-br from-[#FA114F] via-[#FF375F] to-[#FF9500] flex items-center justify-center shadow-md">
            <Flame className="w-5 h-5 text-white fill-white/90" />
          </div>
          <span className="font-bold text-xl tracking-tight">Gymmy</span>
        </div>
        <ThemeSwitchButton />
      </header>

      <main className="max-w-md w-full mx-auto my-8 z-10">
        <div className="text-center mb-7">
          <span className="inline-flex items-center gap-1.5 px-3 py-1 rounded-full text-xs font-semibold bg-[#007AFF]/10 text-[#007AFF] mb-3">
            <Sparkles className="w-3.5 h-3.5" /> Entrenamiento inteligente
          </span>
          <h1 className="text-3xl sm:text-4xl font-bold tracking-tight">Iniciá sesión</h1>
          <p className="text-sm text-[var(--text-secondary)] mt-2">
            Tus rutinas, sobrecarga progresiva y métricas en un solo lugar.
          </p>
        </div>

        <div className="apple-card p-6 sm:p-8">
          <form onSubmit={handleSubmit} className="space-y-4">
            <div>
              <label className="block text-xs font-semibold text-[var(--text-secondary)] mb-1.5 ml-1">
                Correo electrónico
              </label>
              <input
                type="email"
                required
                value={email}
                onChange={(e) => setEmail(e.target.value)}
                placeholder="nombre@ejemplo.com"
                className="w-full px-4 py-3 text-sm apple-pill-input"
              />
            </div>

            <div>
              <label className="block text-xs font-semibold text-[var(--text-secondary)] mb-1.5 ml-1">
                Contraseña
              </label>
              <input
                type="password"
                required
                value={password}
                onChange={(e) => setPassword(e.target.value)}
                placeholder="••••••••"
                className="w-full px-4 py-3 text-sm apple-pill-input"
              />
            </div>

            {error && (
              <div className="p-3 rounded-2xl bg-[#FF3B30]/10 border border-[#FF3B30]/20 text-[#FF3B30] text-xs font-medium">
                {error}
              </div>
            )}

            <button
              type="submit"
              disabled={submitting}
              className="w-full py-3.5 px-5 rounded-full bg-[#007AFF] hover:bg-[#0071E3] text-white font-semibold text-sm shadow-[0_8px_20px_rgba(0,122,255,0.32)] transition-all active:scale-[0.98] disabled:opacity-60 flex items-center justify-center gap-2 cursor-pointer"
            >
              <span>{submitting ? 'Ingresando...' : 'Continuar'}</span>
              <ArrowRight className="w-4 h-4" />
            </button>
          </form>

          {/* Quick Demo Access Pills */}
          <div className="mt-6 pt-5 border-t border-[var(--border-hairline)]">
            <p className="text-[11px] font-semibold uppercase tracking-wider text-[var(--text-tertiary)] text-center mb-3">
              Acceso rápido Demo (con datos precargados)
            </p>
            <div className="grid grid-cols-2 gap-2.5">
              <button
                type="button"
                onClick={() => quickDemoLogin('mateo@gymmy.app')}
                disabled={submitting}
                className="flex items-center justify-center gap-1.5 py-2.5 px-3 rounded-2xl bg-[var(--bg-subtle)] hover:bg-[#007AFF]/12 hover:text-[#007AFF] text-xs font-semibold transition-all cursor-pointer"
              >
                <UserCheck className="w-3.5 h-3.5" />
                <span>Cliente Demo</span>
              </button>
              <button
                type="button"
                onClick={() => quickDemoLogin('admin@gymmy.app')}
                disabled={submitting}
                className="flex items-center justify-center gap-1.5 py-2.5 px-3 rounded-2xl bg-[var(--bg-subtle)] hover:bg-[#5856D6]/15 hover:text-[#5856D6] text-xs font-semibold transition-all cursor-pointer"
              >
                <ShieldCheck className="w-3.5 h-3.5" />
                <span>Admin Demo</span>
              </button>
            </div>
          </div>
        </div>

        <p className="text-center text-xs text-[var(--text-secondary)] mt-6">
          ¿Todavía no tenés cuenta?{' '}
          <Link to="/register" className="text-[#007AFF] font-semibold hover:underline">
            Creá tu perfil en 1 minuto
          </Link>
        </p>
      </main>

      <footer className="text-center text-[11px] text-[var(--text-tertiary)]">
        Gymmy · Diseñado para precisión y constancia
      </footer>
    </div>
  );
};

export const RegisterPage: React.FC = () => {
  const { login } = useAuth();
  const navigate = useNavigate();
  const [step, setStep] = useState<1 | 2>(1);
  const [error, setError] = useState('');
  const [submitting, setSubmitting] = useState(false);

  const [form, setForm] = useState({
    name: '',
    last_name: '',
    user_name: '',
    email: '',
    password: '',
    birth_date: '2000-05-15',
    weight: '72',
    height: '174',
    experience: 'beginner',
    objetive: 'maintain',
    weekly_goal: 3,
  });

  const handleNext = (e: React.FormEvent) => {
    e.preventDefault();
    if (form.password.length < 7) {
      setError('La contraseña debe tener al menos 7 caracteres.');
      return;
    }
    setError('');
    setStep(2);
  };

  const handleRegister = async (e: React.FormEvent) => {
    e.preventDefault();
    setError('');
    setSubmitting(true);
    try {
      await apiFetch('/register', {
        method: 'POST',
        body: JSON.stringify({
          name: form.name.trim(),
          last_name: form.last_name.trim(),
          user_name: form.user_name.trim(),
          email: form.email.trim(),
          password: form.password,
          birth_date: new Date(form.birth_date).toISOString(),
          role: 'client',
          weight: parseFloat(form.weight) || 70,
          height: parseFloat(form.height) || 170,
          experience: form.experience,
          objetive: form.objetive,
          weekly_goal: form.weekly_goal,
        }),
      });
      await login(form.email.trim(), form.password);
      navigate('/app');
    } catch (err: any) {
      setError(err?.message || 'No se pudo completar el registro.');
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <div className="min-h-screen bg-[var(--bg-canvas)] text-[var(--text-primary)] flex flex-col justify-between p-4 sm:p-8">
      <header className="max-w-5xl w-full mx-auto flex items-center justify-between">
        <Link to="/login" className="flex items-center gap-2.5">
          <div className="w-9 h-9 rounded-2xl bg-gradient-to-br from-[#FA114F] via-[#FF375F] to-[#FF9500] flex items-center justify-center shadow-md">
            <Flame className="w-5 h-5 text-white fill-white/90" />
          </div>
          <span className="font-bold text-xl tracking-tight">Gymmy</span>
        </Link>
        <ThemeSwitchButton />
      </header>

      <main className="max-w-lg w-full mx-auto my-6">
        <div className="flex items-center justify-center gap-2 mb-5">
          <span className={`h-1.5 w-12 rounded-full transition-colors ${step >= 1 ? 'bg-[#007AFF]' : 'bg-[var(--bg-subtle)]'}`} />
          <span className={`h-1.5 w-12 rounded-full transition-colors ${step >= 2 ? 'bg-[#007AFF]' : 'bg-[var(--bg-subtle)]'}`} />
        </div>

        <div className="text-center mb-6">
          <h1 className="text-2xl sm:text-3xl font-bold tracking-tight">
            {step === 1 ? 'Creá tu cuenta Gymmy' : 'Personalizá tu plan'}
          </h1>
          <p className="text-sm text-[var(--text-secondary)] mt-1">
            {step === 1
              ? 'Tus datos básicos para sincronizar tus entrenamientos.'
              : 'Usaremos estos datos para recomendarte rutinas y medir tu progreso.'}
          </p>
        </div>

        <div className="apple-card p-6 sm:p-8">
          {step === 1 ? (
            <form onSubmit={handleNext} className="space-y-4">
              <div className="grid grid-cols-2 gap-3">
                <div>
                  <label className="block text-xs font-semibold text-[var(--text-secondary)] mb-1">Nombre</label>
                  <input
                    required
                    value={form.name}
                    onChange={(e) => setForm({ ...form, name: e.target.value })}
                    placeholder="Julián"
                    className="w-full px-3.5 py-2.5 text-sm apple-pill-input"
                  />
                </div>
                <div>
                  <label className="block text-xs font-semibold text-[var(--text-secondary)] mb-1">Apellido</label>
                  <input
                    required
                    value={form.last_name}
                    onChange={(e) => setForm({ ...form, last_name: e.target.value })}
                    placeholder="Pérez"
                    className="w-full px-3.5 py-2.5 text-sm apple-pill-input"
                  />
                </div>
              </div>

              <div>
                <label className="block text-xs font-semibold text-[var(--text-secondary)] mb-1">Usuario</label>
                <input
                  required
                  minLength={5}
                  value={form.user_name}
                  onChange={(e) => setForm({ ...form, user_name: e.target.value })}
                  placeholder="julian_gym"
                  className="w-full px-3.5 py-2.5 text-sm apple-pill-input"
                />
              </div>

              <div>
                <label className="block text-xs font-semibold text-[var(--text-secondary)] mb-1">Email</label>
                <input
                  type="email"
                  required
                  value={form.email}
                  onChange={(e) => setForm({ ...form, email: e.target.value })}
                  placeholder="julian@email.com"
                  className="w-full px-3.5 py-2.5 text-sm apple-pill-input"
                />
              </div>

              <div>
                <label className="block text-xs font-semibold text-[var(--text-secondary)] mb-1">
                  Contraseña (mín. 7 caracteres)
                </label>
                <input
                  type="password"
                  required
                  minLength={7}
                  value={form.password}
                  onChange={(e) => setForm({ ...form, password: e.target.value })}
                  placeholder="••••••••"
                  className="w-full px-3.5 py-2.5 text-sm apple-pill-input"
                />
              </div>

              {error && (
                <div className="p-3 rounded-2xl bg-[#FF3B30]/10 text-[#FF3B30] text-xs font-medium">{error}</div>
              )}

              <button
                type="submit"
                className="w-full py-3.5 rounded-full bg-[#007AFF] text-white font-semibold text-sm shadow-lg hover:bg-[#0071E3] transition-all cursor-pointer"
              >
                Siguiente paso
              </button>
            </form>
          ) : (
            <form onSubmit={handleRegister} className="space-y-5">
              <div className="grid grid-cols-3 gap-3">
                <div>
                  <label className="block text-xs font-semibold text-[var(--text-secondary)] mb-1">Nacimiento</label>
                  <input
                    type="date"
                    required
                    value={form.birth_date}
                    onChange={(e) => setForm({ ...form, birth_date: e.target.value })}
                    className="w-full px-3 py-2.5 text-xs apple-pill-input"
                  />
                </div>
                <div>
                  <label className="block text-xs font-semibold text-[var(--text-secondary)] mb-1">Peso (kg)</label>
                  <input
                    type="number"
                    step="0.1"
                    required
                    value={form.weight}
                    onChange={(e) => setForm({ ...form, weight: e.target.value })}
                    className="w-full px-3 py-2.5 text-sm apple-pill-input tabular-nums"
                  />
                </div>
                <div>
                  <label className="block text-xs font-semibold text-[var(--text-secondary)] mb-1">Altura (cm)</label>
                  <input
                    type="number"
                    required
                    value={form.height}
                    onChange={(e) => setForm({ ...form, height: e.target.value })}
                    className="w-full px-3 py-2.5 text-sm apple-pill-input tabular-nums"
                  />
                </div>
              </div>

              <div>
                <label className="block text-xs font-semibold text-[var(--text-secondary)] mb-2">
                  Nivel de experiencia
                </label>
                <div className="grid grid-cols-3 gap-2">
                  {[
                    { id: 'beginner', label: 'Principiante' },
                    { id: 'intermediate', label: 'Intermedio' },
                    { id: 'advanced', label: 'Avanzado' },
                  ].map((opt) => (
                    <button
                      type="button"
                      key={opt.id}
                      onClick={() => setForm({ ...form, experience: opt.id })}
                      className={`py-2.5 px-2 rounded-2xl text-xs font-semibold border transition-all cursor-pointer ${
                        form.experience === opt.id
                          ? 'bg-[#007AFF] text-white border-[#007AFF] shadow-sm'
                          : 'bg-[var(--bg-subtle)] border-transparent text-[var(--text-secondary)]'
                      }`}
                    >
                      {opt.label}
                    </button>
                  ))}
                </div>
              </div>

              <div>
                <label className="block text-xs font-semibold text-[var(--text-secondary)] mb-2">Objetivo principal</label>
                <div className="grid grid-cols-3 gap-2">
                  {[
                    { id: 'lose_weight', label: 'Perder peso' },
                    { id: 'gain_weight', label: 'Ganar masa' },
                    { id: 'maintain', label: 'Mantener' },
                  ].map((opt) => (
                    <button
                      type="button"
                      key={opt.id}
                      onClick={() => setForm({ ...form, objetive: opt.id })}
                      className={`py-2.5 px-2 rounded-2xl text-xs font-semibold border transition-all cursor-pointer ${
                        form.objetive === opt.id
                          ? 'bg-[#34C759] text-white border-[#34C759] shadow-sm'
                          : 'bg-[var(--bg-subtle)] border-transparent text-[var(--text-secondary)]'
                      }`}
                    >
                      {opt.label}
                    </button>
                  ))}
                </div>
              </div>

              <div>
                <div className="flex justify-between text-xs font-semibold mb-1.5">
                  <span className="text-[var(--text-secondary)]">Meta semanal</span>
                  <span className="text-[#007AFF] tabular-nums">{form.weekly_goal} días / semana</span>
                </div>
                <input
                  type="range"
                  min={1}
                  max={7}
                  value={form.weekly_goal}
                  onChange={(e) => setForm({ ...form, weekly_goal: Number(e.target.value) })}
                  className="w-full accent-[#007AFF]"
                />
              </div>

              {error && (
                <div className="p-3 rounded-2xl bg-[#FF3B30]/10 text-[#FF3B30] text-xs font-medium">{error}</div>
              )}

              <div className="flex gap-3">
                <button
                  type="button"
                  onClick={() => setStep(1)}
                  className="px-5 py-3 rounded-full bg-[var(--bg-subtle)] text-xs font-semibold cursor-pointer"
                >
                  Atrás
                </button>
                <button
                  type="submit"
                  disabled={submitting}
                  className="flex-1 py-3.5 rounded-full bg-[#007AFF] text-white font-semibold text-sm shadow-lg hover:bg-[#0071E3] transition-all flex items-center justify-center gap-2 cursor-pointer"
                >
                  <Check className="w-4 h-4" />
                  <span>{submitting ? 'Creando perfil...' : 'Comenzar en Gymmy'}</span>
                </button>
              </div>
            </form>
          )}
        </div>

        <p className="text-center text-xs text-[var(--text-secondary)] mt-5">
          ¿Ya tenés cuenta?{' '}
          <Link to="/login" className="text-[#007AFF] font-semibold hover:underline">
            Iniciá sesión
          </Link>
        </p>
      </main>

      <div />
    </div>
  );
};
