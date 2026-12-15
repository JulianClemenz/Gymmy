const API_BASE = (import.meta.env.VITE_API_URL || 'http://localhost:8080').replace(/\/+$/, '');

export class ApiError extends Error {
  status: number;
  constructor(message: string, status: number) {
    super(message);
    this.status = status;
  }
}

async function tryRefreshToken(): Promise<string | null> {
  const refreshToken = localStorage.getItem('gymmy_refresh_token');
  if (!refreshToken) return null;

  try {
    const res = await fetch(`${API_BASE}/refresh`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ refresh_token: refreshToken }),
    });
    if (!res.ok) return null;
    const data = await res.json();
    if (data.access_token) {
      localStorage.setItem('gymmy_access_token', data.access_token);
      return data.access_token;
    }
    return null;
  } catch {
    return null;
  }
}

export async function apiFetch<T>(
  path: string,
  options: RequestInit = {},
  retry = true
): Promise<T> {
  const token = localStorage.getItem('gymmy_access_token');
  const headers: Record<string, string> = {
    'Content-Type': 'application/json',
    ...(options.headers as Record<string, string>),
  };

  if (token) {
    headers['Authorization'] = `Bearer ${token}`;
  }

  const res = await fetch(`${API_BASE}${path}`, {
    ...options,
    headers,
  });

  if (res.status === 401 && retry && !path.startsWith('/login') && !path.startsWith('/refresh')) {
    const newToken = await tryRefreshToken();
    if (newToken) {
      return apiFetch<T>(path, options, false);
    }
    localStorage.removeItem('gymmy_access_token');
    localStorage.removeItem('gymmy_refresh_token');
    localStorage.removeItem('gymmy_user');
    window.dispatchEvent(new Event('gymmy:unauthorized'));
  }

  if (res.status === 204) {
    return undefined as T;
  }

  const text = await res.text();
  let json: any = null;
  try {
    json = text ? JSON.parse(text) : null;
  } catch {
    json = null;
  }

  if (!res.ok) {
    const msg = json?.error || json?.mensaje || json?.message || `Error HTTP ${res.status}`;
    throw new ApiError(msg, res.status);
  }

  return json as T;
}

export const formatExperience = (exp?: string) => {
  switch (exp) {
    case 'beginner':
      return 'Principiante';
    case 'intermediate':
      return 'Intermedio';
    case 'advanced':
      return 'Avanzado';
    default:
      return exp || 'General';
  }
};

export const formatObjetive = (obj?: string) => {
  switch (obj) {
    case 'lose_weight':
      return 'Perder peso';
    case 'gain_weight':
      return 'Ganar masa';
    case 'maintain':
      return 'Mantener';
    default:
      return obj || 'General';
  }
};

export const formatCategory = (cat?: string) => {
  switch (cat) {
    case 'strength':
      return 'Fuerza';
    case 'cardio':
      return 'Cardio';
    case 'flexibility':
      return 'Flexibilidad';
    case 'balance':
      return 'Equilibrio';
    default:
      return cat || 'Fuerza';
  }
};
