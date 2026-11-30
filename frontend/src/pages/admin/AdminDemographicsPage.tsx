import React, { useEffect, useMemo, useState } from 'react';
import {
  Bar,
  BarChart,
  CartesianGrid,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from 'recharts';
import { Clock, Flame, Users } from 'lucide-react';
import { apiFetch } from '../../lib/api';
import type { AdminDemographicsAnalytics } from '../../types/api';

export const AdminDemographicsPage: React.FC = () => {
  const [data, setData] = useState<AdminDemographicsAnalytics | null>(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    apiFetch<AdminDemographicsAnalytics>('/api/admin/analytics/demographics')
      .then(setData)
      .finally(() => setLoading(false));
  }, []);

  const hoursRange = Array.from({ length: 18 }, (_, i) => i + 6); // 06:00 a 23:00 hs
  const daysOrder = ['Lun', 'Mar', 'Mié', 'Jue', 'Vie', 'Sáb', 'Dom'];

  const maxScore = useMemo(() => {
    let m = 1;
    (data?.peak_heatmap || []).forEach((c) => {
      const val = c.workouts + c.sessions;
      if (val > m) m = val;
    });
    return m;
  }, [data]);

  const getCell = (dayIdx: number, hour: number) => {
    return data?.peak_heatmap?.find((c) => c.day_index === dayIdx && c.hour === hour);
  };

  return (
    <div className="space-y-6">
      <div className="flex flex-col sm:flex-row sm:items-end justify-between gap-3">
        <div>
          <p className="text-xs font-semibold uppercase tracking-wider text-[var(--text-secondary)]">
            Comunidad & Tráfico
          </p>
          <h1 className="text-2xl sm:text-3xl font-bold tracking-tight mt-0.5">
            Demografía, Horarios Pico & Progreso Colectivo
          </h1>
        </div>
        {data?.peak_window_summary && (
          <div className="inline-flex items-center gap-2 px-4 py-2 rounded-full bg-[#007AFF]/12 text-[#007AFF] text-xs font-bold">
            <Clock className="w-4 h-4" />
            <span>{data.peak_window_summary}</span>
          </div>
        )}
      </div>

      {loading ? (
        <div className="apple-card p-12 text-center text-sm text-[var(--text-secondary)]">
          Procesando distribución demográfica y mapa horario...
        </div>
      ) : (
        <>
          {/* Peak Hours 7 x 18 Heatmap */}
          <section className="apple-card p-6 space-y-4">
            <div className="flex items-center justify-between">
              <div>
                <h2 className="text-base font-bold">Mapa de Calor de Días y Franjas Horarias</h2>
                <p className="text-xs text-[var(--text-secondary)]">
                  Concentración combinada de entrenamientos e inicios de sesión (06:00 a 23:00 hs)
                </p>
              </div>
            </div>

            <div className="overflow-x-auto">
              <div className="min-w-[680px] space-y-1.5">
                <div className="grid grid-cols-[56px_repeat(18,minmax(0,1fr))] gap-1 text-[10px] text-[var(--text-tertiary)] font-mono">
                  <span />
                  {hoursRange.map((h) => (
                    <span key={h} className="text-center">
                      {String(h).padStart(2, '0')}h
                    </span>
                  ))}
                </div>

                {daysOrder.map((dName, dIdx) => (
                  <div
                    key={dName}
                    className="grid grid-cols-[56px_repeat(18,minmax(0,1fr))] gap-1 items-center"
                  >
                    <span className="text-xs font-semibold text-[var(--text-secondary)]">{dName}</span>
                    {hoursRange.map((h) => {
                      const cell = getCell(dIdx, h);
                      const val = (cell?.workouts || 0) + (cell?.sessions || 0);
                      const ratio = val / maxScore;
                      const style =
                        val === 0
                          ? undefined
                          : {
                              backgroundColor: `rgba(0, 122, 255, ${Math.max(0.18, Math.min(0.95, ratio))})`,
                            };
                      return (
                        <div
                          key={h}
                          title={`${dName} ${h}:00 — ${cell?.workouts || 0} workouts, ${
                            cell?.sessions || 0
                          } logins`}
                          style={style}
                          className={`h-7 rounded-md transition-all ${
                            val === 0 ? 'bg-[var(--bg-subtle)]' : ''
                          }`}
                        />
                      );
                    })}
                  </div>
                ))}
              </div>
            </div>
          </section>

          {/* Demographic Distributions */}
          <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
            <section className="apple-card p-5 space-y-3">
              <div className="flex items-center justify-between">
                <h3 className="text-sm font-bold">Por Nivel de Experiencia</h3>
                <Users className="w-4 h-4 text-[#007AFF]" />
              </div>
              <div className="space-y-3">
                {(data?.by_experience || []).map((item) => (
                  <div key={item.key} className="space-y-1">
                    <div className="flex justify-between text-xs">
                      <span>{item.label}</span>
                      <span className="font-bold tabular-nums">
                        {item.count} ({item.percentage}%)
                      </span>
                    </div>
                    <div className="h-2 rounded-full bg-[var(--bg-subtle)] overflow-hidden">
                      <div
                        className="h-full rounded-full bg-[#007AFF]"
                        style={{ width: `${item.percentage}%` }}
                      />
                    </div>
                  </div>
                ))}
              </div>
            </section>

            <section className="apple-card p-5 space-y-3">
              <div className="flex items-center justify-between">
                <h3 className="text-sm font-bold">Por Objetivo Físico</h3>
                <Flame className="w-4 h-4 text-[#34C759]" />
              </div>
              <div className="space-y-3">
                {(data?.by_objetive || []).map((item) => (
                  <div key={item.key} className="space-y-1">
                    <div className="flex justify-between text-xs">
                      <span>{item.label}</span>
                      <span className="font-bold tabular-nums">
                        {item.count} ({item.percentage}%)
                      </span>
                    </div>
                    <div className="h-2 rounded-full bg-[var(--bg-subtle)] overflow-hidden">
                      <div
                        className="h-full rounded-full bg-[#34C759]"
                        style={{ width: `${item.percentage}%` }}
                      />
                    </div>
                  </div>
                ))}
              </div>
            </section>

            <section className="apple-card p-5 space-y-3">
              <div className="flex items-center justify-between">
                <h3 className="text-sm font-bold">Distribución Etaria & IMC</h3>
                <span className="text-xs font-bold text-[#FF9500] tabular-nums">
                  IMC medio: {data?.avg_bmi || '—'}
                </span>
              </div>
              <div className="space-y-2.5">
                {(data?.by_age_range || []).map((item) => (
                  <div key={item.key} className="space-y-1">
                    <div className="flex justify-between text-xs">
                      <span>{item.label}</span>
                      <span className="font-bold tabular-nums">
                        {item.count} ({item.percentage}%)
                      </span>
                    </div>
                    <div className="h-2 rounded-full bg-[var(--bg-subtle)] overflow-hidden">
                      <div
                        className="h-full rounded-full bg-[#FF9500]"
                        style={{ width: `${item.percentage}%` }}
                      />
                    </div>
                  </div>
                ))}
              </div>
            </section>
          </div>

          {/* Collective Progress by Experience Level */}
          <section className="apple-card p-6 space-y-4">
            <div>
              <h2 className="text-base font-bold">Progreso Colectivo Comparado por Nivel</h2>
              <p className="text-xs text-[var(--text-secondary)]">
                Volumen medio por sesión, frecuencia semanal y esfuerzo percibido según segmento
              </p>
            </div>

            <div className="grid grid-cols-1 lg:grid-cols-12 gap-6 items-center">
              <div className="lg:col-span-6 h-56">
                <ResponsiveContainer width="100%" height="100%">
                  <BarChart data={data?.progress_by_experience || []}>
                    <CartesianGrid strokeDasharray="3 3" stroke="rgba(134,134,139,0.16)" />
                    <XAxis dataKey="experience" tick={{ fontSize: 11, fill: '#86868b' }} />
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
                    <Bar
                      dataKey="avg_volume_per_workout"
                      name="Volumen medio / sesión (kg)"
                      fill="#5856D6"
                      radius={[8, 8, 0, 0]}
                    />
                  </BarChart>
                </ResponsiveContainer>
              </div>

              <div className="lg:col-span-6 grid grid-cols-1 sm:grid-cols-3 gap-3">
                {(data?.progress_by_experience || []).map((row) => (
                  <div key={row.experience} className="p-4 rounded-2xl bg-[var(--bg-subtle)] space-y-1.5">
                    <p className="text-xs font-bold text-[#007AFF]">{row.experience}</p>
                    <p className="text-xl font-bold tabular-nums">
                      {row.avg_weekly_workouts}{' '}
                      <span className="text-xs font-normal text-[var(--text-secondary)]">sem</span>
                    </p>
                    <p className="text-[11px] text-[var(--text-secondary)] tabular-nums">
                      {row.avg_volume_per_workout.toLocaleString('es-AR')} kg / sesión
                    </p>
                    <p className="text-[11px] text-[var(--text-secondary)] tabular-nums">
                      RPE medio: {row.avg_rpe || '—'} · {row.users_count} atletas
                    </p>
                  </div>
                ))}
              </div>
            </div>
          </section>
        </>
      )}
    </div>
  );
};
