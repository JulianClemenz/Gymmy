import React, { useEffect, useMemo, useState } from 'react';
import { Check, Dumbbell, ExternalLink, PlayCircle, Plus, Search, Sparkles, X } from 'lucide-react';
import { apiFetch, formatCategory, formatExperience } from '../../lib/api';
import type { Exercise, Routine } from '../../types/api';

const getYoutubeEmbed = (url?: string): string | null => {
  if (!url) return null;
  const regExp = /^.*(youtu.be\/|v\/|u\/\w\/|embed\/|watch\?v=|&v=)([^#&?]*).*/;
  const match = url.match(regExp);
  return match && match[2].length === 11 ? `https://www.youtube.com/embed/${match[2]}` : null;
};

export const ExercisesCatalogPage: React.FC = () => {
  const [exercises, setExercises] = useState<Exercise[]>([]);
  const [recommended, setRecommended] = useState<Exercise[]>([]);
  const [routines, setRoutines] = useState<Routine[]>([]);
  const [search, setSearch] = useState('');
  const [category, setCategory] = useState<string>('all');
  const [difficulty, setDifficulty] = useState<string>('all');
  const [muscle, setMuscle] = useState<string>('all');
  const [selected, setSelected] = useState<Exercise | null>(null);
  const [loading, setLoading] = useState(true);

  // Quick-add to routine state inside modal
  const [targetRoutineId, setTargetRoutineId] = useState('');
  const [series, setSeries] = useState(3);
  const [reps, setReps] = useState(10);
  const [weight, setWeight] = useState('20');
  const [addSuccess, setAddSuccess] = useState('');

  useEffect(() => {
    const load = async () => {
      setLoading(true);
      try {
        const [allEx, recEx, myRoutines] = await Promise.all([
          apiFetch<Exercise[]>('/api/exercises').catch(() => []),
          apiFetch<Exercise[]>('/api/exercises/recommended').catch(() => []),
          apiFetch<Routine[]>('/api/routines').catch(() => []),
        ]);
        setExercises(allEx || []);
        setRecommended(recEx || []);
        setRoutines(myRoutines || []);
        if (myRoutines && myRoutines.length > 0) {
          setTargetRoutineId(myRoutines[0].id);
        }
      } finally {
        setLoading(false);
      }
    };
    load();
  }, []);

  const muscleGroups = useMemo(() => {
    const set = new Set<string>();
    exercises.forEach((e) => {
      if (e.main_muscle_group) set.add(e.main_muscle_group);
    });
    return Array.from(set).sort();
  }, [exercises]);

  const filtered = useMemo(() => {
    return exercises.filter((ex) => {
      const q = search.trim().toLowerCase();
      if (
        q &&
        !ex.name.toLowerCase().includes(q) &&
        !ex.main_muscle_group.toLowerCase().includes(q) &&
        !ex.description.toLowerCase().includes(q)
      ) {
        return false;
      }
      if (category !== 'all' && ex.category !== category) return false;
      if (muscle !== 'all' && ex.main_muscle_group !== muscle) return false;
      if (difficulty !== 'all') {
        const dl = (ex.difficult_level || '').toLowerCase();
        if (difficulty === 'beginner' && !dl.includes('beg') && !dl.includes('prin') && !dl.includes('baja'))
          return false;
        if (difficulty === 'intermediate' && !dl.includes('int') && !dl.includes('med')) return false;
        if (difficulty === 'advanced' && !dl.includes('adv') && !dl.includes('avan') && !dl.includes('alta'))
          return false;
      }
      return true;
    });
  }, [exercises, search, category, muscle, difficulty]);

  const handleQuickAddToRoutine = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!selected || !targetRoutineId) return;
    try {
      await apiFetch(`/api/routines/${targetRoutineId}/exercises`, {
        method: 'POST',
        body: JSON.stringify({
          exercise_id: selected.id,
          series: Number(series),
          repetitions: Number(reps),
          weight: String(weight),
          rest_seconds: 90,
        }),
      });
      setAddSuccess('Agregado a tu rutina');
      setTimeout(() => setAddSuccess(''), 2500);
    } catch (err: any) {
      setAddSuccess(err?.message || 'Ya está en esa rutina o error');
    }
  };

  return (
    <div className="space-y-6">
      <div>
        <p className="text-xs font-semibold uppercase tracking-wider text-[var(--text-secondary)]">
          Biblioteca Técnica
        </p>
        <h1 className="text-2xl sm:text-3xl font-bold tracking-tight mt-0.5">Ejercicios</h1>
      </div>

      {/* Search & Segmented Filters */}
      <div className="apple-card p-4 space-y-3">
        <div className="relative">
          <Search className="w-4 h-4 text-[var(--text-tertiary)] absolute left-3.5 top-1/2 -translate-y-1/2" />
          <input
            value={search}
            onChange={(e) => setSearch(e.target.value)}
            placeholder="Buscar por nombre, músculo o técnica..."
            className="w-full pl-10 pr-4 py-2.5 text-sm apple-pill-input"
          />
        </div>

        {/* Category Pills */}
        <div className="flex gap-1.5 overflow-x-auto pb-1">
          {[
            { id: 'all', label: 'Todos' },
            { id: 'strength', label: 'Fuerza' },
            { id: 'cardio', label: 'Cardio' },
            { id: 'flexibility', label: 'Flexibilidad' },
            { id: 'balance', label: 'Equilibrio' },
          ].map((c) => (
            <button
              key={c.id}
              onClick={() => setCategory(c.id)}
              className={`px-3.5 py-1.5 rounded-full text-xs font-semibold whitespace-nowrap transition-all cursor-pointer ${
                category === c.id
                  ? 'bg-[#007AFF] text-white shadow-sm'
                  : 'bg-[var(--bg-subtle)] text-[var(--text-secondary)] hover:text-[var(--text-primary)]'
              }`}
            >
              {c.label}
            </button>
          ))}
        </div>

        {/* Secondary Muscle + Difficulty Filters */}
        <div className="grid grid-cols-2 gap-2.5">
          <select
            value={muscle}
            onChange={(e) => setMuscle(e.target.value)}
            className="px-3 py-2 text-xs font-medium apple-pill-input"
          >
            <option value="all">Todos los músculos</option>
            {muscleGroups.map((m) => (
              <option key={m} value={m}>
                {m}
              </option>
            ))}
          </select>

          <select
            value={difficulty}
            onChange={(e) => setDifficulty(e.target.value)}
            className="px-3 py-2 text-xs font-medium apple-pill-input"
          >
            <option value="all">Cualquier dificultad</option>
            <option value="beginner">Principiante</option>
            <option value="intermediate">Intermedio</option>
            <option value="advanced">Avanzado</option>
          </select>
        </div>
      </div>

      {/* Personalized Recommendations Strip */}
      {recommended.length > 0 && search === '' && category === 'all' && muscle === 'all' && (
        <section className="space-y-2.5">
          <div className="flex items-center gap-1.5">
            <Sparkles className="w-4 h-4 text-[#007AFF]" />
            <h2 className="text-sm font-bold tracking-tight">Recomendados según tu perfil</h2>
          </div>
          <div className="flex gap-3 overflow-x-auto pb-2 -mx-1 px-1">
            {recommended.slice(0, 5).map((ex) => (
              <button
                key={ex.id}
                onClick={() => setSelected(ex)}
                className="apple-card p-4 min-w-[230px] max-w-[250px] text-left shrink-0 hover:scale-[1.02] cursor-pointer flex flex-col justify-between gap-2"
              >
                <div>
                  <span className="inline-block px-2 py-0.5 rounded-full text-[10px] font-bold bg-[#007AFF]/12 text-[#007AFF] mb-1.5">
                    {ex.recommendation_reason || 'Ideal para vos'}
                  </span>
                  <h3 className="font-bold text-sm leading-snug">{ex.name}</h3>
                </div>
                <div className="flex items-center justify-between text-[11px] text-[var(--text-secondary)] pt-1">
                  <span>{ex.main_muscle_group}</span>
                  <span>{formatCategory(ex.category)}</span>
                </div>
              </button>
            ))}
          </div>
        </section>
      )}

      {/* Main Catalog Grid */}
      {loading ? (
        <div className="apple-card p-10 text-center text-xs text-[var(--text-secondary)]">
          Cargando catálogo de ejercicios...
        </div>
      ) : filtered.length === 0 ? (
        <div className="apple-card p-10 text-center text-sm text-[var(--text-secondary)]">
          No encontramos ejercicios con esos filtros.
        </div>
      ) : (
        <div className="grid grid-cols-1 sm:grid-cols-2 gap-3.5">
          {filtered.map((ex) => (
            <button
              key={ex.id}
              onClick={() => setSelected(ex)}
              className="apple-card p-4 text-left flex items-start justify-between gap-3 hover:scale-[1.01] cursor-pointer"
            >
              <div className="space-y-1 min-w-0">
                <div className="flex items-center gap-1.5 flex-wrap">
                  <span className="px-2 py-0.5 rounded-full text-[10px] font-semibold bg-[var(--bg-subtle)] text-[var(--text-secondary)]">
                    {ex.main_muscle_group}
                  </span>
                  <span className="px-2 py-0.5 rounded-full text-[10px] font-semibold bg-[#007AFF]/10 text-[#007AFF]">
                    {formatCategory(ex.category)}
                  </span>
                  <span className="text-[10px] text-[var(--text-tertiary)]">
                    {formatExperience(ex.difficult_level)}
                  </span>
                </div>
                <h3 className="font-bold text-sm sm:text-base truncate">{ex.name}</h3>
                <p className="text-xs text-[var(--text-secondary)] line-clamp-2">{ex.description}</p>
              </div>
              <div className="w-9 h-9 rounded-2xl bg-[var(--bg-subtle)] flex items-center justify-center shrink-0 text-[#007AFF]">
                <PlayCircle className="w-5 h-5" />
              </div>
            </button>
          ))}
        </div>
      )}

      {/* iOS Sheet Modal for Exercise Details + Video + Quick Add */}
      {selected && (
        <div className="fixed inset-0 z-50 flex items-end sm:items-center justify-center p-0 sm:p-4">
          <div
            className="fixed inset-0 bg-black/50 backdrop-blur-sm"
            onClick={() => setSelected(null)}
          />
          <div className="relative z-10 w-full max-w-lg max-h-[90vh] overflow-y-auto apple-card rounded-t-[28px] sm:rounded-[28px] p-5 sm:p-6 space-y-4">
            <div className="flex items-start justify-between gap-3">
              <div>
                <div className="flex items-center gap-2 mb-1">
                  <span className="px-2.5 py-0.5 rounded-full text-[11px] font-semibold bg-[#007AFF]/12 text-[#007AFF]">
                    {selected.main_muscle_group}
                  </span>
                  <span className="text-xs text-[var(--text-secondary)]">
                    {formatCategory(selected.category)} · {formatExperience(selected.difficult_level)}
                  </span>
                </div>
                <h2 className="text-xl font-bold tracking-tight">{selected.name}</h2>
              </div>
              <button
                onClick={() => setSelected(null)}
                className="p-2 rounded-full bg-[var(--bg-subtle)] cursor-pointer"
              >
                <X className="w-4 h-4" />
              </button>
            </div>

            {getYoutubeEmbed(selected.example) ? (
              <div className="aspect-video w-full rounded-2xl overflow-hidden bg-black">
                <iframe
                  src={getYoutubeEmbed(selected.example)!}
                  title={selected.name}
                  className="w-full h-full"
                  allow="accelerometer; autoplay; clipboard-write; encrypted-media; gyroscope; picture-in-picture"
                  allowFullScreen
                />
              </div>
            ) : (
              selected.example && (
                <a
                  href={selected.example}
                  target="_blank"
                  rel="noreferrer"
                  className="inline-flex items-center gap-1.5 text-xs font-semibold text-[#007AFF] hover:underline"
                >
                  <span>Ver video demostrativo externo</span>
                  <ExternalLink className="w-3.5 h-3.5" />
                </a>
              )
            )}

            <div className="space-y-2">
              <h3 className="text-xs font-bold uppercase tracking-wider text-[var(--text-secondary)]">
                Descripción
              </h3>
              <p className="text-sm text-[var(--text-primary)] leading-relaxed">{selected.description}</p>
            </div>

            <div className="p-3.5 rounded-2xl bg-[var(--bg-subtle)] space-y-1.5">
              <h3 className="text-xs font-bold uppercase tracking-wider text-[var(--text-secondary)]">
                Técnica paso a paso
              </h3>
              <p className="text-xs sm:text-sm text-[var(--text-primary)] leading-relaxed">
                {selected.instructions}
              </p>
            </div>

            {routines.length > 0 && (
              <form
                onSubmit={handleQuickAddToRoutine}
                className="pt-3 border-t border-[var(--border-hairline)] space-y-3"
              >
                <p className="text-xs font-bold flex items-center gap-1.5">
                  <Dumbbell className="w-3.5 h-3.5 text-[#007AFF]" />
                  Sumar rápido a una de tus rutinas
                </p>
                <select
                  value={targetRoutineId}
                  onChange={(e) => setTargetRoutineId(e.target.value)}
                  className="w-full px-3 py-2 text-xs font-medium apple-pill-input"
                >
                  {routines.map((r) => (
                    <option key={r.id} value={r.id}>
                      {r.name}
                    </option>
                  ))}
                </select>
                <div className="grid grid-cols-3 gap-2">
                  <div>
                    <label className="text-[10px] text-[var(--text-secondary)] font-semibold">Series</label>
                    <input
                      type="number"
                      min={1}
                      max={20}
                      value={series}
                      onChange={(e) => setSeries(Number(e.target.value))}
                      className="w-full px-3 py-1.5 text-xs apple-pill-input tabular-nums"
                    />
                  </div>
                  <div>
                    <label className="text-[10px] text-[var(--text-secondary)] font-semibold">Reps</label>
                    <input
                      type="number"
                      min={1}
                      max={200}
                      value={reps}
                      onChange={(e) => setReps(Number(e.target.value))}
                      className="w-full px-3 py-1.5 text-xs apple-pill-input tabular-nums"
                    />
                  </div>
                  <div>
                    <label className="text-[10px] text-[var(--text-secondary)] font-semibold">Peso (kg)</label>
                    <input
                      type="text"
                      value={weight}
                      onChange={(e) => setWeight(e.target.value)}
                      className="w-full px-3 py-1.5 text-xs apple-pill-input tabular-nums"
                    />
                  </div>
                </div>
                <button
                  type="submit"
                  className="w-full py-2.5 rounded-full bg-[#007AFF] text-white text-xs font-semibold flex items-center justify-center gap-1.5 cursor-pointer"
                >
                  {addSuccess ? <Check className="w-4 h-4" /> : <Plus className="w-4 h-4" />}
                  <span>{addSuccess || 'Agregar a rutina'}</span>
                </button>
              </form>
            )}
          </div>
        </div>
      )}
    </div>
  );
};
