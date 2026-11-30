import React, { useEffect, useState } from 'react';
import {
  Area,
  AreaChart,
  CartesianGrid,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from 'recharts';
import {
  Activity,
  AlertTriangle,
  Database,
  Dumbbell,
  Flame,
  TrendingUp,
  Users,
} from 'lucide-react';
import { apiFetch, formatExperience, formatObjetive } from '../../lib/api';
import type { AdminOverviewAnalytics } from '../../types/api';

export const AdminOverviewPage: React.FC = () => {
  const [range, setRange] = useState<'7d' | '30d' | '90d' | 'all'>('30d');
  const [data, setData] = useState<AdminOverviewAnalytics | null>(null);
  const [loading, setLoading] = useState(true);
  const [seeding, setSeeding] = useState(false);
  const [seedNote, setSeedNote] = useState('');

  const loadOverview = async (r: string) => {
    setLoading(true);
    try {
      const res = await apiFetch<AdminOverviewAnalytics>(`/api/admin/analytics/overview?range=${r}`);
      setData(res);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    loadOverview(range);
  }, [range]);

  const handleRunSeed = async () => {
    setSeeding(true);
    setSeedNote('');
    try {
      const res = await apiFetch<{ message: string }>('/api/admin/seed', { method: 'POST' });
      setSeedNote(res.message);
      await loadOverview(range);
      setTimeout(() => setSeedNote(''), 4000);
    } finally {
      setSeeding(false);
    }
  };

  return (
    <div className="space-y-6">
      {/* Top Executive Header */}
      <div className="flex flex-col md:flex-row md:items-end justify-between gap-4">
        <div>
          <p className="text-xs font-semibold uppercase tracking-wider text-[var(--text-secondary)]">
            Visión Ejecutiva
          </p>
          <h1 className="text-2xl sm:text-3xl font-bold tracking-tight mt-0.5">
            Pulso de Plataforma & Retención
          </h1>
        </div>

        <div className="flex flex-wrap items-center gap-2.5">
          <button
            onClick={handleRunSeed}
            disabled={seeding}
            className="inline-flex items-center gap-1.5 px-3.5 py-2 rounded-full bg-[var(--bg-subtle)] hover:bg-[#007AFF]/12 hover:text-[#007AFF] text-xs font-semibold transition-colors cursor-pointer"
          >
            <Database className="w-3.5 h-3.5" />
            <span>{seeding ? 'Verificando...' : 'Verificar Datos Demo'}</span>
          </button>

          <div className="p-1 rounded-full bg-[var(--bg-subtle)] inline-flex">
            {[
              { id: '7d', label: '7D' },
              { id: '30d', label: '30D' },
              { id: '90d', label: '90D' },
              { id: 'all', label: 'Histórico' },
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
      </div>

      {seedNote && (
        <div className="p-3.5 rounded-2xl bg-[#34C759]/12 text-[#34C759] text-xs font-semibold">
          {seedNote}
        </div>
      )}

      {loading && !data ? (
        <div className="apple-card p-12 text-center text-sm text-[var(--text-secondary)]">
          Cargando analítica global...
        </div>
      ) : (
        <>
          {/* KPI Bento Grid */}
          <div className="grid grid-cols-1 sm:grid-cols-2 xl:grid-cols-4 gap-4">
            <div className="apple-card p-5">
              <div className="flex items-center justify-between">
                <span className="text-xs font-bold uppercase tracking-wider text-[#007AFF]">
                  Usuarios Activos
                </span>
                <Users className="w-4 h-4 text-[#007AFF]" />
              </div>
              <p className="text-3xl font-bold tabular-nums mt-2">
                {data?.active_users_30d || 0}
                <span className="text-sm font-normal text-[var(--text-secondary)]">
                  {' '}
                  / {data?.total_clients || 0} clientes
                </span>
              </p>
              <p className="text-xs text-[var(--text-secondary)] mt-1 tabular-nums">
                WAU (7d): <strong>{data?.active_users_7d || 0}</strong> · Sesiones online:{' '}
                <strong className="text-[#34C759]">{data?.live_sessions || 0}</strong>
              </p>
            </div>

            <div className="apple-card p-5">
              <div className="flex items-center justify-between">
                <span className="text-xs font-bold uppercase tracking-wider text-[#FA114F]">
                  Entrenamientos
                </span>
                <Dumbbell className="w-4 h-4 text-[#FA114F]" />
              </div>
              <p className="text-3xl font-bold tabular-nums mt-2">{data?.workouts_in_range || 0}</p>
              <p className="text-xs text-[var(--text-secondary)] mt-1 tabular-nums">
                Histórico acumulado: {data?.total_workouts || 0} sesiones
              </p>
            </div>

            <div className="apple-card p-5">
              <div className="flex items-center justify-between">
                <span className="text-xs font-bold uppercase tracking-wider text-[#34C759]">
                  Volumen Colectivo
                </span>
                <TrendingUp className="w-4 h-4 text-[#34C759]" />
              </div>
              <p className="text-3xl font-bold tabular-nums mt-2">
                {data?.global_volume_tons || 0}{' '}
                <span className="text-base font-medium text-[var(--text-secondary)]">ton</span>
              </p>
              <p className="text-xs text-[var(--text-secondary)] mt-1">
                Tonelaje total movido en el período
              </p>
            </div>

            <div className="apple-card p-5">
              <div className="flex items-center justify-between">
                <span className="text-xs font-bold uppercase tracking-wider text-[#FF9500]">
                  Constancia & Intensidad
                </span>
                <Flame className="w-4 h-4 text-[#FF9500]" />
              </div>
              <p className="text-3xl font-bold tabular-nums mt-2">
                {data?.avg_weekly_frequency || 0}{' '}
                <span className="text-base font-medium text-[var(--text-secondary)]">días/sem</span>
              </p>
              <p className="text-xs text-[var(--text-secondary)] mt-1 tabular-nums">
                Duración media: {data?.avg_workout_minutes || 0}m · RPE {data?.avg_rpe || '—'}
              </p>
            </div>
          </div>

          {/* Activation Funnel + Weekly Activity Chart */}
          <div className="grid grid-cols-1 lg:grid-cols-12 gap-5">
            {/* Funnel */}
            <section className="apple-card p-6 lg:col-span-5 space-y-4">
              <div>
                <h2 className="text-base font-bold">Embudo de Activación y Adherencia</h2>
                <p className="text-xs text-[var(--text-secondary)]">
                  Conversión interna desde el registro hasta el hábito sostenido
                </p>
              </div>

              <div className="space-y-4 pt-1">
                {(data?.funnel || []).map((stage, idx) => {
                  const colors = ['#007AFF', '#5856D6', '#34C759', '#FA114F'];
                  const color = colors[idx % colors.length];
                  return (
                    <div key={stage.stage} className="space-y-1.5">
                      <div className="flex items-center justify-between text-xs">
                        <span className="font-semibold">{stage.stage}</span>
                        <span className="tabular-nums font-bold">
                          {stage.users} usuarios ({stage.percentage}%)
                        </span>
                      </div>
                      <div className="h-3 rounded-full bg-[var(--bg-subtle)] overflow-hidden">
                        <div
                          className="h-full rounded-full transition-all duration-500"
                          style={{
                            width: `${Math.max(4, stage.percentage)}%`,
                            backgroundColor: color,
                          }}
                        />
                      </div>
                    </div>
                  );
                })}
              </div>
            </section>

            {/* Activity Trend */}
            <section className="apple-card p-6 lg:col-span-7 space-y-4">
              <div className="flex items-center justify-between">
                <div>
                  <h2 className="text-base font-bold">Evolución Semanal de Entrenamientos</h2>
                  <p className="text-xs text-[var(--text-secondary)]">
                    Sesiones completadas y atletas activos por semana
                  </p>
                </div>
                <Activity className="w-4 h-4 text-[#007AFF]" />
              </div>

              <div className="h-64 w-full">
                <ResponsiveContainer width="100%" height="100%">
                  <AreaChart data={data?.activity_trend || []}>
                    <defs>
                      <linearGradient id="gradAdminW" x1="0" y1="0" x2="0" y2="1">
                        <stop offset="5%" stopColor="#007AFF" stopOpacity={0.35} />
                        <stop offset="95%" stopColor="#007AFF" stopOpacity={0} />
                      </linearGradient>
                    </defs>
                    <CartesianGrid strokeDasharray="3 3" stroke="rgba(134,134,139,0.16)" />
                    <XAxis
                      dataKey="period"
                      tick={{ fontSize: 11, fill: '#86868b' }}
                      tickFormatter={(v) => v.slice(5)}
                    />
                    <YAxis tick={{ fontSize: 11, fill: '#86868b' }} width={35} />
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
                      dataKey="workouts"
                      name="Workouts"
                      stroke="#007AFF"
                      strokeWidth={2.5}
                      fill="url(#gradAdminW)"
                    />
                    <Area
                      type="monotone"
                      dataKey="active_users"
                      name="Usuarios Activos"
                      stroke="#34C759"
                      strokeWidth={2}
                      fillOpacity={0}
                    />
                  </AreaChart>
                </ResponsiveContainer>
              </div>
            </section>
          </div>

          {/* Churn Risk Radar Table */}
          <section className="apple-card p-6 space-y-4">
            <div className="flex items-center justify-between gap-2">
              <div>
                <div className="flex items-center gap-2">
                  <AlertTriangle className="w-4 h-4 text-[#FF9500]" />
                  <h2 className="text-base font-bold">Radar de Riesgo de Abandono (Churn & Onboarding)</h2>
                </div>
                <p className="text-xs text-[var(--text-secondary)]">
                  Usuarios que llevan +14 días sin registrar entrenamientos o que se registraron sin activar su primera rutina
                </p>
              </div>
              <span className="px-3 py-1 rounded-full text-xs font-bold bg-[#FF9500]/15 text-[#FF9500] tabular-nums">
                {data?.churn_risk_users?.length || 0} detectados
              </span>
            </div>

            {!data?.churn_risk_users || data.churn_risk_users.length === 0 ? (
              <p className="text-xs text-[#34C759] font-semibold py-4">
                Excelente: todos los clientes activos registraron entrenamientos recientemente.
              </p>
            ) : (
              <div className="overflow-x-auto">
                <table className="w-full text-left text-xs">
                  <thead>
                    <tr className="border-b border-[var(--border-hairline)] text-[var(--text-tertiary)] uppercase text-[10px]">
                      <th className="pb-2.5 font-bold">Atleta</th>
                      <th className="pb-2.5 font-bold">Perfil</th>
                      <th className="pb-2.5 font-bold">Workouts</th>
                      <th className="pb-2.5 font-bold">Diagnóstico</th>
                      <th className="pb-2.5 font-bold text-right">Nivel Riesgo</th>
                    </tr>
                  </thead>
                  <tbody className="divide-y divide-[var(--border-hairline)]">
                    {data.churn_risk_users.map((u) => (
                      <tr key={u.user_id} className="hover:bg-[var(--bg-subtle)]/40">
                        <td className="py-3 pr-3">
                          <p className="font-bold text-[var(--text-primary)]">{u.full_name || u.email}</p>
                          <p className="text-[11px] text-[var(--text-secondary)]">{u.email}</p>
                        </td>
                        <td className="py-3 pr-3 text-[var(--text-secondary)]">
                          {formatExperience(u.experience)} · {formatObjetive(u.objetive)}
                        </td>
                        <td className="py-3 pr-3 font-bold tabular-nums">{u.total_workouts}</td>
                        <td className="py-3 pr-3 text-[var(--text-secondary)]">{u.status_summary}</td>
                        <td className="py-3 text-right">
                          <span
                            className={`px-2.5 py-1 rounded-full text-[10px] font-bold ${
                              u.risk_level === 'high'
                                ? 'bg-[#FF3B30]/15 text-[#FF3B30]'
                                : u.risk_level === 'onboarding'
                                ? 'bg-[#007AFF]/15 text-[#007AFF]'
                                : 'bg-[#FF9500]/15 text-[#FF9500]'
                            }`}
                          >
                            {u.risk_level === 'high'
                              ? 'Alto (+21d)'
                              : u.risk_level === 'onboarding'
                              ? 'Sin activar'
                              : 'Medio (+14d)'}
                          </span>
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            )}
          </section>
        </>
      )}
    </div>
  );
};
