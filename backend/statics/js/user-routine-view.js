// --- Funciones de Ayuda ---

/**
 * Obtiene el token de autenticación desde sessionStorage.
 */
function getToken() {
    return sessionStorage.getItem('access_token');
}

/**
 * Realiza una solicitud fetch autenticada.
 */
async function fetchApi(url, options = {}) {
    const token = getToken();

    const headers = {
        'Content-Type': 'application/json',
        'Authorization': `Bearer ${token}`,
        ...options.headers,
    };

    const response = await fetch(url, { ...options, headers });

    if (response.status === 401) {
        alert('Tu sesión ha expirado. Por favor, inicia sesión de nuevo.');
        window.location.href = '/login';
        throw new Error('No autorizado');
    }

    return response;
}

let loadedRoutineId = null;
let loadedRoutineName = '';
let loadedExercisesWithDetails = [];
let finishModalInstance = null;

// --- Lógica de la Página ---

/**
 * Carga los datos de UNA rutina y TODOS sus ejercicios.
 */
async function loadRoutineView() {
    // Obtener el ID de la rutina de la URL
    const urlParams = new URLSearchParams(window.location.search);
    const routineId = urlParams.get('id');

    // Elementos del DOM donde mostraremos los datos
    const routineNameEl = document.getElementById('routine-name-display');
    const exerciseListEl = document.getElementById('exercise-list-container');
    const errorEl = document.getElementById('error_msg');
    const finishBtn = document.getElementById('btn_finish_from_view');

    if (!routineId) {
        errorEl.textContent = 'Error: No se especificó una rutina para ver. Vuelve a la lista.';
        return;
    }

    try {
        // Mostrar "Cargando..."
        routineNameEl.textContent = 'Cargando rutina...';
        exerciseListEl.innerHTML = '';

        // Llama a GetRoutineById en RoutineHandler
        const routineResponse = await fetchApi(`/api/routines/${routineId}`);
        if (!routineResponse.ok) {
            const err = await routineResponse.json();
            throw new Error(err.error || 'No se pudo cargar la rutina.');
        }
        const routine = await routineResponse.json();

        loadedRoutineId = routine.ID || routineId;
        loadedRoutineName = routine.Name;

        // Mostrar el nombre de la rutina
        routineNameEl.textContent = routine.Name;

        // Revisar si hay ejercicios en la lista
        if (!routine.ExcerciseList || routine.ExcerciseList.length === 0) {
            exerciseListEl.innerHTML = '<p class="text-muted fs-5">Esta rutina aún no tiene ejercicios.</p>';
            return;
        }

        // Obtener los detalles (nombre) de CADA ejercicio en la lista        
        const exerciseDetailPromises = routine.ExcerciseList.map(async (exerciseItem) => {
            try {
                const exerciseResponse = await fetchApi(`/api/exercises/${exerciseItem.exercise_id}`);
                if (!exerciseResponse.ok) {
                    console.warn(`No se pudo cargar el ejercicio ID: ${exerciseItem.exercise_id}`);
                    return { ...exerciseItem, Name: 'Ejercicio no encontrado' };
                }
                const exerciseDetails = await exerciseResponse.json();

                return {
                    ...exerciseItem,
                    Name: exerciseDetails.Name
                };
            } catch (e) {
                console.error(e);
                return { ...exerciseItem, Name: 'Error al cargar ejercicio' };
            }
        });

        const exercisesWithDetails = await Promise.all(exerciseDetailPromises);
        loadedExercisesWithDetails = exercisesWithDetails;

        if (finishBtn) {
            finishBtn.classList.remove('d-none');
        }

        // Renderizar los ejercicios en tarjetas
        exercisesWithDetails.forEach(ex => {
            const card = document.createElement('div');
            card.className = 'col-md-6 col-lg-4 mb-3';
            const progressionText = ex.weight && ex.weight.trim() !== '' ? ex.weight : 'Sin indicaciones';
            card.innerHTML = `
                <div class="card h-100 shadow-sm">
                    <div class="card-body">
                        <h5 class="card-title text-primary">${ex.Name}</h5>
                        <ul class="list-group list-group-flush">
                            <li class="list-group-item"><strong>Series:</strong> ${ex.series}</li>
                            <li class="list-group-item"><strong>Repeticiones:</strong> ${ex.repetitions}</li>
                            <li class="list-group-item"><strong>Progresión / Peso:</strong> ${progressionText}</li>
                        </ul>
                    </div>
                </div>
            `;
            exerciseListEl.appendChild(card);
        });

    } catch (error) {
        console.error('Error al cargar la vista de rutina:', error);
        errorEl.textContent = error.message;
        routineNameEl.textContent = 'Error al cargar';
    }
}

