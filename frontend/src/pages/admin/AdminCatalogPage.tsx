import React, { useEffect, useMemo, useState } from 'react';
import { AlertCircle, CheckCircle2, HelpCircle, Sparkles, Star } from 'lucide-react';
import { apiFetch, formatCategory, formatExperience } from '../../lib/api';
import type { AdminCatalogAnalytics } from '../../types/api';

export const AdminCatalogPage: React.FC = () => {
  const [data, setData] = useState<AdminCatalogAnalytics | null>(null);
  const [statusFilter, setStatusFilter] = useState<string>('all');
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    apiFetch<AdminCatalogAnalytics>('/api/admin/analytics/catalog')
      .then(setData)
      .finally(() => setLoading(false));
  }, []);

  const filteredExercises = useMemo(() => {
    const list = data?.exercises || [];
    if (statusFilter === 'all') return list;
    return list.filter((e) => e.status === statusFilter);
  }, [data, statusFilter]);

  const renderBadge = (status: string) => {
    switch (status) {
      case 'star':
        return (
          <span className="inline-flex items-center gap-1 px-2.5 py-1 rounded-full text-[10px] font-bold bg-[#34C759]/15 text-[#34C759]">
            <Star className="w-3 h-3" /> Estrella
          </span>
        );
      case 'skipped':
        return (
          <span className="inline-flex items-center gap-1 px-2.5 py-1 rounded-full text-[10px] font-bold bg-[#FF9500]/15 text-[#FF9500]">
            <AlertCircle className="w-3 h-3" /> Salteado frecuente
          </span>
        );
      case 'orphan':
        return (
          <span className="inline-flex items-center gap-1 px-2.5 py-1 rounded-full text-[10px] font-bold bg-[#FF3B30]/15 text-[#FF3B30]">
            <HelpCircle className="w-3 h-3" /> Huérfano (0 usos)
          </span>
        );
      default:
        return (
          <span className="inline-flex items-center gap-1 px-2.5 py-1 rounded-full text-[10px] font-bold bg-[#007AFF]/12 text-[#007AFF]">
            <CheckCircle2 className="w-3 h-3" /> Saludable
          </span>
        );
    }
  };

  return (
    <div className="space-y-6">
      <div>
        <p className="text-xs font-semibold uppercase tracking-wider text-[var(--text-secondary)]">
          Auditoría de Contenido
        </p>
        <h1 className="text-2xl sm:text-3xl font-bold tracking-tight mt-0.5">
          Inteligencia de Catálogo: Intención vs. Realidad
        </h1>
      </div>

      {loading ? (
        <div className="apple-card p-12 text-center text-sm text-[var(--text-secondary)]">
          Analizando apariciones en rutinas frente a entrenamientos reales...
        </div>
      ) : (
        <>
          {/* Summary KPIs */}
          <div className="grid grid-cols-2 lg:grid-cols-4 gap-4">
            <div className="apple-card p-5">
              <p className="text-xs font-bold uppercase text-[#007AFF]">Catálogo Total</p>
              <p className="text-3xl font-bold tabular-nums mt-1.5">{data?.total_exercises || 0}</p>
              <p className="text-xs text-[var(--text-secondary)] mt-0.5">ejercicios activos</p>
            </div>
            <div className="apple-card p-5">
              <p className="text-xs font-bold uppercase text-[#5856D6]">Plantillas Oficiales</p>
              <p className="text-3xl font-bold tabular-nums mt-1.5">{data?.total_templates || 0}</p>
              <p className="text-xs text-[var(--text-secondary)] mt-0.5">rutinas modelo</p>
            </div>
            <div className="apple-card p-5">
              <p className="text-xs font-bold uppercase text-[#FF9500]">Alta Tasa de Salteo</p>
              <p className="text-3xl font-bold tabular-nums mt-1.5">{data?.high_skip_count || 0}</p>
              <p className="text-xs text-[var(--text-secondary)] mt-0.5">se omiten al entrenar</p>
            </div>
            <div className="apple-card p-5">
              <p className="text-xs font-bold uppercase text-[#FF3B30]">Ejercicios Huérfanos</p>
              <p className="text-3xl font-bold tabular-nums mt-1.5">{data?.orphan_count || 0}</p>
              <p className="text-xs text-[var(--text-secondary)] mt-0.5">sin rutinas ni workouts</p>
            </div>
          </div>

          {/* Content Gaps Alerts */}
          {data?.content_gaps && data.content_gaps.length > 0 && (
            <section className="grid grid-cols-1 md:grid-cols-2 gap-4">
              {data.content_gaps.map((gap, i) => (
                <div
                  key={i}
                  className="apple-card p-5 space-y-2 border-l-4"
                  style={{
                    borderLeftColor:
                      gap.severity === 'warning'
                        ? '#FF9500'
                        : gap.severity === 'ok'
                        ? '#34C759'
                        : '#007AFF',
                  }}
                >
                  <div className="flex items-center justify-between gap-2">
                    <span className="text-xs font-bold flex items-center gap-1.5">
                      <Sparkles className="w-4 h-4 text-[#007AFF]" />
                      {gap.segment}
                    </span>
                    <span className="text-[11px] font-mono tabular-nums px-2.5 py-0.5 rounded-full bg-[var(--bg-subtle)]">
                      Usuarios {gap.users_pct}% vs Catálogo {gap.catalog_pct}%
                    </span>
                  </div>
                  <p className="text-xs text-[var(--text-secondary)] leading-relaxed">
                    {gap.recommendation}
                  </p>
                </div>
              ))}
            </section>
          )}

          {/* Exercise Intelligence Table */}
          <section className="apple-card p-6 space-y-4">
            <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
              <div>
                <h2 className="text-base font-bold">Matriz de Uso por Ejercicio</h2>
                <p className="text-xs text-[var(--text-secondary)]">
                  Comparativa entre cuántas veces se planifica un ejercicio y cuántas veces se entrena realmente
                </p>
              </div>

              <div className="flex flex-wrap gap-1.5">
                {[
                  { id: 'all', label: 'Todos' },
                  { id: 'star', label: 'Estrellas' },
                  { id: 'healthy', label: 'Saludables' },
                  { id: 'skipped', label: 'Salteados' },
                  { id: 'orphan', label: 'Huérfanos' },
                ].map((f) => (
                  <button
                    key={f.id}
                    onClick={() => setStatusFilter(f.id)}
                    className={`px-3 py-1.5 rounded-full text-xs font-semibold cursor-pointer ${
                      statusFilter === f.id
                        ? 'bg-[#007AFF] text-white'
                        : 'bg-[var(--bg-subtle)] text-[var(--text-secondary)]'
                    }`}
                  >
                    {f.label}
                  </button>
                ))}
              </div>
            </div>

            <div className="overflow-x-auto">
              <table className="w-full text-left text-xs">
                <thead>
                  <tr className="border-b border-[var(--border-hairline)] text-[10px] uppercase text-[var(--text-tertiary)]">
                    <th className="pb-2.5 font-bold">Ejercicio</th>
                    <th className="pb-2.5 font-bold">Grupo / Nivel</th>
                    <th className="pb-2.5 font-bold text-center">En Rutinas</th>
                    <th className="pb-2.5 font-bold text-center">En Workouts</th>
                    <th className="pb-2.5 font-bold text-center">Series Reales</th>
                    <th className="pb-2.5 font-bold text-center">% Salteo</th>
                    <th className="pb-2.5 font-bold text-right">Diagnóstico</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-[var(--border-hairline)]">
                  {filteredExercises.map((ex) => (
                    <tr key={ex.exercise_id} className="hover:bg-[var(--bg-subtle)]/40">
                      <td className="py-3 pr-3 font-bold">{ex.name}</td>
                      <td className="py-3 pr-3 text-[var(--text-secondary)]">
                        {ex.muscle_group} · {formatCategory(ex.category)} ({formatExperience(ex.difficulty)})
                      </td>
                      <td className="py-3 text-center tabular-nums font-semibold">
                        {ex.routine_appearances}
                      </td>
                      <td className="py-3 text-center tabular-nums font-bold text-[#007AFF]">
                        {ex.workout_appearances}
                      </td>
                      <td className="py-3 text-center tabular-nums">{ex.total_sets_logged}</td>
                      <td className="py-3 text-center tabular-nums">
                        {ex.expected_appearances > 0 ? `${ex.skip_rate_pct}%` : '—'}
                      </td>
                      <td className="py-3 text-right">{renderBadge(ex.status)}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </section>
        </>
      )}
    </div>
  );
};
