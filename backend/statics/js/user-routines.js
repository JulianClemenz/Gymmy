// --- Funciones de Ayuda ---

/**
 * Obtiene el token de autenticación desde sessionStorage.
 */
function getToken() {
  return sessionStorage.getItem('access_token');
}

/**
 * Obtiene los datos del usuario (incluyendo el ID) desde sessionStorage.
 */
function getCurrentUser() {
  const userStr = sessionStorage.getItem('user');
  if (!userStr) {
    // Si no hay usuario,problema de autenticación
    logout(); // Redirigir al login
    return null;
  }
  return JSON.parse(userStr);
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

/**
 * Función de logout 
 */
function logout() {
  sessionStorage.removeItem('access_token');
  sessionStorage.removeItem('refresh_token');
  sessionStorage.removeItem('user');
  window.location.href = '/index.html';
}


// --- Lógica de la Página ---

/**
 * Carga las rutinas del usuario en la tabla.
 */
async function loadRoutines() {
  const tableBody = document.getElementById('routines-table-body');
  const errorElement = document.getElementById('error_msg');
  const currentUser = getCurrentUser();

  if (!currentUser || !currentUser.id) {
    if (errorElement) errorElement.textContent = 'No se pudo identificar al usuario. Por favor, inicia sesión de nuevo.';
    console.warn("No se pudo obtener el ID del usuario desde sessionStorage.");
  }

  tableBody.innerHTML = '<tr><td colspan="4">Cargando tus rutinas...</td></tr>';

  try {
    const response = await fetchApi('/api/routines');
    if (!response.ok) {
      // Manejo de respuesta 204 (No Content) o 404 (Not Found)
      if (response.status === 204 || response.status === 404) {
        tableBody.innerHTML = '<tr><td colspan="4">Aún no has creado ninguna rutina.</td></tr>';
        return;
      }
      const errData = await response.json();
      throw new Error(errData.error || 'No se pudieron cargar las rutinas');
    }

    const routines = await response.json();

    if (!routines) {
      tableBody.innerHTML = '<tr><td colspan="4">Aún no has creado ninguna rutina.</td></tr>';
      return;
    }

    // Filtramos para mostrar SÓLO las rutinas creadas por el usuario actual
    const userRoutines = routines.filter(r => r.CreatorUserID === currentUser.id);

    tableBody.innerHTML = '';

    if (userRoutines && userRoutines.length > 0) {
      userRoutines.forEach(routine => {
        const row = document.createElement('tr');
        const dateStr = routine.EditionDate || routine.CreationDate || new Date().toISOString();
        const date = new Date(dateStr);
        const formattedDate = date.toLocaleDateString('es-ES', {
          day: '2-digit',
          month: '2-digit',
          year: 'numeric'
        });

        // --- MODIFICACIÓN 1: Botón "Terminar" añadido ---
        row.innerHTML = `
          <td><strong>${routine.Name}</strong></td>
          <td>${routine.ExcerciseList ? routine.ExcerciseList.length : 0}</td>
          <td>${formattedDate}</td>
          <td class="d-flex gap-2 flex-wrap">
            <button 
              type="button" 
              class="btn btn-success btn-sm btn-finish-routine" 
              data-id="${routine.ID}"
              data-name="${routine.Name}">
              Terminar
            </button>
            <a href="user-routine-view.html?id=${routine.ID}" class="btn btn-outline-info btn-sm">Ver</a>
            <a href="user-routine-edit.html?id=${routine.ID}" class="btn btn-outline-primary btn-sm">Editar</a> 
            <button type="button" class="btn btn-outline-danger btn-sm btn-delete-routine" data-id="${routine.ID}">
              Eliminar
            </button>
          </td>
        `;
        tableBody.appendChild(row);
      });
    } else {
      tableBody.innerHTML = '<tr><td colspan="4">Aún no has creado ninguna rutina.</td></tr>';
    }

  } catch (error) {
    console.error('Error al cargar rutinas:', error);
    if (errorElement) errorElement.textContent = `Error: ${error.message}`;
    tableBody.innerHTML = `<tr><td colspan="4" class="text-danger">Error al cargar las rutinas.</td></tr>`;
  }
}

/**
 * Maneja el clic en el botón de eliminar rutina.
 */
async function handleDeleteRoutine(routineId) {
  if (!confirm('¿Estás seguro de que deseas eliminar esta rutina? Esta acción no se puede deshacer.')) {
    return;
  }

  const errorElement = document.getElementById('error_msg');
  if (errorElement) errorElement.textContent = ''; // Limpiar errores previos

  try {
    const response = await fetchApi(`/api/routines/${routineId}`, {
      method: 'DELETE'
    });

    if (!response.ok) {
      const errorData = await response.json();
      throw new Error(errorData.error || 'Error al eliminar la rutina.');
    }

    alert('Rutina eliminada correctamente.');
    loadRoutines(); // Recargar la tabla

  } catch (error) {
    console.error('Error al eliminar rutina:', error);
    if (errorElement) errorElement.textContent = `Error: ${error.message}`;
  }
}

let finishWorkoutModalInstance;
let currentFinishExercises = [];

/**
 * Abre el modal para cargar los pesos reales usados al terminar una rutina.
 */
async function handleFinishRoutine(routineId, routineName) {
  const errorElement = document.getElementById('error_msg');
  if (errorElement) errorElement.textContent = '';

  const modalError = document.getElementById('finish_modal_error');
  const container = document.getElementById('finish_exercises_container');
  const confirmBtn = document.getElementById('btn_confirm_finish_workout');

  document.getElementById('finish_routine_id').value = routineId;
  document.getElementById('finish_routine_name').textContent = routineName;
  modalError.textContent = '';
  container.innerHTML = '<p class="text-muted">Cargando ejercicios de la rutina...</p>';
  confirmBtn.disabled = true;
  currentFinishExercises = [];

  finishWorkoutModalInstance.show();

  try {
    const routineResp = await fetchApi(`/api/routines/${routineId}`);
    if (!routineResp.ok) {
      const errData = await routineResp.json();
      throw new Error(errData.error || 'No se pudo cargar la rutina.');
    }
    const routine = await routineResp.json();

    if (!routine.ExcerciseList || routine.ExcerciseList.length === 0) {
      container.innerHTML = '<div class="alert alert-warning mb-0">Esta rutina aún no tiene ejercicios. Añadí ejercicios antes de registrarla como terminada.</div>';
      return;
    }

    const detailedExercises = await Promise.all(
      routine.ExcerciseList.map(async (ex) => {
        try {
          const exResp = await fetchApi(`/api/exercises/${ex.exercise_id}`);
          if (exResp.ok) {
            const exData = await exResp.json();
            return { ...ex, Name: exData.Name || 'Ejercicio' };
          }
        } catch (_) {}
        return { ...ex, Name: 'Ejercicio' };
      })
    );

    currentFinishExercises = detailedExercises;
    renderFinishExercisesForm(detailedExercises, container);
    confirmBtn.disabled = false;
  } catch (error) {
    console.error('Error al preparar registro de entrenamiento:', error);
    modalError.textContent = error.message;
    container.innerHTML = '';
  }
}

function renderFinishExercisesForm(exercises, container) {
  container.innerHTML = '';

  exercises.forEach((ex, exIdx) => {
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
}

async function submitFinishWorkout() {
  const routineId = document.getElementById('finish_routine_id').value;
  const modalError = document.getElementById('finish_modal_error');
  const confirmBtn = document.getElementById('btn_confirm_finish_workout');
  modalError.textContent = '';

  const exerciseCards = document.querySelectorAll('#finish_exercises_container .finish-exercise-card');
  const exercisesPayload = [];

  for (const card of exerciseCards) {
    const exIdx = parseInt(card.dataset.exerciseIdx, 10);
    const exInfo = currentFinishExercises[exIdx];
    const setRows = card.querySelectorAll('.finish-set-row');
    const sets = [];

    for (const row of setRows) {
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
    const response = await fetchApi(`/api/workouts/${routineId}`, {
      method: 'POST',
      body: JSON.stringify({ exercises: exercisesPayload })
    });

    if (!response.ok) {
      const errorData = await response.json();
      throw new Error(errorData.error || 'Error al registrar el entrenamiento.');
    }

    finishWorkoutModalInstance.hide();
    alert('¡Entrenamiento y pesos registrados exitosamente en tu historial!');
  } catch (error) {
    console.error('Error al terminar rutina:', error);
    modalError.textContent = error.message;
  } finally {
    confirmBtn.disabled = false;
  }
}


// --- Inicialización ---
document.addEventListener('DOMContentLoaded', () => {
  const modalEl = document.getElementById('finishWorkoutModal');
  if (modalEl) {
    finishWorkoutModalInstance = new bootstrap.Modal(modalEl);
  }

  const confirmBtn = document.getElementById('btn_confirm_finish_workout');
  if (confirmBtn) {
    confirmBtn.addEventListener('click', submitFinishWorkout);
  }

  // 1. Cargar las rutinas al iniciar
  loadRoutines();

  // 2. Escuchar clics en la tabla para los botones de eliminar y terminar
  const tableBody = document.getElementById('routines-table-body');
  tableBody.addEventListener('click', (event) => {
    const deleteButton = event.target.closest('.btn-delete-routine');

    if (deleteButton) {
      const routineId = deleteButton.dataset.id;
      handleDeleteRoutine(routineId);
    }

    const finishButton = event.target.closest('.btn-finish-routine');
    if (finishButton) {
      const routineId = finishButton.dataset.id;
      const routineName = finishButton.dataset.name;
      handleFinishRoutine(routineId, routineName);
    }
  });
});