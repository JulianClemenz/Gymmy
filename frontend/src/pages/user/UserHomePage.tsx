import React, { useEffect, useState } from 'react';
import { useNavigate } from 'react-router-dom';
import {
  ArrowUpRight,
  Calendar,
  CheckCircle2,
  ChevronRight,
  Copy,
  Dumbbell,
  Flame,
  Play,
  Sparkles,
  TrendingUp,
  Zap,
} from 'lucide-react';
import { useAuth } from '../../context/AuthContext';
import { apiFetch, formatExperience, formatObjetive } from '../../lib/api';
import type { Routine, UserAdvancedAnalytics, Workout } from '../../types/api';

// Concentric Apple Fitness Rings SVG
const FitnessRings: React.FC<{
  movePct: number;
  adherencePct: number;
  streakPct: number;
}> = ({ movePct, adherencePct, streakPct }) => {
  const clamp = (v: number) => Math.max(6, Math.min(100, v || 0));
  const rings = [
    { r: 54, pct: clamp(movePct), color: '#FA114F', bg: 'rgba(250,17,79,0.16)' },
    { r: 40, pct: clamp(adherencePct), color: '#34C759', bg: 'rgba(52,199,89,0.16)' },
    { r: 26, pct: clamp(streakPct), color: '#007AFF', bg: 'rgba(0,122,255,0.16)' },
  ];

  return (
    <svg viewBox="0 0 132 132" className="w-32 h-32 sm:w-36 sm:h-36 shrink-0 -rotate-90">
      {rings.map((ring, idx) => {
        const c = 2 * Math.PI * ring.r;
        const offset = c - (ring.pct / 100) * c;
        return (
          <g key={idx}>
            <circle
              cx="66"
              cy="66"
              r={ring.r}
              fill="none"
              stroke={ring.bg}
              strokeWidth="10"
            />
            <circle
              cx="66"
              cy="66"
              r={ring.r}
              fill="none"
              stroke={ring.color}
              strokeWidth="10"
              strokeLinecap="round"
              strokeDasharray={c}
              strokeDashoffset={offset}
              className="transition-all duration-700 ease-out"
            />
          </g>
        );
      })}
    </svg>
  );
};

