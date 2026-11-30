import React, { useEffect, useMemo, useState } from 'react';
import { Edit3, ExternalLink, Plus, Search, Trash2, X } from 'lucide-react';
import { apiFetch, formatCategory, formatExperience } from '../../lib/api';
import type { Exercise } from '../../types/api';

export const AdminExercisesManagePage: React.FC = () => {
  const [exercises, setExercises] = useState<Exercise[]>([]);
  const [search, setSearch] = useState('');
  const [loading, setLoading] = useState(true);

  const [modalOpen, setModalOpen] = useState(false);
  const [editing, setEditing] = useState<Exercise | null>(null);
  const [form, setForm] = useState({
    name: '',
    description: '',
    category: 'strength',
    main_muscle_group: 'Pecho',
    difficult_level: 'beginner',
    example: 'https://www.youtube.com/watch?v=rT7DgCr-3pg',
    instructions: '',
  });
  const [error, setError] = useState('');
  const [saving, setSaving] = useState(false);

  const loadExercises = async () => {
    setLoading(true);
    try {
      const res = await apiFetch<Exercise[]>('/api/exercises');
      setExercises(res || []);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    loadExercises();
  }, []);

  const filtered = useMemo(() => {
    const q = search.trim().toLowerCase();
    if (!q) return exercises;
    return exercises.filter(
      (e) =>
        e.name.toLowerCase().includes(q) ||
        e.main_muscle_group.toLowerCase().includes(q) ||
        e.category.toLowerCase().includes(q)
    );
  }, [exercises, search]);

  const openNew = () => {
    setEditing(null);
    setForm({
      name: '',
      description: '',
      category: 'strength',
      main_muscle_group: 'Pecho',
      difficult_level: 'beginner',
      example: 'https://www.youtube.com/watch?v=rT7DgCr-3pg',
      instructions: '',
    });
    setError('');
    setModalOpen(true);
  };

  const openEdit = (ex: Exercise) => {
    setEditing(ex);
    setForm({
      name: ex.name,
      description: ex.description,
      category: ex.category,
      main_muscle_group: ex.main_muscle_group,
      difficult_level: ex.difficult_level,
      example: ex.example,
      instructions: ex.instructions,
    });
    setError('');
    setModalOpen(true);
  };

  const handleSave = async (e: React.FormEvent) => {
    e.preventDefault();
    setSaving(true);
    setError('');
    try {
      if (editing) {
        await apiFetch(`/api/exercises/${editing.id}`, {
          method: 'PUT',
          body: JSON.stringify(form),
        });
      } else {
        await apiFetch('/api/exercises', {
          method: 'POST',
          body: JSON.stringify(form),
        });
      }
      setModalOpen(false);
      await loadExercises();
    } catch (err: any) {
      setError(err?.message || 'Error al guardar ejercicio');
    } finally {
      setSaving(false);
    }
  };

  const handleDelete = async (id: string) => {
    if (!window.confirm('¿Eliminar este ejercicio del catálogo oficial?')) return;
    try {
      await apiFetch(`/api/exercises/${id}`, { method: 'DELETE' });
      setExercises((prev) => prev.filter((e) => e.id !== id));
    } catch (err: any) {
      alert(err?.message || 'No se pudo eliminar');
    }
  };

  return (
    <div className="space-y-6">
      <div className="flex flex-col sm:flex-row sm:items-end justify-between gap-3">
        <div>
          <p className="text-xs font-semibold uppercase tracking-wider text-[var(--text-secondary)]">
            ABM de Biblioteca
          </p>
          <h1 className="text-2xl sm:text-3xl font-bold tracking-tight mt-0.5">
            Gestión de Ejercicios ({exercises.length})
          </h1>
        </div>
        <button
          onClick={openNew}
          className="inline-flex items-center gap-2 px-4 py-2.5 rounded-full bg-[#007AFF] hover:bg-[#0071E3] text-white text-xs font-semibold shadow-md cursor-pointer self-start"
        >
          <Plus className="w-4 h-4" />
          <span>Nuevo Ejercicio</span>
        </button>
      </div>

      <div className="apple-card p-4">
        <div className="relative">
          <Search className="w-4 h-4 text-[var(--text-tertiary)] absolute left-3.5 top-1/2 -translate-y-1/2" />
          <input
            value={search}
            onChange={(e) => setSearch(e.target.value)}
            placeholder="Filtrar ejercicios por nombre, músculo o categoría..."
            className="w-full pl-10 pr-4 py-2.5 text-sm apple-pill-input"
          />
        </div>
      </div>

      {loading ? (
        <div className="apple-card p-10 text-center text-sm text-[var(--text-secondary)]">
          Cargando ejercicios...
        </div>
      ) : (
        <div className="apple-card overflow-hidden">
          <div className="overflow-x-auto">
            <table className="w-full text-left text-xs">
              <thead>
                <tr className="border-b border-[var(--border-hairline)] bg-[var(--bg-subtle)]/50 text-[10px] uppercase text-[var(--text-tertiary)]">
                  <th className="p-4 font-bold">Nombre</th>
                  <th className="p-4 font-bold">Grupo Muscular</th>
                  <th className="p-4 font-bold">Categoría</th>
                  <th className="p-4 font-bold">Dificultad</th>
                  <th className="p-4 font-bold">Video</th>
                  <th className="p-4 font-bold text-right">Acciones</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-[var(--border-hairline)]">
                {filtered.map((ex) => (
                  <tr key={ex.id} className="hover:bg-[var(--bg-subtle)]/35">
                    <td className="p-4">
                      <p className="font-bold text-sm">{ex.name}</p>
                      <p className="text-[11px] text-[var(--text-secondary)] line-clamp-1 max-w-md">
                        {ex.description}
                      </p>
                    </td>
                    <td className="p-4 font-medium">{ex.main_muscle_group}</td>
                    <td className="p-4">
                      <span className="px-2.5 py-1 rounded-full bg-[#007AFF]/12 text-[#007AFF] font-semibold">
                        {formatCategory(ex.category)}
                      </span>
                    </td>
                    <td className="p-4 text-[var(--text-secondary)]">
                      {formatExperience(ex.difficult_level)}
                    </td>
                    <td className="p-4">
                      {ex.example && (
                        <a
                          href={ex.example}
                          target="_blank"
                          rel="noreferrer"
                          className="inline-flex items-center gap-1 text-[#007AFF] hover:underline"
                        >
                          <span>Ver</span>
                          <ExternalLink className="w-3 h-3" />
                        </a>
                      )}
                    </td>
                    <td className="p-4 text-right">
                      <div className="inline-flex items-center gap-1.5">
                        <button
                          onClick={() => openEdit(ex)}
                          className="p-2 rounded-full bg-[var(--bg-subtle)] hover:text-[#007AFF] cursor-pointer"
                        >
                          <Edit3 className="w-3.5 h-3.5" />
                        </button>
                        <button
                          onClick={() => handleDelete(ex.id)}
                          className="p-2 rounded-full bg-[var(--bg-subtle)] hover:text-[#FF3B30] cursor-pointer"
                        >
                          <Trash2 className="w-3.5 h-3.5" />
                        </button>
                      </div>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>
      )}

      {modalOpen && (
        <div className="fixed inset-0 z-50 flex items-center justify-center p-4">
          <div className="fixed inset-0 bg-black/50 backdrop-blur-sm" onClick={() => setModalOpen(false)} />
          <div className="relative z-10 w-full max-w-lg max-h-[90vh] overflow-y-auto apple-card p-6 space-y-4">
            <div className="flex items-center justify-between">
              <h2 className="text-lg font-bold">
                {editing ? 'Editar ejercicio' : 'Alta de nuevo ejercicio'}
              </h2>
              <button
                onClick={() => setModalOpen(false)}
                className="p-2 rounded-full bg-[var(--bg-subtle)] cursor-pointer"
              >
                <X className="w-4 h-4" />
              </button>
            </div>

            <form onSubmit={handleSave} className="space-y-3.5">
              <div>
                <label className="block text-xs font-semibold text-[var(--text-secondary)] mb-1">Nombre</label>
                <input
                  required
                  value={form.name}
                  onChange={(e) => setForm({ ...form, name: e.target.value })}
                  className="w-full px-3.5 py-2.5 text-sm apple-pill-input"
                />
              </div>

              <div className="grid grid-cols-3 gap-2.5">
                <div>
                  <label className="block text-xs font-semibold text-[var(--text-secondary)] mb-1">
                    Categoría
                  </label>
                  <select
                    value={form.category}
                    onChange={(e) => setForm({ ...form, category: e.target.value })}
                    className="w-full px-3 py-2.5 text-xs apple-pill-input"
                  >
                    <option value="strength">Fuerza</option>
                    <option value="cardio">Cardio</option>
                    <option value="flexibility">Flexibilidad</option>
                    <option value="balance">Equilibrio</option>
                  </select>
                </div>
                <div>
                  <label className="block text-xs font-semibold text-[var(--text-secondary)] mb-1">
                    Grupo Muscular
                  </label>
                  <input
                    required
                    value={form.main_muscle_group}
                    onChange={(e) => setForm({ ...form, main_muscle_group: e.target.value })}
                    className="w-full px-3 py-2.5 text-xs apple-pill-input"
                  />
                </div>
                <div>
                  <label className="block text-xs font-semibold text-[var(--text-secondary)] mb-1">
                    Dificultad
                  </label>
                  <select
                    value={form.difficult_level}
                    onChange={(e) => setForm({ ...form, difficult_level: e.target.value })}
                    className="w-full px-3 py-2.5 text-xs apple-pill-input"
                  >
                    <option value="beginner">Principiante</option>
                    <option value="intermediate">Intermedio</option>
                    <option value="advanced">Avanzado</option>
                  </select>
                </div>
              </div>

              <div>
                <label className="block text-xs font-semibold text-[var(--text-secondary)] mb-1">
                  Descripción breve
                </label>
                <textarea
                  required
                  rows={2}
                  value={form.description}
                  onChange={(e) => setForm({ ...form, description: e.target.value })}
                  className="w-full px-3.5 py-2 text-xs apple-pill-input"
                />
              </div>

              <div>
                <label className="block text-xs font-semibold text-[var(--text-secondary)] mb-1">
                  Instrucciones técnicas
                </label>
                <textarea
                  required
                  rows={3}
                  value={form.instructions}
                  onChange={(e) => setForm({ ...form, instructions: e.target.value })}
                  className="w-full px-3.5 py-2 text-xs apple-pill-input"
                />
              </div>

              <div>
                <label className="block text-xs font-semibold text-[var(--text-secondary)] mb-1">
                  URL Video Demostrativo (YouTube)
                </label>
                <input
                  required
                  value={form.example}
                  onChange={(e) => setForm({ ...form, example: e.target.value })}
                  className="w-full px-3.5 py-2.5 text-xs apple-pill-input"
                />
              </div>

              {error && <p className="text-xs text-[#FF3B30] font-semibold">{error}</p>}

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
                  {saving ? 'Guardando...' : 'Guardar Ejercicio'}
                </button>
              </div>
            </form>
          </div>
        </div>
      )}
    </div>
  );
};
