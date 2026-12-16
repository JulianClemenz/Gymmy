# Gymmy — Smart Fitness Tracking & 360° Analytics Platform

[![Gymmy CI](https://github.com/JulianClemenz/Gymmy/actions/workflows/ci.yml/badge.svg)](https://github.com/JulianClemenz/Gymmy/actions/workflows/ci.yml)
![Go](https://img.shields.io/badge/Go-1.24-00ADD8?logo=go&logoColor=white)
![Gin](https://img.shields.io/badge/Gin-REST_API-008ECF?logo=go&logoColor=white)
![React](https://img.shields.io/badge/React-19_%2B_TypeScript-61DAFB?logo=react&logoColor=0A0A0A)
![MongoDB Atlas](https://img.shields.io/badge/MongoDB_Atlas-Pipelines_%26_TTL-47A248?logo=mongodb&logoColor=white)
![Upstash Redis](https://img.shields.io/badge/Upstash_Redis-Cache--Aside-00E9A3?logo=redis&logoColor=0A0A0A)
![Docker](https://img.shields.io/badge/Docker-Multi--Stage-2496ED?logo=docker&logoColor=white)

Plataforma full-stack de entrenamiento inteligente, **sobrecarga progresiva automatizada** y **analítica ejecutiva 360°**, construida con una arquitectura distribuida lista para la nube en **Go (Gin)**, **MongoDB Atlas**, **Upstash Redis** y **React + Vite + Tailwind CSS** (inspirada en *Apple Human Interface Guidelines*).

### Enlaces en Producción (Render Cloud)
* **Web App (Live Demo):** [https://gymmy-web.onrender.com](https://gymmy-web.onrender.com)
* **Documentación Interactiva (Swagger OpenAPI 3.0):** [https://gymmy-api-acg9.onrender.com/swagger](https://gymmy-api-acg9.onrender.com/swagger)
* **Estado del Servicio (`/health`):** [https://gymmy-api-acg9.onrender.com/health](https://gymmy-api-acg9.onrender.com/health)

---

## Accesos Demo Instantáneos (1 clic en `/login` o desde `/swagger`)

El sistema incluye un motor de **semilla idempotente** que garantiza datos históricos realistas (curvas de peso, 90 días de entrenamientos con progresión de cargas, casos de retención y riesgo de abandono) protegiendo las credenciales y recursos base contra modificaciones destructivas:

| Rol |Experiencia Visual | Email | Contraseña | Qué permite explorar |
| :--- | :--- | :--- | :--- | :--- |
| **Cliente Demo** | Mobile-First App | `mateo@gymmy.app` | `Gymmy1234` | Entrenamiento en vivo, sugerencia automática `+2.5 kg`, 1RM (Epley), radar muscular, IMC y evolución corporal. |
| **Admin Demo** | PC Studio Console | `admin@gymmy.app` | `Gymmy1234` | WAU/MAU, embudo de activación, alertas de *Churn Risk*, heatmap horario `7x24`, ejercicios huérfanos y gestión de plantillas. |

> **Documentación interactiva OpenAPI 3.0:** Abrí **[`https://gymmy-api-acg9.onrender.com/swagger`](https://gymmy-api-acg9.onrender.com/swagger)** (o `http://localhost:8080/swagger` en local) para explorar y ejecutar todos los endpoints directamente desde el navegador.

---

## Arquitectura del Sistema

```mermaid
flowchart LR
    User["Usuario / Reclutador"]
    Cron["cron-job.org (Ping cada 14m)"]

    subgraph RenderCloud["Render Cloud"]
        Web["React 19 SPA (Static Site CDN)"]
        API["Go + Gin API (Docker Multi-Stage Non-Root)"]
    end

    subgraph DataLayer["Capa de Datos Cloud (Free Tier Optimizado)"]
        Redis["Upstash Redis TLS (Cache-Aside + Fallback)"]
        Atlas["MongoDB Atlas M0 (Aggregation Pipelines + TTL)"]
    end

    User -->|"HTTPS"| Web
    Web -->|"REST JSON + JWT Bearer"| API
    User -->|"OpenAPI 3.0 (/swagger)"| API
    Cron -->|"GET o HEAD /health"| API

    API -->|"1. Lookup / Invalidate (400ms timeout)"| Redis
    API -->|"2. Cache Miss / Writes / Pipelines"| Atlas
```

---

## Decisiones de Ingeniería Destacadas

1. **Eliminación de consultas `N+1` mediante MongoDB Aggregation Pipelines:**
   * En entornos cloud la latencia de red entre contenedor y base de datos (~30–50 ms por viaje) penaliza severamente los bucles de consultas.
   * Endpoints críticos como el ranking global de ejercicios (`$unwind` → `$group` → `$lookup` → `$sort`), detección en lote de sesiones activas y resúmenes mensuales por usuario (`$facet`) se resuelven **en un único viaje a MongoDB Atlas**, minimizando tráfico de red y consumo de RAM en el contenedor (512 MB en Render Free).
2. **Índices Compuestos + Purga Automática (TTL Index) para cuidar Atlas M0:**
   * Se declaran índices únicos (`email`, `user_name`, `excercises.name`) y compuestos (`{user_id: 1, date_and_hours: -1}`, `{category: 1, difficult_level: 1, main_muscle_group: 1}`).
   * La colección `sessions` incorpora un **índice TTL a 30 días post-expiración**: MongoDB limpia sesiones antiguas automáticamente sin agotar los 512 MB de disco de M0, preservando la ventana histórica de 30 días usada por las métricas de MAU y mapa de calor horario.
3. **Caché Distribuida con Upstash Redis (`Cache-Aside` + Invalidación con `SCAN` + Fallback Transparente):**
   * Se cachean únicamente lecturas de alto retorno: catálogo de ejercicios (`15m`), plantillas oficiales base (`15m`, aplicando badges personalizados por usuario en memoria), analíticas ejecutivas de Admin (`3m`) y analítica 360° por usuario (`5m`).
   * **Invalidación por eventos:** Mutaciones de workouts, peso, perfil, rutinas o catálogo invalidan selectivamente las claves afectadas usando `SCAN` no bloqueante (evitando `KEYS *`).
   * **Resiliencia:** Timeouts estrictos de `400 ms`; si `REDIS_URL` no está definido o Redis experimenta una caída, el sistema degrada silenciosamente a MongoDB sin afectar al usuario.
4. **Protección de Cuota en `/health` + Alta Disponibilidad:**
   * `GET` y `HEAD /health` envían `Cache-Control: no-store` para que `cron-job.org` mantenga activo el contenedor cada 14 minutos, pero **cachean internamente por 60 segundos** el resultado del `Ping` a Mongo/Redis (forzable con `?deep=true`). Esto evita que el health-probe interno de Render (cada ~5 s) consuma los 500.000 comandos mensuales gratuitos de Upstash.
5. **Contenedor Seguro y Apagado Limpio (*Graceful Shutdown*):**
   * Imagen Docker multi-stage (`golang:1.24-alpine` → `alpine:3.21` ~15 MB) con binario estático `CGO_ENABLED=0`, certificados TLS (`ca-certificates`), usuario sin privilegios (`gymmy`) y captura de señales `SIGINT`/`SIGTERM` para drenar peticiones HTTP y cerrar pools limpiamente en cada redeploy.

---

## Estructura del Repositorio

```text
Gymmy/
├── .github/workflows/ci.yml   # Pipeline CI paralelo (Go vet/test -race, Vite build, Docker build)
├── render.yaml                # Infrastructure as Code (Render Web Service Docker + Static Site SPA)
├── backend/
│   ├── Dockerfile             # Build multi-stage optimizado y non-root
│   ├── config/                # Carga y validación de variables de entorno (.env + OS env)
│   ├── docs/                  # OpenAPI 3.0 embebido con go:embed y servido en /swagger
│   ├── handlers/              # Controladores HTTP Gin (Auth, Users, Exercises, Routines, Workouts, Admin, Health)
│   ├── middleware/            # Autenticación JWT, control de roles y CORS estricto configurable
│   ├── models/ & dto/         # Entidades BSON y contratos JSON desacoplados
│   ├── repositories/          # MongoDB Atlas pool, EnsureIndexes, Aggregation Pipelines y Redis CacheProvider
│   └── services/              # Lógica de negocio, sobrecarga progresiva, analítica 360° y Seed idempotente protegido
└── frontend/
    └── src/                   # SPA React 19 + TypeScript + Tailwind v4 + Recharts (Cliente Mobile & Admin Studio)
```

---

## Ejecución en Desarrollo Local

### Requisitos
* **Go** `1.24+`
* **Node.js** `20+`
* **MongoDB** local (por defecto `mongodb://localhost:27019`) o URI de Atlas (`REDIS_URL` es opcional gracias al fallback automático).

### 1. Iniciar Backend
```powershell
cd backend
Copy-Item .env.example .env   # Ajustá MONGODB_URI si tu Mongo local usa el puerto 27017
go run main.go
```
* API disponible en `http://localhost:8080`
* Swagger UI disponible en `http://localhost:8080/swagger`
* Healthcheck disponible en `http://localhost:8080/health`

### 2. Iniciar Frontend
```powershell
cd frontend
Copy-Item .env.example .env
npm install
npm run dev
```
* Aplicación web disponible en `http://localhost:5173`

---

## Guía Paso a Paso de Despliegue en la Nube (100% Free Tier)

### Paso 1 — MongoDB Atlas (M0 Free)
1. Creá un cluster **M0 Free** en [MongoDB Atlas](https://www.mongodb.com/cloud/atlas) (recomendado región **AWS `us-east-1` Virginia**).
2. En **Database Access**, creá un usuario con permisos *Read and write to any database*.
3. En **Network Access**, habilitá `0.0.0.0/0` (necesario para las IPs dinámicas del plan gratuito de Render).
4. Copiá el connection string (`mongodb+srv://usuario:password@cluster.xxxxx.mongodb.net/?retryWrites=true&w=majority`).

### Paso 2 — Upstash Redis (Free)
1. Creá una base Redis gratuita en [Upstash](https://upstash.com/) en la **misma región** (`us-east-1`) para minimizar latencia.
2. Copiá la URL con TLS activado (`rediss://default:TOKEN@endpoint.upstash.io:6379`).

### Paso 3 — Render (usando el Blueprint `render.yaml`)
1. Subí tus cambios a GitHub y en [Render](https://render.com/) elegí **New + → Blueprint** seleccionando este repositorio.
2. Render detectará [render.yaml](render.yaml) y creará automáticamente ambos servicios:
   * **`gymmy-api` (Docker Web Service):** Completá `MONGODB_URI`, `REDIS_URL` y en `ALLOWED_ORIGINS` colocá la URL pública de tu frontend (ej. `https://gymmy-web.onrender.com`). `JWT_SECRET` se autogenera de forma segura.
   * **`gymmy-web` (Static Site CDN con regla SPA `/* -> /index.html`):** Completá `VITE_API_URL` con la URL pública de tu API (ej. `https://gymmy-api.onrender.com`).

### Paso 4 — Disponibilidad 24/7 con `cron-job.org`
1. Creá una cuenta gratuita en [cron-job.org](https://cron-job.org/) y añadí un nuevo Cronjob:
   * **URL:** `https://<tu-gymmy-api>.onrender.com/health`
   * **Intervalo:** Cada **14 minutos** (`*/14 * * * *`)
   * **Método HTTP:** `GET` (o `HEAD`)
2. Esto evita el *spin-down* de 15 minutos de Render Free respetando las 750 horas mensuales gratuitas (`31 días × 24 h = 744 h`) y sin agotar comandos de Upstash gracias al throttle de 60s en `/health`.
