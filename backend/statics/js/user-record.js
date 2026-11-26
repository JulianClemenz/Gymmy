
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

let loadedRecords = [];
let workoutDetailModalInstance = null;

// --- Lógica de la Página de Historial ---

/**
 * Carga el historial de entrenamientos (workouts) del usuario.
 */
async function loadRecords() {
  const tableBody = document.getElementById('record-table-body');
  const errorElement = document.getElementById('error_msg');
  errorElement.textContent = '';
  tableBody.innerHTML = '<tr><td colspan="3">Cargando historial...</td></tr>';

  try {
    // 1. Llama al endpoint GetWorkouts
    const response = await fetchApi('/api/workouts');

    if (!response.ok) {
      if (response.status === 404) {
        loadedRecords = [];
        tableBody.innerHTML = '<tr><td colspan="3">Aún no has registrado ningún entrenamiento.</td></tr>';
        return;
      }
      const err = await response.json();
      throw new Error(err.error || 'No se pudo cargar el historial.');
    }

    const records = await response.json(); // Array de WorkoutResponseDTO
    loadedRecords = records || [];

    // 2. Renderizar la tabla
    tableBody.innerHTML = '';
    if (loadedRecords.length > 0) {
      loadedRecords.forEach((record, index) => {
        const row = document.createElement('tr');

        const date = new Date(record.DoneAt);
        const formattedDate = date.toLocaleString('es-ES', {
          day: '2-digit',
          month: '2-digit',
          year: 'numeric',
          hour: '2-digit',
          minute: '2-digit'
        });

        row.innerHTML = `
          <td><strong>${record.RoutineName || 'Rutina eliminada'}</strong></td>
          <td>${formattedDate}</td>
          <td class="d-flex gap-2 flex-wrap">
            <button
              type="button"
              class="btn btn-outline-info btn-sm btn-view-record"
              data-index="${index}">
              Ver detalle
            </button>
            <button 
              type="button" 
              class="btn btn-outline-danger btn-sm btn-delete-record" 
              data-id="${record.id}">
              Eliminar
            </button>
          </td>
        `;
        tableBody.appendChild(row);
      });
    } else {
      tableBody.innerHTML = '<tr><td colspan="3">No hay registros de entrenamientos.</td></tr>';
    }

  } catch (error) {
    console.error('Error al cargar historial:', error);
    errorElement.textContent = error.message;
    tableBody.innerHTML = `<tr><td colspan="3" class="text-danger">Error al cargar.</td></tr>`;
  }
}

/**
 * Muestra en un modal los ejercicios, series y pesos registrados en el workout.
 */
function handleViewRecord(index) {
  const record = loadedRecords[index];
  if (!record || !workoutDetailModalInstance) return;

  const subtitleEl = document.getElementById('detail_workout_subtitle');
  const bodyEl = document.getElementById('detail_workout_body');

  const date = new Date(record.DoneAt);
  const formattedDate = date.toLocaleString('es-ES', {
    day: '2-digit',
    month: '2-digit',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit'
  });

  subtitleEl.textContent = `${record.RoutineName || 'Rutina'} — ${formattedDate}`;

  if (!record.exercises || record.exercises.length === 0) {
    bodyEl.innerHTML = '<p class="text-muted mb-0">Este entrenamiento fue registrado sin detalle de series y pesos.</p>';
    workoutDetailModalInstance.show();
    return;
  }

  let html = '';
  record.exercises.forEach((ex) => {
    let setsHtml = '';
    (ex.sets || []).forEach((s) => {
      setsHtml += `
        <tr>
          <td>Serie #${s.set_number}</td>
          <td>${s.repetitions} reps</td>
          <td><strong>${s.weight} kg</strong></td>
        </tr>
      `;
    });

    html += `
      <div class="card mb-3 shadow-sm">
        <div class="card-body">
          <h6 class="card-title text-primary fw-bold mb-2">${ex.exercise_name || 'Ejercicio'}</h6>
          <div class="table-responsive">
            <table class="table table-sm table-bordered mb-0 align-middle">
              <thead class="table-light">
                <tr>
                  <th>Serie</th>
                  <th>Repeticiones</th>
                  <th>Peso utilizado</th>
                </tr>
              </thead>
              <tbody>
                ${setsHtml}
              </tbody>
            </table>
          </div>
        </div>
      </div>
    `;
  });

  bodyEl.innerHTML = html;
  workoutDetailModalInstance.show();
}

/**
 * Maneja el clic en el botón de eliminar un registro de workout.
 * @param {string} workoutId - El ID del workout a eliminar.
 */
async function handleDeleteRecord(workoutId) {
  if (!confirm('¿Estás seguro de que deseas eliminar este registro del historial?')) {
    return;
  }

  const errorElement = document.getElementById('error_msg');
  errorElement.textContent = '';

  try {
    // Llama al endpoint DeleteWorkout
    const response = await fetchApi(`/api/workouts/${workoutId}`, {
      method: 'DELETE'
    });

    if (!response.ok) {
      const errorData = await response.json();
      throw new Error(errorData.error || 'Error al eliminar el registro.');
    }

    alert('Registro eliminado correctamente.');
    loadRecords(); // Recargar la tabla

  } catch (error) {
    console.error('Error al eliminar registro:', error);
    errorElement.textContent = `Error: ${error.message}`;
  }
}

// --- Inicialización ---
document.addEventListener('DOMContentLoaded', () => {
  const modalEl = document.getElementById('workoutDetailModal');
  if (modalEl) {
    workoutDetailModalInstance = new bootstrap.Modal(modalEl);
  }

  //Cargar los registros al iniciar
  loadRecords();

  //Usar delegación de eventos para los botones de ver detalle y eliminar
  const tableBody = document.getElementById('record-table-body');
  tableBody.addEventListener('click', (event) => {
    const viewButton = event.target.closest('.btn-view-record');
    if (viewButton) {
      const idx = parseInt(viewButton.dataset.index, 10);
      if (!isNaN(idx)) {
        handleViewRecord(idx);
      }
      return;
    }

    const deleteButton = event.target.closest('.btn-delete-record');
    if (deleteButton) {
      const workoutId = deleteButton.dataset.id;
      if (workoutId) {
        handleDeleteRecord(workoutId);
      } else {
        document.getElementById('error_msg').textContent = 'Error: No se pudo encontrar el ID del registro.';
      }
    }
  });
});