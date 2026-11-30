import React, { useEffect, useState } from 'react';
import { useNavigate, useParams } from 'react-router-dom';
import {
  ArrowLeft,
  Check,
  CheckCircle2,
  Clock,
  Flame,
  Info,
  Plus,
  Sparkles,
  Trash2,
  TrendingUp,
  X,
} from 'lucide-react';
import { apiFetch } from '../../lib/api';
import { useLiveWorkout } from '../../context/LiveWorkoutContext';
import type { WorkoutPrefill } from '../../types/api';

const formatClock = (sec: number) => {
  const m = Math.floor(sec / 60);
  const s = sec % 60;
  return `${String(m).padStart(2, '0')}:${String(s).padStart(2, '0')}`;
};

export const LiveWorkoutPage: React.FC = () => {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();
  const {
    session,
    elapsedSeconds,
    restRemaining,
    startSession,
    updateSet,
    addSet,
    removeSet,
    applySuggestedOverload,
    triggerRest,
    skipRest,
    setMeta,
    clearSession,
  } = useLiveWorkout();

  const [loading, setLoading] = useState(false);
  const [finishSheet, setFinishSheet] = useState(false);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState('');
  const [helpText, setHelpText] = useState<{ name: string; instructions: string } | null>(null);

  useEffect(() => {
    if (!id) return;
    if (session && session.routine_id === id) return;

    const initPrefill = async () => {
      setLoading(true);
      try {
        const prefill = await apiFetch<WorkoutPrefill>(`/api/workouts/prefill/${id}`);
        startSession(prefill);
      } catch (err: any) {
        setError(err?.message || 'No se pudo cargar la rutina para entrenar.');
      } finally {
        setLoading(false);
      }
    };
    initPrefill();
  }, [id]);

  if (loading || (!session && !error)) {
    return (
      <div className="apple-card p-10 text-center text-sm text-[var(--text-secondary)]">
        Preparando tus últimos pesos y sugerencias de sobrecarga...
      </div>
    );
  }

  if (error || !session) {
    return (
      <div className="apple-card p-8 text-center space-y-3">
        <p className="text-sm text-[#FF3B30] font-semibold">{error || 'Sesión no disponible'}</p>
        <button
          onClick={() => navigate('/app/routines')}
          className="px-4 py-2 rounded-full bg-[#007AFF] text-white text-xs font-semibold cursor-pointer"
        >
          Volver a Rutinas
        </button>
      </div>
    );
  }

  const totalVolume = session.exercises.reduce((sum, ex) => {
    return (
      sum +
      ex.sets.reduce((sAcc, s) => {
        if (!s.completed && session.exercises.some((e) => e.sets.some((st) => st.completed))) {
          return sAcc;
        }
        return sAcc + (Number(s.weight) || 0) * (Number(s.repetitions) || 0);
      }, 0)
    );
  }, 0);

  const completedSets = session.exercises.reduce(
    (sum, ex) => sum + ex.sets.filter((s) => s.completed).length,
    0
  );
  const totalSets = session.exercises.reduce((sum, ex) => sum + ex.sets.length, 0);

  const handleFinishWorkout = async () => {
    setSaving(true);
    setError('');
    try {
      // Si marcó series completadas enviamos las completadas; si no marcó ninguna tilde, enviamos todas las cargadas
      const anyChecked = completedSets > 0;
      const exercisesPayload = session.exercises
        .map((ex) => {
          const chosenSets = anyChecked ? ex.sets.filter((s) => s.completed) : ex.sets;
          return {
            exercise_id: ex.exercise_id,
            exercise_name: ex.exercise_name,
            sets: chosenSets.map((s, idx) => ({
              set_number: idx + 1,
              repetitions: Math.max(1, Number(s.repetitions) || 1),
              weight: Math.max(0, Number(s.weight) || 0),
            })),
          };
        })
        .filter((ex) => ex.sets.length > 0);

      await apiFetch(`/api/workouts/${session.routine_id}`, {
        method: 'POST',
        body: JSON.stringify({
          duration_seconds: Math.max(60, elapsedSeconds),
          rpe: session.rpe || 8,
          notes: session.notes,
          exercises: exercisesPayload,
        }),
      });

      clearSession();
      setFinishSheet(false);
      navigate('/app/progress');
    } catch (err: any) {
      setError(err?.message || 'Error al registrar el entrenamiento');
    } finally {
      setSaving(false);
    }
  };

  return (
    <div className="space-y-5 pb-10">
      {/* Top Sticky Live Session Capsule */}
      <div className="apple-card p-4 flex items-center justify-between gap-3 sticky top-16 z-20 backdrop-blur-xl bg-[var(--bg-elevated)]">
        <div className="flex items-center gap-3 min-w-0">
          <button
            onClick={() => navigate('/app')}
            title="Minimizar entrenamiento"
            className="p-2 rounded-full bg-[var(--bg-subtle)] shrink-0 cursor-pointer"
          >
            <ArrowLeft className="w-4 h-4" />
          </button>
          <div className="min-w-0">
            <h1 className="font-bold text-base truncate capitalize">{session.routine_name}</h1>
            <p className="text-xs text-[var(--text-secondary)] tabular-nums">
              {completedSets}/{totalSets} series · {Math.round(totalVolume).toLocaleString('es-AR')} kg
            </p>
          </div>
        </div>

        <div className="flex items-center gap-2 shrink-0">
          <div className="px-3 py-1.5 rounded-full bg-[#34C759]/15 text-[#34C759] font-mono text-xs font-bold tabular-nums flex items-center gap-1.5">
            <Clock className="w-3.5 h-3.5" />
            <span>{formatClock(elapsedSeconds)}</span>
          </div>
          <button
            onClick={() => setFinishSheet(true)}
            className="px-4 py-2 rounded-full bg-[#007AFF] hover:bg-[#0071E3] text-white text-xs font-semibold shadow-md cursor-pointer"
          >
            Finalizar
          </button>
        </div>
      </div>

      {/* Automatic Rest Timer Banner */}
      {restRemaining > 0 && (
        <div className="apple-card p-3.5 bg-[#007AFF]/10 border-[#007AFF]/30 flex items-center justify-between gap-3">
          <div className="flex items-center gap-2.5">
            <Clock className="w-4 h-4 text-[#007AFF] animate-pulse" />
            <div>
              <p className="text-xs font-bold text-[#007AFF]">Tiempo de descanso</p>
              <p className="text-[11px] text-[var(--text-secondary)]">Recuperá energía para la próxima serie</p>
            </div>
          </div>
          <div className="flex items-center gap-2">
            <span className="text-base font-mono font-bold tabular-nums text-[#007AFF]">
              {formatClock(restRemaining)}
            </span>
            <button
              onClick={() => triggerRest(restRemaining + 15)}
              className="px-2.5 py-1 rounded-full bg-[var(--bg-card)] text-[11px] font-semibold cursor-pointer"
            >
              +15s
            </button>
            <button
              onClick={skipRest}
              className="px-2.5 py-1 rounded-full bg-[#007AFF] text-white text-[11px] font-semibold cursor-pointer"
            >
              Saltar
            </button>
          </div>
        </div>
      )}

      {/* Exercise Cards */}
      <div className="space-y-4">
        {session.exercises.map((ex, exIdx) => (
          <div key={ex.exercise_id} className="apple-card p-4 sm:p-5 space-y-3.5">
            <div className="flex items-start justify-between gap-2">
              <div>
                <span className="text-[10px] font-bold uppercase tracking-wider text-[#007AFF]">
                  {ex.main_muscle_group}
                </span>
                <h2 className="text-base sm:text-lg font-bold leading-snug">{ex.exercise_name}</h2>
              </div>
              {ex.instructions && (
                <button
                  onClick={() => setHelpText({ name: ex.exercise_name, instructions: ex.instructions })}
                  className="p-2 rounded-full bg-[var(--bg-subtle)] text-[var(--text-secondary)] cursor-pointer"
                >
                  <Info className="w-4 h-4" />
                </button>
              )}
            </div>

            {/* Progressive Overload Smart Suggestion Banner */}
            {ex.suggest_increase_weight && (
              <div className="p-3 rounded-2xl bg-[#34C759]/12 border border-[#34C759]/25 flex flex-wrap items-center justify-between gap-2">
                <div className="flex items-center gap-2 text-xs">
                  <TrendingUp className="w-4 h-4 text-[#34C759] shrink-0" />
                  <span className="font-medium">
                    {ex.overload_message || `Sugerencia: subir a ${ex.suggested_weight} kg`}
                  </span>
                </div>
                <button
                  onClick={() => applySuggestedOverload(exIdx)}
                  className="px-3 py-1 rounded-full bg-[#34C759] text-white text-[11px] font-bold cursor-pointer"
                >
                  Aplicar {ex.suggested_weight} kg
                </button>
              </div>
            )}

            {/* Sets Table */}
            <div className="space-y-2">
              <div className="grid grid-cols-12 gap-2 px-2 text-[10px] font-bold uppercase tracking-wider text-[var(--text-tertiary)]">
                <span className="col-span-2">Serie</span>
                <span className="col-span-4 text-center">Peso (kg)</span>
                <span className="col-span-4 text-center">Reps</span>
                <span className="col-span-2 text-right">Listo</span>
              </div>

              {ex.sets.map((s, sIdx) => (
                <div
                  key={sIdx}
                  className={`grid grid-cols-12 gap-2 items-center p-2 rounded-2xl transition-colors ${
                    s.completed ? 'bg-[#34C759]/12' : 'bg-[var(--bg-subtle)]'
                  }`}
                >
                  <div className="col-span-2 flex items-center gap-1 pl-1">
                    <span className="text-xs font-bold tabular-nums">{s.set_number}</span>
                    {ex.sets.length > 1 && (
                      <button
                        type="button"
                        onClick={() => removeSet(exIdx, sIdx)}
                        className="text-[var(--text-tertiary)] hover:text-[#FF3B30] cursor-pointer"
                      >
                        <Trash2 className="w-3 h-3" />
                      </button>
                    )}
                  </div>

                  <div className="col-span-4">
                    <input
                      type="number"
                      step="0.5"
                      min={0}
                      value={s.weight}
                      onChange={(e) => updateSet(exIdx, sIdx, { weight: Number(e.target.value) })}
                      className="w-full py-1.5 px-2 text-center text-sm font-bold tabular-nums rounded-xl bg-[var(--bg-card)] border border-[var(--border-hairline)]"
                    />
                  </div>

                  <div className="col-span-4">
                    <input
                      type="number"
                      min={1}
                      value={s.repetitions}
                      onChange={(e) => updateSet(exIdx, sIdx, { repetitions: Number(e.target.value) })}
                      className="w-full py-1.5 px-2 text-center text-sm font-bold tabular-nums rounded-xl bg-[var(--bg-card)] border border-[var(--border-hairline)]"
                    />
                  </div>

                  <div className="col-span-2 flex justify-end">
                    <button
                      type="button"
                      onClick={() => updateSet(exIdx, sIdx, { completed: !s.completed })}
                      className={`w-8 h-8 rounded-full flex items-center justify-center transition-all cursor-pointer ${
                        s.completed
                          ? 'bg-[#34C759] text-white shadow-sm scale-105'
                          : 'bg-[var(--bg-card)] text-[var(--text-tertiary)] border border-[var(--border-hairline)]'
                      }`}
                    >
                      <Check className="w-4 h-4 stroke-[2.5]" />
                    </button>
                  </div>
                </div>
              ))}
            </div>

            <button
              type="button"
              onClick={() => addSet(exIdx)}
              className="w-full py-2 rounded-xl bg-[var(--bg-subtle)] hover:bg-[#007AFF]/10 hover:text-[#007AFF] text-xs font-semibold flex items-center justify-center gap-1 transition-colors cursor-pointer"
            >
              <Plus className="w-3.5 h-3.5" /> Agregar serie
            </button>
          </div>
        ))}
      </div>

      {/* Discard Workout Action */}
      <div className="text-center pt-2">
        <button
          onClick={() => {
            if (window.confirm('¿Descartar el entrenamiento en curso sin guardar?')) {
              clearSession();
              navigate('/app');
            }
          }}
          className="text-xs font-semibold text-[#FF3B30] hover:underline cursor-pointer"
        >
          Descartar sesión en curso
        </button>
      </div>

      {/* Instructions Sheet */}
      {helpText && (
        <div className="fixed inset-0 z-50 flex items-center justify-center p-4">
          <div className="fixed inset-0 bg-black/50 backdrop-blur-sm" onClick={() => setHelpText(null)} />
          <div className="relative z-10 max-w-md w-full apple-card p-5 space-y-3">
            <div className="flex items-center justify-between">
              <h3 className="font-bold text-base">{helpText.name}</h3>
              <button onClick={() => setHelpText(null)} className="p-1.5 rounded-full bg-[var(--bg-subtle)]">
                <X className="w-4 h-4" />
              </button>
            </div>
            <p className="text-xs sm:text-sm text-[var(--text-secondary)] leading-relaxed">
              {helpText.instructions}
            </p>
          </div>
        </div>
      )}

      {/* Finish Workout Summary & RPE Sheet */}
      {finishSheet && (
        <div className="fixed inset-0 z-50 flex items-end sm:items-center justify-center p-0 sm:p-4">
          <div className="fixed inset-0 bg-black/50 backdrop-blur-sm" onClick={() => setFinishSheet(false)} />
          <div className="relative z-10 w-full max-w-md apple-card rounded-t-[28px] sm:rounded-[28px] p-6 space-y-5">
            <div className="flex items-center justify-between">
              <div className="flex items-center gap-2">
                <CheckCircle2 className="w-6 h-6 text-[#34C759]" />
                <h2 className="text-xl font-bold">Cerrar Entrenamiento</h2>
              </div>
              <button
                onClick={() => setFinishSheet(false)}
                className="p-2 rounded-full bg-[var(--bg-subtle)] cursor-pointer"
              >
                <X className="w-4 h-4" />
              </button>
            </div>

            <div className="grid grid-cols-3 gap-2.5 text-center">
              <div className="p-3 rounded-2xl bg-[var(--bg-subtle)]">
                <p className="text-[10px] font-semibold uppercase text-[var(--text-secondary)]">Duración</p>
                <p className="text-base font-bold tabular-nums mt-0.5">{formatClock(elapsedSeconds)}</p>
              </div>
              <div className="p-3 rounded-2xl bg-[var(--bg-subtle)]">
                <p className="text-[10px] font-semibold uppercase text-[var(--text-secondary)]">Series</p>
                <p className="text-base font-bold tabular-nums mt-0.5">
                  {completedSets > 0 ? completedSets : totalSets}
                </p>
              </div>
              <div className="p-3 rounded-2xl bg-[var(--bg-subtle)]">
                <p className="text-[10px] font-semibold uppercase text-[var(--text-secondary)]">Volumen</p>
                <p className="text-base font-bold tabular-nums mt-0.5">
                  {Math.round(totalVolume).toLocaleString('es-AR')} kg
                </p>
              </div>
            </div>

            <div>
              <div className="flex justify-between text-xs font-semibold mb-1.5">
                <span>Esfuerzo percibido (RPE)</span>
                <span className="text-[#FF9500] font-bold tabular-nums">{session.rpe} / 10</span>
              </div>
              <input
                type="range"
                min={1}
                max={10}
                value={session.rpe}
                onChange={(e) => setMeta(Number(e.target.value), session.notes)}
                className="w-full accent-[#FF9500]"
              />
              <div className="flex justify-between text-[10px] text-[var(--text-tertiary)] mt-0.5">
                <span>Suave</span>
                <span>Moderado</span>
                <span>Al límite</span>
              </div>
            </div>

            <div>
              <label className="block text-xs font-semibold text-[var(--text-secondary)] mb-1">
                Sensaciones o notas de la sesión
              </label>
              <textarea
                rows={2}
                value={session.notes}
                onChange={(e) => setMeta(session.rpe, e.target.value)}
                placeholder="Ej. Muy firme en banca, subir 2.5kg la próxima semana..."
                className="w-full px-3.5 py-2.5 text-xs apple-pill-input"
              />
            </div>

            {error && (
              <div className="p-3 rounded-2xl bg-[#FF3B30]/10 text-[#FF3B30] text-xs">{error}</div>
            )}

            <button
              onClick={handleFinishWorkout}
              disabled={saving}
              className="w-full py-3.5 rounded-full bg-[#34C759] hover:brightness-105 text-white font-bold text-sm shadow-[0_8px_22px_rgba(52,199,89,0.35)] cursor-pointer"
            >
              {saving ? 'Guardando progreso...' : 'Guardar entrenamiento'}
            </button>
          </div>
        </div>
      )}
    </div>
  );
};