function openFinishModalFromView() {
    if (!loadedRoutineId || loadedExercisesWithDetails.length === 0) return;

    document.getElementById('finish_routine_name').textContent = loadedRoutineName;
    document.getElementById('finish_modal_error').textContent = '';

    const container = document.getElementById('finish_exercises_container');
    container.innerHTML = '';

    loadedExercisesWithDetails.forEach((ex, exIdx) => {
        const card = document.createElement('div');
        card.className = 'card mb-3 shadow-sm finish-exercise-card';
        card.dataset.exerciseIdx = exIdx;

        let setsRowsHtml = '';
        const totalSeries = ex.series || 1;
        for (let s = 1; s <= totalSeries; s++) {
            setsRowsHtml += `
                <div class="row g-2 align-items-center mb-2 finish-set-row" data-set-number="${s}">
                    <div class="col-3">
                        <span class="badge bg-secondary">Serie #${s}</span>
                    </div>
                    <div class="col-4">
                        <div class="input-group input-group-sm">
                            <input type="number" class="form-control input-set-reps" min="1" max="500" value="${ex.repetitions || 10}" required>
                            <span class="input-group-text">reps</span>
                        </div>
                    </div>
                    <div class="col-5">
                        <div class="input-group input-group-sm">
                            <input type="number" class="form-control input-set-weight" min="0" max="1000" step="0.5" placeholder="Peso" value="0" required>
                            <span class="input-group-text">kg</span>
                        </div>
                    </div>
                </div>
            `;
        }

        const progressionText = ex.weight && ex.weight.trim() !== '' ? ex.weight : 'Sin indicaciones de progresión';
        card.innerHTML = `
            <div class="card-body">
                <div class="d-flex justify-content-between align-items-center mb-2">
                    <h6 class="card-title mb-0 text-primary fw-bold">${ex.Name}</h6>
                    <span class="text-muted small">Objetivo: ${ex.series} × ${ex.repetitions}</span>
                </div>
                <div class="alert alert-light border py-2 px-3 mb-3 small">
                    <strong>Progresión / Indicaciones:</strong> ${progressionText}
                </div>
                ${setsRowsHtml}
            </div>
        `;
        container.appendChild(card);
    });

    finishModalInstance.show();
}

async function submitFinishFromView() {
    const modalError = document.getElementById('finish_modal_error');
    const confirmBtn = document.getElementById('btn_confirm_finish_workout');
    modalError.textContent = '';

    const cards = document.querySelectorAll('#finish_exercises_container .finish-exercise-card');
    const exercisesPayload = [];

    for (const card of cards) {
        const exIdx = parseInt(card.dataset.exerciseIdx, 10);
        const exInfo = loadedExercisesWithDetails[exIdx];
        const rows = card.querySelectorAll('.finish-set-row');
        const sets = [];

        for (const row of rows) {
            const setNumber = parseInt(row.dataset.setNumber, 10);
            const repsVal = parseInt(row.querySelector('.input-set-reps').value, 10);
            const weightRaw = row.querySelector('.input-set-weight').value;
            const weightVal = parseFloat(weightRaw);

            if (isNaN(repsVal) || repsVal <= 0) {
                modalError.textContent = `Ingresá repeticiones mayores a 0 en ${exInfo.Name} (Serie #${setNumber}).`;
                return;
            }
            if (weightRaw === '' || isNaN(weightVal) || weightVal < 0) {
                modalError.textContent = `Ingresá un peso válido (0 o mayor) en ${exInfo.Name} (Serie #${setNumber}).`;
                return;
            }

            sets.push({
                set_number: setNumber,
                repetitions: repsVal,
                weight: weightVal
            });
        }

        exercisesPayload.push({
            exercise_id: exInfo.exercise_id,
            exercise_name: exInfo.Name,
            sets: sets
        });
    }

    confirmBtn.disabled = true;
    try {
        const response = await fetchApi(`/api/workouts/${loadedRoutineId}`, {
            method: 'POST',
            body: JSON.stringify({ exercises: exercisesPayload })
        });
        if (!response.ok) {
            const errData = await response.json();
            throw new Error(errData.error || 'Error al registrar el entrenamiento.');
        }

        finishModalInstance.hide();
        alert('¡Entrenamiento y pesos registrados exitosamente en tu historial!');
    } catch (error) {
        console.error('Error al registrar entrenamiento:', error);
        modalError.textContent = error.message;
    } finally {
        confirmBtn.disabled = false;
    }
}

// --- Inicialización ---
document.addEventListener('DOMContentLoaded', () => {
    const modalEl = document.getElementById('finishWorkoutModal');
    if (modalEl) {
        finishModalInstance = new bootstrap.Modal(modalEl);
    }

    const finishBtn = document.getElementById('btn_finish_from_view');
    if (finishBtn) {
        finishBtn.addEventListener('click', openFinishModalFromView);
    }

    const confirmBtn = document.getElementById('btn_confirm_finish_workout');
    if (confirmBtn) {
        confirmBtn.addEventListener('click', submitFinishFromView);
    }

    loadRoutineView();
});

