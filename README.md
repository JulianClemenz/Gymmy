# Gymmy 2.0 — Entrenamiento Inteligente & Analítica 360°

Plataforma integral de seguimiento fitness, sobrecarga progresiva y analítica avanzada construida en **Go (Gin + MongoDB)** y **React + Vite + Tailwind CSS** siguiendo los principios visuales de **Apple Human Interface Guidelines (Liquid Glass, modo claro/oscuro y barras flotantes adaptativas)**.

## Requisitos Previos
* **MongoDB** escuchando en `mongodb://localhost:27019`
* **Go** `1.24+`
* **Node.js** `20+` y `npm`

## Cómo iniciar el proyecto

### 1. Backend (API REST + Seed Automático)
```powershell
cd backend
go run main.go
```
Al iniciar, el servidor levantará en `http://localhost:8080` y verificará de forma **idempotente** (sin alterar ni borrar tus documentos previos) que existan datos de demostración realistas para explorar todos los gráficos.

### 2. Frontend (Apple Liquid Glass SPA)
En otra terminal:
```powershell
cd frontend
npm run dev
```
Abrí `http://localhost:5173` en tu navegador.

## Accesos Demo Rápidos (1 clic en `/login`)
* **Cliente Demo (Mobile-First):** `mateo@gymmy.app` / `Gymmy1234`
* **Admin Demo (PC Studio):** `admin@gymmy.app` / `Gymmy1234`
