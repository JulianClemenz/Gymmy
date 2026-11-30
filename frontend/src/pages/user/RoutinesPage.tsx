import React, { useEffect, useState } from 'react';
import { useNavigate } from 'react-router-dom';
import {
  Clock,
  Copy,
  Dumbbell,
  Edit3,
  Play,
  Plus,
  Sparkles,
  Trash2,
  X,
  Zap,
} from 'lucide-react';
import { apiFetch, formatExperience, formatObjetive } from '../../lib/api';
import type { Exercise, ExerciseInRoutine, Routine } from '../../types/api';

export const RoutinesPage: React.FC = () => {
  const navigate = useNavigate();
  const [tab, setTab] = useState<'mine' | 'templates'>('mine');
  const [routines, setRoutines] = useState<Routine[]>([]);
  const [templates, setTemplates] = useState<Routine[]>([]);
  const [allExercises, setAllExercises] = useState<Exercise[]>([]);
  const [loading, setLoading] = useState(true);

  // Builder Modal State
  const [editorOpen, setEditorOpen] = useState(false);
  const [editingRoutine, setEditingRoutine] = useState<Routine | null>(null);
  const [name, setName] = useState('');
  const [description, setDescription] = useState('');
  const [items, setItems] = useState<ExerciseInRoutine[]>([]);
  const [error, setError] = useState('');
  const [saving, setSaving] = useState(false);

  const loadAll = async () => {
    setLoading(true);
    try {
      const [rRes, tRes, exRes] = await Promise.all([
        apiFetch<Routine[]>('/api/routines').catch(() => []),
        apiFetch<Routine[]>('/api/routines/templates').catch(() => []),
        apiFetch<Exercise[]>('/api/exercises').catch(() => []),
      ]);
      setRoutines(rRes || []);
      setTemplates(tRes || []);
      setAllExercises(exRes || []);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    loadAll();
  }, []);

  const openCreate = () => {
    setEditingRoutine(null);
    setName('');
    setDescription('');
    setItems([]);
    setError('');
    setEditorOpen(true);
  };

  const openEdit = (r: Routine) => {
    setEditingRoutine(r);
    setName(r.name);
    setDescription(r.description || '');
    setItems(
      (r.exercise_list || []).map((ex) => ({
        ...ex,
        rest_seconds: ex.rest_seconds || 90,
      }))
    );
    setError('');
    setEditorOpen(true);
  };

  const addExerciseRow = () => {
    if (allExercises.length === 0) return;
    const first = allExercises[0];
    setItems((prev) => [
      ...prev,
      {
        exercise_id: first.id,
        exercise_name: first.name,
        main_muscle_group: first.main_muscle_group,
        series: 3,
        repetitions: 10,
        weight: '20',
        rest_seconds: 90,
      },
    ]);
  };

  const updateRow = (idx: number, patch: Partial<ExerciseInRoutine>) => {
    setItems((prev) =>
      prev.map((row, i) => {
        if (i !== idx) return row;
        const updated = { ...row, ...patch };
        if (patch.exercise_id) {
          const found = allExercises.find((e) => e.id === patch.exercise_id);
          if (found) {
            updated.exercise_name = found.name;
            updated.main_muscle_group = found.main_muscle_group;
          }
        }
        return updated;
      })
    );
  };

  const removeRow = (idx: number) => {
    setItems((prev) => prev.filter((_, i) => i !== idx));
  };

  const handleSaveRoutine = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!name.trim()) {
      setError('Ingresá un nombre para tu rutina.');
      return;
    }
    setSaving(true);
    setError('');
    try {
      const payloadExercises = items.map((it) => ({
        exercise_id: it.exercise_id,
        series: Number(it.series) || 3,
        repetitions: Number(it.repetitions) || 10,
        weight: String(it.weight || '0'),
        rest_seconds: Number(it.rest_seconds) || 90,
      }));

      if (editingRoutine) {
        await apiFetch(`/api/routines/${editingRoutine.id}`, {
          method: 'PUT',
          body: JSON.stringify({
            name: name.trim(),
            description: description.trim(),
            exercise_list: payloadExercises,
            replace_exercises: true,
          }),
        });
      } else {
        await apiFetch('/api/routines', {
          method: 'POST',
          body: JSON.stringify({
            name: name.trim(),
            description: description.trim(),
            exercise_list: payloadExercises,
          }),
        });
      }
      setEditorOpen(false);
      await loadAll();
    } catch (err: any) {
      setError(err?.message || 'Error al guardar la rutina.');
    } finally {
      setSaving(false);
    }
  };

  const handleDelete = async (id: string) => {
    if (!window.confirm('¿Eliminar esta rutina de tus rutinas personales?')) return;
    try {
      await apiFetch(`/api/routines/${id}`, { method: 'DELETE' });
      setRoutines((prev) => prev.filter((r) => r.id !== id));
    } catch (err: any) {
      alert(err?.message || 'No se pudo eliminar');
    }
  };

  const handleClone = async (tpl: Routine) => {
    try {
      await apiFetch(`/api/routines/${tpl.id}/clone`, {
        method: 'POST',
        body: JSON.stringify({}),
      });
      await loadAll();
      setTab('mine');
    } catch (err: any) {
      alert(err?.message || 'Error al clonar plantilla');
    }
  };

  return (
    <div className="space-y-6">
      <div className="flex items-end justify-between gap-3">
        <div>
          <p className="text-xs font-semibold uppercase tracking-wider text-[var(--text-secondary)]">
            Planificación
          </p>
          <h1 className="text-2xl sm:text-3xl font-bold tracking-tight mt-0.5">Rutinas</h1>
        </div>
        <button
          onClick={openCreate}
          className="inline-flex items-center gap-1.5 px-4 py-2.5 rounded-full bg-[#007AFF] hover:bg-[#0071E3] text-white text-xs font-semibold shadow-[0_6px_16px_rgba(0,122,255,0.3)] transition-all active:scale-95 cursor-pointer"
        >
          <Plus className="w-4 h-4" />
          <span>Nueva rutina</span>
        </button>
      </div>

      {/* Apple Segmented Control */}
      <div className="p-1 rounded-full bg-[var(--bg-subtle)] flex max-w-sm">
        <button
          onClick={() => setTab('mine')}
          className={`flex-1 py-2 px-4 rounded-full text-xs font-semibold transition-all cursor-pointer ${
            tab === 'mine'
              ? 'bg-[var(--bg-card)] text-[var(--text-primary)] shadow-sm'
              : 'text-[var(--text-secondary)]'
          }`}
        >
          Mis Rutinas ({routines.length})
        </button>
        <button
          onClick={() => setTab('templates')}
          className={`flex-1 py-2 px-4 rounded-full text-xs font-semibold transition-all cursor-pointer ${
            tab === 'templates'
              ? 'bg-[var(--bg-card)] text-[var(--text-primary)] shadow-sm'
              : 'text-[var(--text-secondary)]'
          }`}
        >
          Plantillas Oficiales ({templates.length})
        </button>
      </div>

      {loading ? (
        <div className="apple-card p-10 text-center text-xs text-[var(--text-secondary)]">
          Cargando rutinas...
        </div>
      ) : tab === 'mine' ? (
        routines.length === 0 ? (
          <div className="apple-card p-8 text-center space-y-3">
            <Dumbbell className="w-8 h-8 text-[#007AFF] mx-auto" />
            <h3 className="font-bold text-base">Tu lista de rutinas está vacía</h3>
            <p className="text-xs text-[var(--text-secondary)] max-w-sm mx-auto">
              Creá una rutina personalizada o pasate a la pestaña <strong>Plantillas Oficiales</strong> para
              clonar un plan diseñado por entrenadores.
            </p>
            <div className="flex justify-center gap-2 pt-1">
              <button
                onClick={openCreate}
                className="px-4 py-2 rounded-full bg-[#007AFF] text-white text-xs font-semibold cursor-pointer"
              >
                Crear desde cero
              </button>
              <button
                onClick={() => setTab('templates')}
                className="px-4 py-2 rounded-full bg-[var(--bg-subtle)] text-xs font-semibold cursor-pointer"
              >
                Ver plantillas
              </button>
            </div>
          </div>
        ) : (
          <div className="grid grid-cols-1 gap-4">
            {routines.map((r) => (
              <div key={r.id} className="apple-card p-5 space-y-4">
                <div className="flex items-start justify-between gap-3">
                  <div>
                    <div className="flex items-center gap-2">
                      <h2 className="text-lg font-bold capitalize">{r.name}</h2>
                      {r.cloned_from_id && (
                        <span className="px-2 py-0.5 rounded-full text-[10px] font-semibold bg-[#5856D6]/12 text-[#5856D6]">
                          Basada en plantilla
                        </span>
                      )}
                    </div>
                    {r.description && (
                      <p className="text-xs text-[var(--text-secondary)] mt-1">{r.description}</p>
                    )}
                  </div>
                  <div className="flex items-center gap-1.5 shrink-0">
                    <button
                      onClick={() => openEdit(r)}
                      title="Editar rutina"
                      className="p-2 rounded-full bg-[var(--bg-subtle)] hover:text-[#007AFF] cursor-pointer"
                    >
                      <Edit3 className="w-4 h-4" />
                    </button>
                    <button
                      onClick={() => handleDelete(r.id)}
                      title="Eliminar rutina"
                      className="p-2 rounded-full bg-[var(--bg-subtle)] hover:text-[#FF3B30] cursor-pointer"
                    >
                      <Trash2 className="w-4 h-4" />
                    </button>
                  </div>
                </div>

                {/* Exercise Rows Preview */}
                {r.exercise_list && r.exercise_list.length > 0 ? (
                  <div className="divide-y divide-[var(--border-hairline)] rounded-2xl bg-[var(--bg-subtle)] px-3.5 py-1">
                    {r.exercise_list.map((ex, i) => (
                      <div key={i} className="py-2.5 flex items-center justify-between gap-2 text-xs">
                        <div className="min-w-0">
                          <p className="font-semibold truncate">{ex.exercise_name || 'Ejercicio'}</p>
                          <p className="text-[11px] text-[var(--text-secondary)]">
                            {ex.main_muscle_group || 'General'} · Descanso {ex.rest_seconds || 90}s
                          </p>
                        </div>
                        <div className="text-right shrink-0 tabular-nums font-semibold">
                          <span>
                            {ex.series} × {ex.repetitions}
                          </span>
                          {ex.weight && Number(ex.weight) > 0 && (
                            <span className="ml-1.5 px-2 py-0.5 rounded-full bg-[var(--bg-card)] text-[11px]">
                              {ex.weight} kg
                            </span>
                          )}
                        </div>
                      </div>
                    ))}
                  </div>
                ) : (
                  <p className="text-xs text-[var(--text-tertiary)] italic">
                    Sin ejercicios todavía. Tocá editar para sumar ejercicios.
                  </p>
                )}

                <div className="flex items-center justify-between pt-1">
                  <span className="text-[11px] text-[var(--text-secondary)] tabular-nums">
                    {r.exercise_list?.length || 0} bloques planificados
                  </span>
                  <button
                    onClick={() => navigate(`/app/workout/live/${r.id}`)}
                    disabled={!r.exercise_list || r.exercise_list.length === 0}
                    className="px-5 py-2.5 rounded-full bg-[#007AFF] hover:bg-[#0071E3] disabled:opacity-40 text-white text-xs font-semibold flex items-center gap-2 shadow-[0_6px_16px_rgba(0,122,255,0.28)] cursor-pointer"
                  >
                    <Play className="w-3.5 h-3.5 fill-current" />
                    <span>Entrenar ahora</span>
                  </button>
                </div>
              </div>
            ))}
          </div>
        )
      ) : (
        /* Official Admin Templates Tab */
        <div className="grid grid-cols-1 gap-4">
          {templates.map((tpl) => (
            <div key={tpl.id} className="apple-card p-5 space-y-4">
              <div className="flex items-start justify-between gap-3">
                <div>
                  <div className="flex flex-wrap items-center gap-2 mb-1.5">
                    {tpl.is_recommended && (
                      <span className="inline-flex items-center gap-1 px-2.5 py-0.5 rounded-full text-[10px] font-bold bg-[#34C759]/15 text-[#34C759]">
                        <Zap className="w-3 h-3" /> Recomendada para vos
                      </span>
                    )}
                    <span className="px-2.5 py-0.5 rounded-full text-[10px] font-semibold bg-[#007AFF]/12 text-[#007AFF]">
                      {formatExperience(tpl.target_experience)}
                    </span>
                    <span className="px-2.5 py-0.5 rounded-full text-[10px] font-semibold bg-[var(--bg-subtle)] text-[var(--text-secondary)]">
                      {formatObjetive(tpl.target_objetive)}
                    </span>
                  </div>
                  <h2 className="text-lg font-bold">{tpl.name}</h2>
                  <p className="text-xs text-[var(--text-secondary)] mt-1">{tpl.description}</p>
                </div>
              </div>

              <div className="divide-y divide-[var(--border-hairline)] rounded-2xl bg-[var(--bg-subtle)] px-3.5 py-1">
                {(tpl.exercise_list || []).map((ex, idx) => (
                  <div key={idx} className="py-2 flex items-center justify-between text-xs">
                    <span className="font-medium">{ex.exercise_name || 'Ejercicio'}</span>
                    <span className="tabular-nums text-[var(--text-secondary)] font-semibold">
                      {ex.series} × {ex.repetitions}{' '}
                      {ex.weight && Number(ex.weight) > 0 ? `· ${ex.weight} kg` : ''}
                    </span>
                  </div>
                ))}
              </div>

              <button
                onClick={() => handleClone(tpl)}
                className="w-full py-2.5 rounded-full bg-[#007AFF] hover:bg-[#0071E3] text-white text-xs font-semibold flex items-center justify-center gap-2 shadow-sm cursor-pointer"
              >
                <Copy className="w-3.5 h-3.5" />
                <span>Clonar a Mis Rutinas y personalizar</span>
              </button>
            </div>
          ))}
        </div>
      )}

      {/* Create / Edit Routine Modal */}
      {editorOpen && (
        <div className="fixed inset-0 z-50 flex items-end sm:items-center justify-center p-0 sm:p-4">
          <div
            className="fixed inset-0 bg-black/50 backdrop-blur-sm"
            onClick={() => setEditorOpen(false)}
          />
          <div className="relative z-10 w-full max-w-2xl max-h-[92vh] overflow-y-auto apple-card rounded-t-[28px] sm:rounded-[28px] p-5 sm:p-6">
            <div className="flex items-center justify-between mb-4">
              <h2 className="text-lg font-bold">
                {editingRoutine ? 'Editar rutina' : 'Nueva rutina personalizada'}
              </h2>
              <button
                onClick={() => setEditorOpen(false)}
                className="p-2 rounded-full bg-[var(--bg-subtle)] cursor-pointer"
              >
                <X className="w-4 h-4" />
              </button>
            </div>

            <form onSubmit={handleSaveRoutine} className="space-y-4">
              <div>
                <label className="block text-xs font-semibold text-[var(--text-secondary)] mb-1">
                  Nombre de la rutina
                </label>
                <input
                  required
                  value={name}
                  onChange={(e) => setName(e.target.value)}
                  placeholder="Ej. Tren Superior Fuerza"
                  className="w-full px-3.5 py-2.5 text-sm apple-pill-input"
                />
              </div>

              <div>
                <label className="block text-xs font-semibold text-[var(--text-secondary)] mb-1">
                  Descripción o notas del bloque (opcional)
                </label>
                <input
                  value={description}
                  onChange={(e) => setDescription(e.target.value)}
                  placeholder="Ej. Foco en control excéntrico y descansos completos"
                  className="w-full px-3.5 py-2.5 text-sm apple-pill-input"
                />
              </div>

              <div className="space-y-2.5">
                <div className="flex items-center justify-between">
                  <label className="text-xs font-bold uppercase tracking-wider text-[var(--text-secondary)]">
                    Ejercicios ({items.length})
                  </label>
                  <button
                    type="button"
                    onClick={addExerciseRow}
                    className="inline-flex items-center gap-1 text-xs font-semibold text-[#007AFF] cursor-pointer"
                  >
                    <Plus className="w-3.5 h-3.5" /> Agregar ejercicio
                  </button>
                </div>

                {items.length === 0 ? (
                  <div className="p-5 rounded-2xl bg-[var(--bg-subtle)] text-center text-xs text-[var(--text-secondary)]">
                    Tocá <strong>+ Agregar ejercicio</strong> para armar los bloques de tu sesión.
                  </div>
                ) : (
                  <div className="space-y-2.5">
                    {items.map((row, idx) => (
                      <div key={idx} className="p-3.5 rounded-2xl bg-[var(--bg-subtle)] space-y-2.5">
                        <div className="flex items-center gap-2">
                          <select
                            value={row.exercise_id}
                            onChange={(e) => updateRow(idx, { exercise_id: e.target.value })}
                            className="flex-1 px-3 py-2 text-xs font-semibold apple-pill-input bg-[var(--bg-card)]"
                          >
                            {allExercises.map((ex) => (
                              <option key={ex.id} value={ex.id}>
                                {ex.name} ({ex.main_muscle_group})
                              </option>
                            ))}
                          </select>
                          <button
                            type="button"
                            onClick={() => removeRow(idx)}
                            className="p-2 rounded-xl text-[var(--text-secondary)] hover:text-[#FF3B30] cursor-pointer"
                          >
                            <Trash2 className="w-4 h-4" />
                          </button>
                        </div>

                        <div className="grid grid-cols-4 gap-2">
                          <div>
                            <label className="block text-[10px] font-semibold text-[var(--text-secondary)]">
                              Series
                            </label>
                            <input
                              type="number"
                              min={1}
                              max={20}
                              value={row.series}
                              onChange={(e) => updateRow(idx, { series: Number(e.target.value) })}
                              className="w-full px-2.5 py-1.5 text-xs apple-pill-input bg-[var(--bg-card)] tabular-nums"
                            />
                          </div>
                          <div>
                            <label className="block text-[10px] font-semibold text-[var(--text-secondary)]">
                              Reps
                            </label>
                            <input
                              type="number"
                              min={1}
                              max={300}
                              value={row.repetitions}
                              onChange={(e) => updateRow(idx, { repetitions: Number(e.target.value) })}
                              className="w-full px-2.5 py-1.5 text-xs apple-pill-input bg-[var(--bg-card)] tabular-nums"
                            />
                          </div>
                          <div>
                            <label className="block text-[10px] font-semibold text-[var(--text-secondary)]">
                              Peso (kg)
                            </label>
                            <input
                              type="text"
                              value={row.weight}
                              onChange={(e) => updateRow(idx, { weight: e.target.value })}
                              className="w-full px-2.5 py-1.5 text-xs apple-pill-input bg-[var(--bg-card)] tabular-nums"
                            />
                          </div>
                          <div>
                            <label className="block text-[10px] font-semibold text-[var(--text-secondary)]">
                              Descanso (s)
                            </label>
                            <input
                              type="number"
                              step={15}
                              min={15}
                              max={600}
                              value={row.rest_seconds || 90}
                              onChange={(e) => updateRow(idx, { rest_seconds: Number(e.target.value) })}
                              className="w-full px-2.5 py-1.5 text-xs apple-pill-input bg-[var(--bg-card)] tabular-nums"
                            />
                          </div>
                        </div>
                      </div>
                    ))}
                  </div>
                )}
              </div>

              {error && (
                <div className="p-3 rounded-2xl bg-[#FF3B30]/10 text-[#FF3B30] text-xs font-medium">{error}</div>
              )}

              <div className="flex gap-2.5 pt-2">
                <button
                  type="button"
                  onClick={() => setEditorOpen(false)}
                  className="px-5 py-2.5 rounded-full bg-[var(--bg-subtle)] text-xs font-semibold cursor-pointer"
                >
                  Cancelar
                </button>
                <button
                  type="submit"
                  disabled={saving}
                  className="flex-1 py-3 rounded-full bg-[#007AFF] text-white text-xs font-semibold shadow-md cursor-pointer"
                >
                  {saving ? 'Guardando...' : 'Guardar rutina'}
                </button>
              </div>
            </form>
          </div>
        </div>
      )}
    </div>
  );
};