export const UserHomePage: React.FC = () => {
  const { user } = useAuth();
  const navigate = useNavigate();
  const [analytics, setAnalytics] = useState<UserAdvancedAnalytics | null>(null);
  const [routines, setRoutines] = useState<Routine[]>([]);
  const [templates, setTemplates] = useState<Routine[]>([]);
  const [recentWorkouts, setRecentWorkouts] = useState<Workout[]>([]);
  const [loading, setLoading] = useState(true);
  const [cloningId, setCloningId] = useState<string | null>(null);

  const loadDashboard = async () => {
    setLoading(true);
    try {
      const [anaRes, routRes, tplRes, workRes] = await Promise.all([
        apiFetch<UserAdvancedAnalytics>('/api/workouts/analytics?range=30d').catch(() => null),
        apiFetch<Routine[]>('/api/routines').catch(() => []),
        apiFetch<Routine[]>('/api/routines/templates').catch(() => []),
        apiFetch<Workout[]>('/api/workouts').catch(() => []),
      ]);
      setAnalytics(anaRes);
      setRoutines(routRes || []);
      setTemplates(tplRes || []);
      setRecentWorkouts((workRes || []).slice(0, 4));
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    loadDashboard();
  }, []);

  const handleCloneTemplate = async (tpl: Routine) => {
    setCloningId(tpl.id);
    try {
      const cloned = await apiFetch<Routine>(`/api/routines/${tpl.id}/clone`, {
        method: 'POST',
        body: JSON.stringify({}),
      });
      setRoutines((prev) => [cloned, ...prev]);
      navigate(`/app/routines`);
    } catch {
      // ignore
    } finally {
      setCloningId(null);
    }
  };

  const weeklyGoal = analytics?.weekly_goal || user?.weekly_goal || 3;
  const doneThisWeek = analytics?.workouts_this_week || 0;
  const movePct = (doneThisWeek / Math.max(1, weeklyGoal)) * 100;
  const adherencePct = analytics?.adherence_pct || (doneThisWeek > 0 ? 90 : 10);
  const streakWeeks = analytics?.current_streak_weeks || 0;
  const streakPct = Math.min(100, (streakWeeks / 4) * 100);

  return (
    <div className="space-y-6">
      {/* Greeting Header */}
      <div className="flex items-end justify-between">
        <div>
          <p className="text-xs font-semibold uppercase tracking-wider text-[var(--text-secondary)]">
            Resumen de Actividad
          </p>
          <h1 className="text-2xl sm:text-3xl font-bold tracking-tight mt-0.5">
            Hola, {user?.name || user?.user_name || 'Atleta'}
          </h1>
        </div>
        <div className="hidden sm:flex items-center gap-2 text-xs font-medium px-3 py-1.5 rounded-full bg-[var(--bg-subtle)] text-[var(--text-secondary)]">
          <span>{formatExperience(user?.experience)}</span>
          <span>·</span>
          <span>{formatObjetive(user?.objetive)}</span>
        </div>
      </div>

      {/* Apple Fitness Activity Rings Hero Card */}
      <section className="apple-card p-5 sm:p-6">
        <div className="flex flex-col sm:flex-row items-center gap-6">
          <FitnessRings movePct={movePct} adherencePct={adherencePct} streakPct={streakPct} />

          <div className="flex-1 w-full grid grid-cols-3 sm:grid-cols-3 gap-3">
            <div className="p-3 rounded-2xl bg-[var(--bg-subtle)]">
              <p className="text-[11px] font-semibold text-[#FA114F] uppercase tracking-wide">Meta Semanal</p>
              <p className="text-xl sm:text-2xl font-bold tabular-nums mt-1">
                {doneThisWeek}
                <span className="text-sm font-medium text-[var(--text-secondary)]">/{weeklyGoal}</span>
              </p>
              <p className="text-[11px] text-[var(--text-secondary)] mt-0.5">entrenamientos</p>
            </div>

            <div className="p-3 rounded-2xl bg-[var(--bg-subtle)]">
              <p className="text-[11px] font-semibold text-[#34C759] uppercase tracking-wide">Cumplimiento</p>
              <p className="text-xl sm:text-2xl font-bold tabular-nums mt-1">
                {analytics?.adherence_pct ? `${analytics.adherence_pct}%` : '—'}
              </p>
              <p className="text-[11px] text-[var(--text-secondary)] mt-0.5">plan vs. real</p>
            </div>

            <div className="p-3 rounded-2xl bg-[var(--bg-subtle)]">
              <p className="text-[11px] font-semibold text-[#007AFF] uppercase tracking-wide">Racha Activa</p>
              <p className="text-xl sm:text-2xl font-bold tabular-nums mt-1">
                {streakWeeks} <span className="text-sm font-medium text-[var(--text-secondary)]">sem</span>
              </p>
              <p className="text-[11px] text-[var(--text-secondary)] mt-0.5">
                récord: {analytics?.best_streak_weeks || 0} sem
              </p>
            </div>
          </div>
        </div>

        {/* Secondary Weekly Volume Strip */}
        <div className="mt-5 pt-4 border-t border-[var(--border-hairline)] flex flex-wrap items-center justify-between gap-3">
          <div className="flex items-center gap-2.5">
            <div className="w-8 h-8 rounded-full bg-[#FF9500]/15 text-[#FF9500] flex items-center justify-center">
              <TrendingUp className="w-4 h-4" />
            </div>
            <div>
              <p className="text-xs font-semibold">
                Volumen esta semana:{' '}
                <span className="tabular-nums font-bold">
                  {(analytics?.volume_this_week_kg || 0).toLocaleString('es-AR')} kg
                </span>
              </p>
              <p className="text-[11px] text-[var(--text-secondary)]">
                Promedio histórico: {analytics?.weekly_frequency || 0} sesiones/semana
              </p>
            </div>
          </div>
          <button
            onClick={() => navigate('/app/progress')}
            className="inline-flex items-center gap-1 text-xs font-semibold text-[#007AFF] hover:underline cursor-pointer"
          >
            <span>Ver Progreso 360°</span>
            <ArrowUpRight className="w-3.5 h-3.5" />
          </button>
        </div>
      </section>

      {/* Smart Coach Insights */}
      {analytics?.insights && analytics.insights.length > 0 && (
        <section className="grid grid-cols-1 sm:grid-cols-2 gap-3">
          {analytics.insights.slice(0, 2).map((ins, i) => (
            <div
              key={i}
              className="apple-card p-4 flex items-start gap-3.5 border-l-4"
              style={{
                borderLeftColor:
                  ins.type === 'positive' ? '#34C759' : ins.type === 'warning' ? '#FF9500' : '#007AFF',
              }}
            >
              <div className="p-2 rounded-full bg-[var(--bg-subtle)] shrink-0 mt-0.5">
                <Sparkles className="w-4 h-4 text-[#007AFF]" />
              </div>
              <div>
                <h3 className="text-xs font-bold">{ins.title}</h3>
                <p className="text-xs text-[var(--text-secondary)] mt-0.5 leading-relaxed">{ins.message}</p>
              </div>
            </div>
          ))}
        </section>
      )}

      {/* Quick Start Routine Section */}
      <section className="space-y-3">
        <div className="flex items-center justify-between">
          <h2 className="text-lg font-bold tracking-tight">Entrenar ahora</h2>
          <button
            onClick={() => navigate('/app/routines')}
            className="text-xs font-semibold text-[#007AFF] flex items-center gap-0.5 cursor-pointer"
          >
            <span>Mis rutinas</span>
            <ChevronRight className="w-4 h-4" />
          </button>
        </div>

        {loading ? (
          <div className="apple-card p-8 text-center text-xs text-[var(--text-secondary)]">
            Cargando tus rutinas...
          </div>
        ) : routines.length === 0 ? (
          <div className="apple-card p-6 text-center space-y-3">
            <div className="w-12 h-12 rounded-2xl bg-[#007AFF]/12 text-[#007AFF] flex items-center justify-center mx-auto">
              <Dumbbell className="w-6 h-6" />
            </div>
            <h3 className="font-bold text-base">Todavía no tenés rutinas propias</h3>
            <p className="text-xs text-[var(--text-secondary)] max-w-sm mx-auto">
              Podés crear una desde cero o clonar abajo una Plantilla Oficial diseñada para tu nivel{' '}
              <strong>{formatExperience(user?.experience)}</strong>.
            </p>
            <button
              onClick={() => navigate('/app/routines')}
              className="px-5 py-2.5 rounded-full bg-[#007AFF] text-white text-xs font-semibold shadow-md cursor-pointer"
            >
              Armar mi primera rutina
            </button>
          </div>
        ) : (
          <div className="grid grid-cols-1 sm:grid-cols-2 gap-3.5">
            {routines.slice(0, 4).map((r) => (
              <div key={r.id} className="apple-card p-4 sm:p-5 flex flex-col justify-between gap-4">
                <div>
                  <div className="flex items-start justify-between gap-2">
                    <h3 className="font-bold text-base capitalize leading-snug">{r.name}</h3>
                    <span className="px-2.5 py-0.5 rounded-full text-[11px] font-semibold bg-[var(--bg-subtle)] text-[var(--text-secondary)] shrink-0 tabular-nums">
                      {r.exercise_list?.length || 0} ej.
                    </span>
                  </div>
                  {r.description && (
                    <p className="text-xs text-[var(--text-secondary)] line-clamp-2 mt-1">{r.description}</p>
                  )}
                  <div className="flex flex-wrap gap-1.5 mt-3">
                    {(r.exercise_list || []).slice(0, 3).map((ex, idx) => (
                      <span
                        key={idx}
                        className="text-[11px] px-2 py-0.5 rounded-lg bg-[var(--bg-subtle)] text-[var(--text-secondary)]"
                      >
                        {ex.exercise_name || 'Ejercicio'}
                      </span>
                    ))}
                    {(r.exercise_list?.length || 0) > 3 && (
                      <span className="text-[11px] px-2 py-0.5 rounded-lg bg-[var(--bg-subtle)] text-[var(--text-tertiary)]">
                        +{(r.exercise_list?.length || 0) - 3}
                      </span>
                    )}
                  </div>
                </div>

                <button
                  onClick={() => navigate(`/app/workout/live/${r.id}`)}
                  disabled={!r.exercise_list || r.exercise_list.length === 0}
                  className="w-full py-2.5 px-4 rounded-full bg-[#007AFF] hover:bg-[#0071E3] disabled:opacity-40 text-white text-xs font-semibold flex items-center justify-center gap-2 shadow-[0_6px_16px_rgba(0,122,255,0.28)] transition-all active:scale-95 cursor-pointer"
                >
                  <Play className="w-3.5 h-3.5 fill-current" />
                  <span>Iniciar entrenamiento</span>
                </button>
              </div>
            ))}
          </div>
        )}
      </section>

      {/* Recommended Templates for User Profile */}
      {templates.length > 0 && (
        <section className="space-y-3">
          <div className="flex items-center justify-between">
            <div>
              <h2 className="text-lg font-bold tracking-tight">Plantillas Oficiales para vos</h2>
              <p className="text-xs text-[var(--text-secondary)]">
                Clonalas en un toque y adaptá los pesos a tu gusto
              </p>
            </div>
          </div>

          <div className="grid grid-cols-1 sm:grid-cols-2 gap-3.5">
            {templates.slice(0, 2).map((tpl) => (
              <div key={tpl.id} className="apple-card p-4 sm:p-5 flex flex-col justify-between gap-3">
                <div>
                  <div className="flex items-center gap-2 mb-1.5">
                    {tpl.is_recommended && (
                      <span className="inline-flex items-center gap-1 px-2.5 py-0.5 rounded-full text-[10px] font-bold bg-[#34C759]/15 text-[#34C759]">
                        <Zap className="w-3 h-3" /> Para tu perfil
                      </span>
                    )}
                    <span className="text-[11px] text-[var(--text-secondary)]">
                      {formatExperience(tpl.target_experience)}
                    </span>
                  </div>
                  <h3 className="font-bold text-base">{tpl.name}</h3>
                  <p className="text-xs text-[var(--text-secondary)] mt-1 line-clamp-2">{tpl.description}</p>
                </div>

                <button
                  onClick={() => handleCloneTemplate(tpl)}
                  disabled={cloningId === tpl.id}
                  className="w-full py-2.5 px-4 rounded-full bg-[var(--bg-subtle)] hover:bg-[#007AFF] hover:text-white text-xs font-semibold flex items-center justify-center gap-1.5 transition-colors cursor-pointer"
                >
                  <Copy className="w-3.5 h-3.5" />
                  <span>{cloningId === tpl.id ? 'Clonando...' : 'Clonar en Mis Rutinas'}</span>
                </button>
              </div>
            ))}
          </div>
        </section>
      )}

      {/* Recent Workouts History Preview */}
      {recentWorkouts.length > 0 && (
        <section className="space-y-3">
          <div className="flex items-center justify-between">
            <h2 className="text-lg font-bold tracking-tight">Últimas sesiones</h2>
            <button
              onClick={() => navigate('/app/progress')}
              className="text-xs font-semibold text-[#007AFF] cursor-pointer"
            >
              Historial completo
            </button>
          </div>
          <div className="apple-card divide-y divide-[var(--border-hairline)]">
            {recentWorkouts.map((w) => (
              <div key={w.id} className="p-4 flex items-center justify-between gap-3">
                <div className="flex items-center gap-3 min-w-0">
                  <div className="w-10 h-10 rounded-2xl bg-[#34C759]/12 text-[#34C759] flex items-center justify-center shrink-0">
                    <CheckCircle2 className="w-5 h-5" />
                  </div>
                  <div className="min-w-0">
                    <p className="text-sm font-semibold truncate capitalize">{w.routine_name}</p>
                    <p className="text-xs text-[var(--text-secondary)] flex items-center gap-2">
                      <span className="inline-flex items-center gap-1">
                        <Calendar className="w-3 h-3" />
                        {new Date(w.done_at).toLocaleDateString('es-AR', {
                          day: 'numeric',
                          month: 'short',
                        })}
                      </span>
                      {w.duration_seconds > 0 && (
                        <span>· {Math.round(w.duration_seconds / 60)} min</span>
                      )}
                      {w.rpe > 0 && <span>· RPE {w.rpe}/10</span>}
                    </p>
                  </div>
                </div>
                <div className="text-right shrink-0">
                  <p className="text-sm font-bold tabular-nums">
                    {(w.total_volume || 0).toLocaleString('es-AR')} kg
                  </p>
                  <p className="text-[11px] text-[var(--text-secondary)]">
                    {w.exercises?.length || 0} ejercicios
                  </p>
                </div>
              </div>
            ))}
          </div>
        </section>
      )}
    </div>
  );
};
