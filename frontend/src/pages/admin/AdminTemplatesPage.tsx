import React, { useEffect, useState } from 'react';
import { Edit3, Plus, Trash2, X } from 'lucide-react';
import { apiFetch, formatExperience, formatObjetive } from '../../lib/api';
import type { Exercise, ExerciseInRoutine, Routine } from '../../types/api';

export const AdminTemplatesPage: React.FC = () => {
  const [templates, setTemplates] = useState<Routine[]>([]);
  const [exercises, setExercises] = useState<Exercise[]>([]);
  const [loading, setLoading] = useState(true);

  const [modalOpen, setModalOpen] = useState(false);
  const [editing, setEditing] = useState<Routine | null>(null);
  const [name, setName] = useState('');
  const [description, setDescription] = useState('');
  const [targetExp, setTargetExp] = useState('beginner');
  const [targetObj, setTargetObj] = useState('maintain');
  const [items, setItems] = useState<ExerciseInRoutine[]>([]);
  const [error, setError] = useState('');
  const [saving, setSaving] = useState(false);

  const loadData = async () => {
    setLoading(true);
    try {
      const [tpls, exs] = await Promise.all([
        apiFetch<Routine[]>('/api/admin/templates').catch(() => []),
        apiFetch<Exercise[]>('/api/exercises').catch(() => []),
      ]);
      setTemplates(tpls || []);
      setExercises(exs || []);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    loadData();
  }, []);

  const openNew = () => {
    setEditing(null);
    setName('');
    setDescription('');
    setTargetExp('beginner');
    setTargetObj('maintain');
    setItems([]);
    setError('');
    setModalOpen(true);
  };

  const openEdit = (t: Routine) => {
    setEditing(t);
    setName(t.name);
    setDescription(t.description || '');
    setTargetExp(t.target_experience || 'beginner');
    setTargetObj(t.target_objetive || 'maintain');
    setItems(t.exercise_list || []);
    setError('');
    setModalOpen(true);
  };

  const addRow = () => {
    if (exercises.length === 0) return;
    setItems((prev) => [
      ...prev,
      {
        exercise_id: exercises[0].id,
        exercise_name: exercises[0].name,
        series: 3,
        repetitions: 10,
        weight: '20',
        rest_seconds: 90,
      },
    ]);
  };

  const updateRow = (idx: number, patch: Partial<ExerciseInRoutine>) => {
    setItems((prev) => prev.map((it, i) => (i === idx ? { ...it, ...patch } : it)));
  };

  const handleSave = async (e: React.FormEvent) => {
    e.preventDefault();
    setSaving(true);
    setError('');
    try {
      const payload = {
        name: name.trim(),
        description: description.trim(),
        is_template: true,
        target_experience: targetExp,
        target_objetive: targetObj,
        exercise_list: items.map((it) => ({
          exercise_id: it.exercise_id,
          series: Number(it.series) || 3,
          repetitions: Number(it.repetitions) || 10,
          weight: String(it.weight || '0'),
          rest_seconds: Number(it.rest_seconds) || 90,
        })),
        replace_exercises: true,
      };

      if (editing) {
        await apiFetch(`/api/admin/templates/${editing.id}`, {
          method: 'PUT',
          body: JSON.stringify(payload),
        });
      } else {
        await apiFetch('/api/admin/templates', {
          method: 'POST',
          body: JSON.stringify(payload),
        });
      }
      setModalOpen(false);
      await loadData();
    } catch (err: any) {
      setError(err?.message || 'Error al guardar plantilla');
    } finally {
      setSaving(false);
    }
  };

  const handleDelete = async (id: string) => {
    if (!window.confirm('¿Eliminar esta Plantilla Oficial?')) return;
    try {
      await apiFetch(`/api/admin/templates/${id}`, { method: 'DELETE' });
      setTemplates((prev) => prev.filter((t) => t.id !== id));
    } catch (err: any) {
      alert(err?.message || 'Error al eliminar');
    }
  };

  return (
    <div className="space-y-6">
      <div className="flex flex-col sm:flex-row sm:items-end justify-between gap-3">
        <div>
          <p className="text-xs font-semibold uppercase tracking-wider text-[var(--text-secondary)]">
            Rutinas Modelo Recomendadas
          </p>
          <h1 className="text-2xl sm:text-3xl font-bold tracking-tight mt-0.5">
            Plantillas Oficiales ({templates.length})
          </h1>
        </div>
        <button
          onClick={openNew}
          className="inline-flex items-center gap-2 px-4 py-2.5 rounded-full bg-[#007AFF] hover:bg-[#0071E3] text-white text-xs font-semibold shadow-md cursor-pointer self-start"
        >
          <Plus className="w-4 h-4" />
          <span>Nueva Plantilla Oficial</span>
        </button>
      </div>

      {loading ? (
        <div className="apple-card p-10 text-center text-sm text-[var(--text-secondary)]">
          Cargando plantillas oficiales...
        </div>
      ) : (
        <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
          {templates.map((t) => (
            <div key={t.id} className="apple-card p-5 space-y-4 flex flex-col justify-between">
              <div className="space-y-3">
                <div className="flex items-start justify-between gap-2">
                  <div>
                    <div className="flex gap-1.5 mb-1.5">
                      <span className="px-2.5 py-0.5 rounded-full text-[10px] font-bold bg-[#007AFF]/12 text-[#007AFF]">
                        {formatExperience(t.target_experience)}
                      </span>
                      <span className="px-2.5 py-0.5 rounded-full text-[10px] font-bold bg-[#34C759]/12 text-[#34C759]">
                        {formatObjetive(t.target_objetive)}
                      </span>
                    </div>
                    <h2 className="text-lg font-bold">{t.name}</h2>
                    <p className="text-xs text-[var(--text-secondary)] mt-1">{t.description}</p>
                  </div>
                  <div className="flex gap-1 shrink-0">
                    <button
                      onClick={() => openEdit(t)}
                      className="p-2 rounded-full bg-[var(--bg-subtle)] hover:text-[#007AFF] cursor-pointer"
                    >
                      <Edit3 className="w-4 h-4" />
                    </button>
                    <button
                      onClick={() => handleDelete(t.id)}
                      className="p-2 rounded-full bg-[var(--bg-subtle)] hover:text-[#FF3B30] cursor-pointer"
                    >
                      <Trash2 className="w-4 h-4" />
                    </button>
                  </div>
                </div>

                <div className="divide-y divide-[var(--border-hairline)] rounded-2xl bg-[var(--bg-subtle)] px-3.5 py-1">
                  {(t.exercise_list || []).map((ex, i) => (
                    <div key={i} className="py-2 flex justify-between text-xs">
                      <span className="font-medium">{ex.exercise_name || 'Ejercicio'}</span>
                      <span className="tabular-nums text-[var(--text-secondary)]">
                        {ex.series} × {ex.repetitions} ({ex.weight || 0} kg)
                      </span>
                    </div>
                  ))}
                </div>
              </div>
            </div>
          ))}
        </div>
      )}

      {modalOpen && (
        <div className="fixed inset-0 z-50 flex items-center justify-center p-4">
          <div className="fixed inset-0 bg-black/50 backdrop-blur-sm" onClick={() => setModalOpen(false)} />
          <div className="relative z-10 w-full max-w-2xl max-h-[92vh] overflow-y-auto apple-card p-6 space-y-4">
            <div className="flex items-center justify-between">
              <h2 className="text-lg font-bold">
                {editing ? 'Editar Plantilla Oficial' : 'Crear Plantilla Oficial'}
              </h2>
              <button onClick={() => setModalOpen(false)} className="p-2 rounded-full bg-[var(--bg-subtle)]">
                <X className="w-4 h-4" />
              </button>
            </div>

            <form onSubmit={handleSave} className="space-y-4">
              <div>
                <label className="block text-xs font-semibold text-[var(--text-secondary)] mb-1">Título</label>
                <input
                  required
                  value={name}
                  onChange={(e) => setName(e.target.value)}
                  className="w-full px-3.5 py-2.5 text-sm apple-pill-input"
                />
              </div>
              <div>
                <label className="block text-xs font-semibold text-[var(--text-secondary)] mb-1">
                  Descripción orientativa
                </label>
                <input
                  required
                  value={description}
                  onChange={(e) => setDescription(e.target.value)}
                  className="w-full px-3.5 py-2.5 text-sm apple-pill-input"
                />
              </div>

              <div className="grid grid-cols-2 gap-3">
                <div>
                  <label className="block text-xs font-semibold text-[var(--text-secondary)] mb-1">
                    Nivel Objetivo
                  </label>
                  <select
                    value={targetExp}
                    onChange={(e) => setTargetExp(e.target.value)}
                    className="w-full px-3 py-2.5 text-xs apple-pill-input"
                  >
                    <option value="beginner">Principiante</option>
                    <option value="intermediate">Intermedio</option>
                    <option value="advanced">Avanzado</option>
                  </select>
                </div>
                <div>
                  <label className="block text-xs font-semibold text-[var(--text-secondary)] mb-1">
                    Objetivo Físico Ideal
                  </label>
                  <select
                    value={targetObj}
                    onChange={(e) => setTargetObj(e.target.value)}
                    className="w-full px-3 py-2.5 text-xs apple-pill-input"
                  >
                    <option value="lose_weight">Perder peso</option>
                    <option value="gain_weight">Ganar masa</option>
                    <option value="maintain">Mantener</option>
                  </select>
                </div>
              </div>

              <div className="space-y-2">
                <div className="flex justify-between items-center">
                  <span className="text-xs font-bold uppercase text-[var(--text-secondary)]">
                    Bloques de ejercicios
                  </span>
                  <button
                    type="button"
                    onClick={addRow}
                    className="text-xs font-semibold text-[#007AFF] cursor-pointer"
                  >
                    + Agregar bloque
                  </button>
                </div>
                {items.map((row, idx) => (
                  <div key={idx} className="p-3 rounded-2xl bg-[var(--bg-subtle)] space-y-2">
                    <div className="flex gap-2">
                      <select
                        value={row.exercise_id}
                        onChange={(e) => updateRow(idx, { exercise_id: e.target.value })}
                        className="flex-1 px-3 py-1.5 text-xs apple-pill-input bg-[var(--bg-card)]"
                      >
                        {exercises.map((ex) => (
                          <option key={ex.id} value={ex.id}>
                            {ex.name}
                          </option>
                        ))}
                      </select>
                      <button
                        type="button"
                        onClick={() => setItems((prev) => prev.filter((_, i) => i !== idx))}
                        className="p-1.5 text-[#FF3B30] cursor-pointer"
                      >
                        <Trash2 className="w-4 h-4" />
                      </button>
                    </div>
                    <div className="grid grid-cols-4 gap-2">
                      <input
                        type="number"
                        value={row.series}
                        onChange={(e) => updateRow(idx, { series: Number(e.target.value) })}
                        placeholder="Series"
                        className="px-2 py-1 text-xs apple-pill-input bg-[var(--bg-card)]"
                      />
                      <input
                        type="number"
                        value={row.repetitions}
                        onChange={(e) => updateRow(idx, { repetitions: Number(e.target.value) })}
                        placeholder="Reps"
                        className="px-2 py-1 text-xs apple-pill-input bg-[var(--bg-card)]"
                      />
                      <input
                        type="text"
                        value={row.weight}
                        onChange={(e) => updateRow(idx, { weight: e.target.value })}
                        placeholder="Kg"
                        className="px-2 py-1 text-xs apple-pill-input bg-[var(--bg-card)]"
                      />
                      <input
                        type="number"
                        value={row.rest_seconds || 90}
                        onChange={(e) => updateRow(idx, { rest_seconds: Number(e.target.value) })}
                        placeholder="Seg"
                        className="px-2 py-1 text-xs apple-pill-input bg-[var(--bg-card)]"
                      />
                    </div>
                  </div>
                ))}
              </div>

              {error && <p className="text-xs text-[#FF3B30]">{error}</p>}

              <div className="flex justify-end gap-2 pt-2">
                <button
                  type="button"
                  onClick={() => setModalOpen(false)}
                  className="px-4 py-2.5 rounded-full bg-[var(--bg-subtle)] text-xs font-semibold cursor-pointer"
                >
                  Cancelar
                </button>
                <button
                  type="submit"
                  disabled={saving}
                  className="px-6 py-2.5 rounded-full bg-[#007AFF] text-white text-xs font-semibold cursor-pointer"
                >
                  {saving ? 'Guardando...' : 'Guardar Plantilla'}
                </button>
              </div>
            </form>
          </div>
        </div>
      )}
    </div>
  );
};
