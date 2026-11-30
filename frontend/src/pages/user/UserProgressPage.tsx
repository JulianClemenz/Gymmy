import React, { useEffect, useMemo, useState } from 'react';
import {
  Area,
  AreaChart,
  Bar,
  BarChart,
  CartesianGrid,
  PolarAngleAxis,
  PolarGrid,
  Radar,
  RadarChart,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from 'recharts';
import {
  Award,
  Calendar,
  ChevronDown,
  ChevronUp,
  Clock,
  Flame,
  Target,
  Trash2,
  TrendingUp,
} from 'lucide-react';
import { apiFetch, formatCategory } from '../../lib/api';
import type { UserAdvancedAnalytics, Workout } from '../../types/api';

const ConsistencyHeatmap: React.FC<{ days: { date: string; workouts: number; volume_kg: number }[] }> = ({
  days,
}) => {
  const map = useMemo(() => {
    const m = new Map<string, number>();
    days.forEach((d) => m.set(d.date, d.workouts));
    return m;
  }, [days]);

  // Últimas 20 semanas (140 días)
  const cells = useMemo(() => {
    const list: { date: string; count: number }[] = [];
    const today = new Date();
    for (let i = 139; i >= 0; i--) {
      const dt = new Date(today);
      dt.setDate(today.getDate() - i);
      const iso = dt.toISOString().slice(0, 10);
      list.push({ date: iso, count: map.get(iso) || 0 });
    }
    return list;
  }, [map]);

  return (
    <div className="overflow-x-auto pb-1">
      <div className="grid grid-rows-7 grid-flow-col gap-1.5 min-w-[440px]">
        {cells.map((c) => {
          const bg =
            c.count === 0
              ? 'bg-[var(--bg-subtle)]'
              : c.count === 1
              ? 'bg-[#34C759]/65'
              : 'bg-[#34C759] shadow-[0_0_8px_rgba(52,199,89,0.45)]';
          return (
            <div
              key={c.date}
              title={`${c.date}: ${c.count} entrenamiento(s)`}
              className={`w-3.5 h-3.5 rounded-[4px] transition-colors ${bg}`}
            />
          );
        })}
      </div>
    </div>
  );
};

export const UserProgressPage: React.FC = () => {
  const [range, setRange] = useState<'30d' | '90d' | '1y' | 'all'>('90d');
  const [data, setData] = useState<UserAdvancedAnalytics | null>(null);
  const [workouts, setWorkouts] = useState<Workout[]>([]);
  const [selectedExId, setSelectedExId] = useState<string>('');
  const [expandedWorkout, setExpandedWorkout] = useState<string | null>(null);
  const [loading, setLoading] = useState(true);

  const loadData = async (r: string) => {
    setLoading(true);
    try {
      const [ana, hist] = await Promise.all([
        apiFetch<UserAdvancedAnalytics>(`/api/workouts/analytics?range=${r}`),
        apiFetch<Workout[]>('/api/workouts').catch(() => []),
      ]);
      setData(ana);
      setWorkouts(hist || []);
      if (ana?.exercise_progress?.length > 0) {
        setSelectedExId((prev) =>
          ana.exercise_progress.some((e) => e.exercise_id === prev)
            ? prev
            : ana.exercise_progress[0].exercise_id
        );
      }
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    loadData(range);
  }, [range]);

  const selectedEx = useMemo(
    () => data?.exercise_progress?.find((e) => e.exercise_id === selectedExId) || null,
    [data, selectedExId]
  );

  const handleDeleteWorkout = async (wId: string) => {
    if (!window.confirm('¿Eliminar este registro del historial?')) return;
    try {
      await apiFetch(`/api/workouts/${wId}`, { method: 'DELETE' });
      await loadData(range);
    } catch {
      // ignore
    }
  };

  return (
    <div className="space-y-6">
      {/* Header + Time Range Selector */}
      <div className="flex flex-col sm:flex-row sm:items-end justify-between gap-3">
        <div>
          <p className="text-xs font-semibold uppercase tracking-wider text-[var(--text-secondary)]">
            Rendimiento & Métricas
          </p>
          <h1 className="text-2xl sm:text-3xl font-bold tracking-tight mt-0.5">Mi Progreso 360°</h1>
        </div>

        <div className="p-1 rounded-full bg-[var(--bg-subtle)] inline-flex self-start">
          {[
            { id: '30d', label: '30D' },
            { id: '90d', label: '90D' },
            { id: '1y', label: '1A' },
            { id: 'all', label: 'Todo' },
          ].map((opt) => (
            <button
              key={opt.id}
              onClick={() => setRange(opt.id as any)}
              className={`px-3.5 py-1.5 rounded-full text-xs font-semibold transition-all cursor-pointer ${
                range === opt.id
                  ? 'bg-[var(--bg-card)] text-[var(--text-primary)] shadow-sm'
                  : 'text-[var(--text-secondary)]'
              }`}
            >
              {opt.label}
            </button>
          ))}
        </div>
      </div>

      {loading && !data ? (
        <div className="apple-card p-10 text-center text-xs text-[var(--text-secondary)]">
          Calculando tus curvas de fuerza y volumen...
        </div>
      ) : (
        <>
          {/* KPI Bento Grid */}
          <div className="grid grid-cols-2 sm:grid-cols-4 gap-3">
            <div className="apple-card p-4">
              <div className="flex items-center gap-1.5 text-[#FA114F] text-[11px] font-bold uppercase">
                <TrendingUp className="w-3.5 h-3.5" /> Tonelaje
              </div>
              <p className="text-xl sm:text-2xl font-bold tabular-nums mt-1.5">
                {((data?.total_volume_kg || 0) / 1000).toFixed(1)}{' '}
                <span className="text-xs font-medium text-[var(--text-secondary)]">ton</span>
              </p>
              <p className="text-[11px] text-[var(--text-secondary)] mt-0.5 tabular-nums">
                {(data?.total_volume_kg || 0).toLocaleString('es-AR')} kg movidos
              </p>
            </div>

            <div className="apple-card p-4">
              <div className="flex items-center gap-1.5 text-[#34C759] text-[11px] font-bold uppercase">
                <Target className="w-3.5 h-3.5" /> Adherencia
              </div>
              <p className="text-xl sm:text-2xl font-bold tabular-nums mt-1.5">
                {data?.adherence_pct || 0}%
              </p>
              <p className="text-[11px] text-[var(--text-secondary)] mt-0.5">planificado vs. real</p>
            </div>

            <div className="apple-card p-4">
              <div className="flex items-center gap-1.5 text-[#007AFF] text-[11px] font-bold uppercase">
                <Flame className="w-3.5 h-3.5" /> Racha
              </div>
              <p className="text-xl sm:text-2xl font-bold tabular-nums mt-1.5">
                {data?.current_streak_weeks || 0}{' '}
                <span className="text-xs font-medium text-[var(--text-secondary)]">sem</span>
              </p>
              <p className="text-[11px] text-[var(--text-secondary)] mt-0.5">
                frecuencia: {data?.weekly_frequency || 0}/sem
              </p>
            </div>

            <div className="apple-card p-4">
              <div className="flex items-center gap-1.5 text-[#FF9500] text-[11px] font-bold uppercase">
                <Clock className="w-3.5 h-3.5" /> Sesión Media
              </div>
              <p className="text-xl sm:text-2xl font-bold tabular-nums mt-1.5">
                {data?.avg_duration_minutes || 0}{' '}
                <span className="text-xs font-medium text-[var(--text-secondary)]">min</span>
              </p>
              <p className="text-[11px] text-[var(--text-secondary)] mt-0.5">
                esfuerzo medio RPE {data?.avg_rpe || '—'}
              </p>
            </div>
          </div>

          {/* 1RM & Personal Records Explorer */}
          <section className="apple-card p-5 space-y-4">
            <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-2">
              <div>
                <div className="flex items-center gap-1.5 text-[#007AFF]">
                  <Award className="w-4 h-4" />
                  <h2 className="text-base font-bold">Récords Personales (PRs) y Evolución 1RM</h2>
                </div>
                <p className="text-xs text-[var(--text-secondary)]">
                  Fuerza máxima teórica calculada con fórmula de Epley serie por serie
                </p>
              </div>
            </div>

            {!data?.exercise_progress || data.exercise_progress.length === 0 ? (
              <p className="text-xs text-[var(--text-secondary)] py-6 text-center">
                Registrá tus primeros entrenamientos para desbloquear tu curva de fuerza y PRs.
              </p>
            ) : (
              <>
                {/* Exercise Selector Pills */}
                <div className="flex gap-2 overflow-x-auto pb-1">
                  {data.exercise_progress.map((ex) => (
                    <button
                      key={ex.exercise_id}
                      onClick={() => setSelectedExId(ex.exercise_id)}
                      className={`px-3.5 py-1.5 rounded-full text-xs font-semibold whitespace-nowrap transition-all cursor-pointer ${
                        selectedExId === ex.exercise_id
                          ? 'bg-[#007AFF] text-white shadow-sm'
                          : 'bg-[var(--bg-subtle)] text-[var(--text-secondary)]'
                      }`}
                    >
                      {ex.exercise_name}
                    </button>
                  ))}
                </div>

                {selectedEx && (
                  <div className="space-y-4">
                    <div className="grid grid-cols-3 gap-2.5">
                      <div className="p-3 rounded-2xl bg-[var(--bg-subtle)]">
                        <p className="text-[10px] font-semibold uppercase text-[var(--text-secondary)]">
                          1RM Estimado
                        </p>
                        <p className="text-lg font-bold text-[#007AFF] tabular-nums mt-0.5">
                          {selectedEx.best_1rm > 0 ? `${selectedEx.best_1rm} kg` : 'Peso corp.'}
                        </p>
                      </div>
                      <div className="p-3 rounded-2xl bg-[var(--bg-subtle)]">
                        <p className="text-[10px] font-semibold uppercase text-[var(--text-secondary)]">
                          Peso Máximo
                        </p>
                        <p className="text-lg font-bold tabular-nums mt-0.5">
                          {selectedEx.max_weight > 0 ? `${selectedEx.max_weight} kg` : '—'}
                        </p>
                      </div>
                      <div className="p-3 rounded-2xl bg-[var(--bg-subtle)]">
                        <p className="text-[10px] font-semibold uppercase text-[var(--text-secondary)]">
                          Mejor Serie
                        </p>
                        <p className="text-sm sm:text-base font-bold tabular-nums mt-1 truncate">
                          {selectedEx.best_set_label}
                        </p>
                      </div>
                    </div>

                    {selectedEx.timeline && selectedEx.timeline.length > 0 && (
                      <div className="h-56 w-full">
                        <ResponsiveContainer width="100%" height="100%">
                          <AreaChart data={selectedEx.timeline}>
                            <defs>
                              <linearGradient id="grad1rm" x1="0" y1="0" x2="0" y2="1">
                                <stop offset="5%" stopColor="#007AFF" stopOpacity={0.35} />
                                <stop offset="95%" stopColor="#007AFF" stopOpacity={0} />
                              </linearGradient>
                            </defs>
                            <CartesianGrid strokeDasharray="3 3" stroke="rgba(134,134,139,0.16)" />
                            <XAxis
                              dataKey="date"
                              tick={{ fontSize: 11, fill: '#86868b' }}
                              tickFormatter={(v) => v.slice(5)}
                            />
                            <YAxis tick={{ fontSize: 11, fill: '#86868b' }} width={40} />
                            <Tooltip
                              contentStyle={{
                                borderRadius: '16px',
                                border: 'none',
                                backgroundColor: '#1c1c1e',
                                color: '#fff',
                                fontSize: '12px',
                              }}
                            />
                            <Area
                              type="monotone"
                              dataKey="estimated_1rm"
                              name="1RM Estimado (kg)"
                              stroke="#007AFF"
                              strokeWidth={2.5}
                              fill="url(#grad1rm)"
                            />
                            <Area
                              type="monotone"
                              dataKey="max_weight"
                              name="Peso Máx (kg)"
                              stroke="#34C759"
                              strokeWidth={2}
                              fillOpacity={0}
                            />
                          </AreaChart>
                        </ResponsiveContainer>
                      </div>
                    )}
                  </div>
                )}
              </>
            )}
          </section>

          {/* Muscle Balance Radar + Weekly Volume */}
          <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
            <section className="apple-card p-5 space-y-3">
              <div>
                <h2 className="text-base font-bold">Balance Muscular</h2>
                <p className="text-xs text-[var(--text-secondary)]">
                  Distribución real de series efectivas por grupo muscular
                </p>
              </div>

              {data?.muscle_distribution && data.muscle_distribution.length > 0 ? (
                <>
                  <div className="h-56 w-full">
                    <ResponsiveContainer width="100%" height="100%">
                      <RadarChart data={data.muscle_distribution}>
                        <PolarGrid stroke="rgba(134,134,139,0.22)" />
                        <PolarAngleAxis dataKey="label" tick={{ fontSize: 11, fill: '#86868b' }} />
                        <Radar
                          name="Series"
                          dataKey="sets"
                          stroke="#FA114F"
                          fill="#FA114F"
                          fillOpacity={0.32}
                          strokeWidth={2}
                        />
                        <Tooltip
                          contentStyle={{
                            borderRadius: '14px',
                            border: 'none',
                            backgroundColor: '#1c1c1e',
                            color: '#fff',
                            fontSize: '12px',
                          }}
                        />
                      </RadarChart>
                    </ResponsiveContainer>
                  </div>

                  <div className="space-y-1.5 pt-1">
                    {data.category_distribution.map((c) => (
                      <div key={c.label} className="flex items-center justify-between text-xs">
                        <span className="text-[var(--text-secondary)]">{formatCategory(c.label)}</span>
                        <span className="font-semibold tabular-nums">
                          {c.sets} series ({c.percentage}%)
                        </span>
                      </div>
                    ))}
                  </div>
                </>
              ) : (
                <p className="text-xs text-[var(--text-secondary)] py-10 text-center">Sin datos aún</p>
              )}
            </section>

            <section className="apple-card p-5 space-y-3">
              <div>
                <h2 className="text-base font-bold">Tonelaje por Semana</h2>
                <p className="text-xs text-[var(--text-secondary)]">
                  Evolución del volumen total levantado (kg)
                </p>
              </div>

              {data?.volume_over_time && data.volume_over_time.length > 0 ? (
                <div className="h-64 w-full">
                  <ResponsiveContainer width="100%" height="100%">
                    <BarChart data={data.volume_over_time}>
                      <CartesianGrid strokeDasharray="3 3" stroke="rgba(134,134,139,0.16)" />
                      <XAxis
                        dataKey="period"
                        tick={{ fontSize: 10, fill: '#86868b' }}
                        tickFormatter={(v) => v.slice(5)}
                      />
                      <YAxis tick={{ fontSize: 11, fill: '#86868b' }} width={45} />
                      <Tooltip
                        contentStyle={{
                          borderRadius: '14px',
                          border: 'none',
                          backgroundColor: '#1c1c1e',
                          color: '#fff',
                          fontSize: '12px',
                        }}
                      />
                      <Bar dataKey="volume_kg" name="Volumen (kg)" fill="#34C759" radius={[8, 8, 0, 0]} />
                    </BarChart>
                  </ResponsiveContainer>
                </div>
              ) : (
                <p className="text-xs text-[var(--text-secondary)] py-10 text-center">Sin datos aún</p>
              )}
            </section>
          </div>

          {/* Planned vs Actual Adherence */}
          {data?.planned_vs_actual && data.planned_vs_actual.length > 0 && (
            <section className="apple-card p-5 space-y-3">
              <div>
                <h2 className="text-base font-bold">Cumplimiento Planificado vs. Real</h2>
                <p className="text-xs text-[var(--text-secondary)]">
                  Series pactadas en tu rutina frente a las series que completás en promedio
                </p>
              </div>
              <div className="space-y-3">
                {data.planned_vs_actual.map((item) => (
                  <div key={item.routine_id} className="space-y-1.5">
                    <div className="flex items-center justify-between text-xs">
                      <span className="font-semibold capitalize">
                        {item.routine_name}{' '}
                        <span className="text-[var(--text-secondary)] font-normal">
                          ({item.sessions_count} sesiones)
                        </span>
                      </span>
                      <span className="tabular-nums font-bold">
                        {item.avg_actual_sets} / {item.planned_sets} series ({item.completion_pct}%)
                      </span>
                    </div>
                    <div className="h-2 rounded-full bg-[var(--bg-subtle)] overflow-hidden">
                      <div
                        className="h-full rounded-full bg-gradient-to-r from-[#007AFF] to-[#34C759]"
                        style={{ width: `${Math.min(100, item.completion_pct)}%` }}
                      />
                    </div>
                  </div>
                ))}
              </div>
            </section>
          )}

          {/* Consistency Heatmap */}
          <section className="apple-card p-5 space-y-3">
            <div className="flex items-center justify-between">
              <div>
                <h2 className="text-base font-bold">Mapa de Calor de Constancia</h2>
                <p className="text-xs text-[var(--text-secondary)]">Últimas 20 semanas de actividad</p>
              </div>
              <span className="text-xs font-semibold text-[#34C759] tabular-nums">
                {data?.total_workouts || 0} sesiones totales
              </span>
            </div>
            <ConsistencyHeatmap days={data?.activity_heatmap || []} />
          </section>

          {/* Detailed Workout Log History */}
          <section className="space-y-3">
            <h2 className="text-lg font-bold tracking-tight">Historial de Entrenamientos</h2>
            {workouts.length === 0 ? (
              <div className="apple-card p-8 text-center text-xs text-[var(--text-secondary)]">
                Aún no registraste entrenamientos.
              </div>
            ) : (
              <div className="space-y-2.5">
                {workouts.map((w) => {
                  const isExp = expandedWorkout === w.id;
                  return (
                    <div key={w.id} className="apple-card overflow-hidden">
                      <div
                        onClick={() => setExpandedWorkout(isExp ? null : w.id)}
                        className="p-4 flex items-center justify-between gap-3 cursor-pointer hover:bg-[var(--bg-subtle)]/50 transition-colors"
                      >
                        <div className="min-w-0">
                          <h3 className="font-bold text-sm sm:text-base capitalize truncate">
                            {w.routine_name}
                          </h3>
                          <p className="text-xs text-[var(--text-secondary)] flex items-center gap-2 mt-0.5">
                            <span className="inline-flex items-center gap-1">
                              <Calendar className="w-3 h-3" />
                              {new Date(w.done_at).toLocaleDateString('es-AR', {
                                day: '2-digit',
                                month: 'short',
                                year: 'numeric',
                              })}
                            </span>
                            {w.duration_seconds > 0 && (
                              <span>· {Math.round(w.duration_seconds / 60)} min</span>
                            )}
                            {w.rpe > 0 && <span>· RPE {w.rpe}/10</span>}
                          </p>
                        </div>

                        <div className="flex items-center gap-3 shrink-0">
                          <div className="text-right">
                            <p className="text-sm font-bold tabular-nums">
                              {(w.total_volume || 0).toLocaleString('es-AR')} kg
                            </p>
                            <p className="text-[11px] text-[var(--text-secondary)]">
                              {w.exercises?.length || 0} ej.
                            </p>
                          </div>
                          {isExp ? (
                            <ChevronUp className="w-4 h-4 text-[var(--text-secondary)]" />
                          ) : (
                            <ChevronDown className="w-4 h-4 text-[var(--text-secondary)]" />
                          )}
                        </div>
                      </div>

                      {isExp && (
                        <div className="px-4 pb-4 pt-2 border-t border-[var(--border-hairline)] space-y-3 bg-[var(--bg-subtle)]/40">
                          {w.notes && (
                            <p className="text-xs italic text-[var(--text-secondary)]">“{w.notes}”</p>
                          )}
                          <div className="space-y-2">
                            {(w.exercises || []).map((ex, idx) => (
                              <div key={idx} className="p-3 rounded-2xl bg-[var(--bg-card)] text-xs">
                                <p className="font-bold mb-1.5">{ex.exercise_name || 'Ejercicio'}</p>
                                <div className="flex flex-wrap gap-1.5">
                                  {(ex.sets || []).map((s, si) => (
                                    <span
                                      key={si}
                                      className="px-2.5 py-1 rounded-lg bg-[var(--bg-subtle)] tabular-nums font-medium"
                                    >
                                      S{s.set_number}: {s.weight}kg × {s.repetitions}
                                    </span>
                                  ))}
                                </div>
                              </div>
                            ))}
                          </div>
                          <div className="flex justify-end">
                            <button
                              onClick={() => handleDeleteWorkout(w.id)}
                              className="inline-flex items-center gap-1 text-xs font-semibold text-[#FF3B30] hover:underline cursor-pointer"
                            >
                              <Trash2 className="w-3.5 h-3.5" /> Eliminar registro
                            </button>
                          </div>
                        </div>
                      )}
                    </div>
                  );
                })}
              </div>
            )}
          </section>
        </>
      )}
    </div>
  );
};
