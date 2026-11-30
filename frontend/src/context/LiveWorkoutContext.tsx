import React, { createContext, useContext, useEffect, useState } from 'react';
import type { WorkoutPrefill, WorkoutSet } from '../types/api';

export interface ActiveSetState extends WorkoutSet {
  completed: boolean;
}

export interface ActiveExerciseState {
  exercise_id: string;
  exercise_name: string;
  main_muscle_group: string;
  category: string;
  example: string;
  instructions: string;
  rest_seconds: number;
  suggest_increase_weight: boolean;
  suggested_weight: number;
  overload_message?: string;
  sets: ActiveSetState[];
}

export interface ActiveWorkoutSession {
  routine_id: string;
  routine_name: string;
  started_at: number;
  exercises: ActiveExerciseState[];
  rpe: number;
  notes: string;
}

interface LiveWorkoutContextValue {
  session: ActiveWorkoutSession | null;
  elapsedSeconds: number;
  restRemaining: number;
  startSession: (prefill: WorkoutPrefill) => void;
  updateSet: (exIdx: number, setIdx: number, patch: Partial<ActiveSetState>) => void;
  addSet: (exIdx: number) => void;
  removeSet: (exIdx: number, setIdx: number) => void;
  applySuggestedOverload: (exIdx: number) => void;
  triggerRest: (seconds: number) => void;
  skipRest: () => void;
  setMeta: (rpe: number, notes: string) => void;
  clearSession: () => void;
}

const LiveWorkoutContext = createContext<LiveWorkoutContextValue>({
  session: null,
  elapsedSeconds: 0,
  restRemaining: 0,
  startSession: () => {},
  updateSet: () => {},
  addSet: () => {},
  removeSet: () => {},
  applySuggestedOverload: () => {},
  triggerRest: () => {},
  skipRest: () => {},
  setMeta: () => {},
  clearSession: () => {},
});

export const LiveWorkoutProvider: React.FC<{ children: React.ReactNode }> = ({ children }) => {
  const [session, setSession] = useState<ActiveWorkoutSession | null>(() => {
    try {
      const raw = sessionStorage.getItem('gymmy_live_workout');
      return raw ? JSON.parse(raw) : null;
    } catch {
      return null;
    }
  });
  const [elapsedSeconds, setElapsedSeconds] = useState(0);
  const [restUntil, setRestUntil] = useState<number>(0);
  const [restRemaining, setRestRemaining] = useState<number>(0);

  useEffect(() => {
    if (session) {
      sessionStorage.setItem('gymmy_live_workout', JSON.stringify(session));
    } else {
      sessionStorage.removeItem('gymmy_live_workout');
    }
  }, [session]);

  useEffect(() => {
    if (!session) {
      setElapsedSeconds(0);
      return;
    }
    const tick = () => {
      setElapsedSeconds(Math.max(0, Math.floor((Date.now() - session.started_at) / 1000)));
      if (restUntil > Date.now()) {
        setRestRemaining(Math.ceil((restUntil - Date.now()) / 1000));
      } else {
        setRestRemaining(0);
      }
    };
    tick();
    const id = window.setInterval(tick, 1000);
    return () => window.clearInterval(id);
  }, [session, restUntil]);

  const startSession = (prefill: WorkoutPrefill) => {
    const exercises: ActiveExerciseState[] = prefill.exercises.map((ex) => ({
      exercise_id: ex.exercise_id,
      exercise_name: ex.exercise_name,
      main_muscle_group: ex.main_muscle_group,
      category: ex.category,
      example: ex.example,
      instructions: ex.instructions,
      rest_seconds: ex.rest_seconds || 90,
      suggest_increase_weight: ex.suggest_increase_weight,
      suggested_weight: ex.suggested_weight,
      overload_message: ex.overload_message,
      sets: ex.prefilled_sets.map((s) => ({
        ...s,
        completed: false,
      })),
    }));

    setSession({
      routine_id: prefill.routine_id,
      routine_name: prefill.routine_name,
      started_at: Date.now(),
      exercises,
      rpe: 8,
      notes: '',
    });
  };

  const updateSet = (exIdx: number, setIdx: number, patch: Partial<ActiveSetState>) => {
    setSession((prev) => {
      if (!prev) return prev;
      const nextEx = [...prev.exercises];
      const targetEx = { ...nextEx[exIdx] };
      const nextSets = [...targetEx.sets];
      const wasCompleted = nextSets[setIdx].completed;
      nextSets[setIdx] = { ...nextSets[setIdx], ...patch };
      targetEx.sets = nextSets;
      nextEx[exIdx] = targetEx;

      if (!wasCompleted && patch.completed) {
        setRestUntil(Date.now() + (targetEx.rest_seconds || 90) * 1000);
      }
      return { ...prev, exercises: nextEx };
    });
  };

  const addSet = (exIdx: number) => {
    setSession((prev) => {
      if (!prev) return prev;
      const nextEx = [...prev.exercises];
      const targetEx = { ...nextEx[exIdx] };
      const last = targetEx.sets[targetEx.sets.length - 1] || { repetitions: 10, weight: 0 };
      targetEx.sets = [
        ...targetEx.sets,
        {
          set_number: targetEx.sets.length + 1,
          repetitions: last.repetitions,
          weight: last.weight,
          completed: false,
        },
      ];
      nextEx[exIdx] = targetEx;
      return { ...prev, exercises: nextEx };
    });
  };

  const removeSet = (exIdx: number, setIdx: number) => {
    setSession((prev) => {
      if (!prev) return prev;
      const nextEx = [...prev.exercises];
      const targetEx = { ...nextEx[exIdx] };
      if (targetEx.sets.length <= 1) return prev;
      targetEx.sets = targetEx.sets
        .filter((_, idx) => idx !== setIdx)
        .map((s, idx) => ({ ...s, set_number: idx + 1 }));
      nextEx[exIdx] = targetEx;
      return { ...prev, exercises: nextEx };
    });
  };

  const applySuggestedOverload = (exIdx: number) => {
    setSession((prev) => {
      if (!prev) return prev;
      const nextEx = [...prev.exercises];
      const targetEx = { ...nextEx[exIdx] };
      targetEx.sets = targetEx.sets.map((s) => ({
        ...s,
        weight: targetEx.suggested_weight,
      }));
      targetEx.suggest_increase_weight = false;
      nextEx[exIdx] = targetEx;
      return { ...prev, exercises: nextEx };
    });
  };

  const triggerRest = (seconds: number) => {
    setRestUntil(Date.now() + seconds * 1000);
  };

  const skipRest = () => {
    setRestUntil(0);
    setRestRemaining(0);
  };

  const setMeta = (rpe: number, notes: string) => {
    setSession((prev) => (prev ? { ...prev, rpe, notes } : prev));
  };

  const clearSession = () => {
    setSession(null);
    setRestUntil(0);
    setRestRemaining(0);
  };

  return (
    <LiveWorkoutContext.Provider
      value={{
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
      }}
    >
      {children}
    </LiveWorkoutContext.Provider>
  );
};

export const useLiveWorkout = () => useContext(LiveWorkoutContext);
