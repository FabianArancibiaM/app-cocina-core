# Comandos del proyecto

## PostgreSQL

| Acción | Mac (Homebrew) | Linux |
|--------|---------------|-------|
| Iniciar | `brew services start postgresql@16` | `sudo systemctl start postgresql` |
| Detener | `brew services stop postgresql@16` | `sudo systemctl stop postgresql` |
| Estado | `brew services info postgresql@16` | `sudo systemctl status postgresql` |
| Consola | `psql -U thefunkopop` | `sudo -u thefunkopop psql` |

> Reemplazá `postgresql@16` por la versión que tengas instalada (ej: `postgresql@14`).

---

## Crear base de datos (correr una sola vez)

```bash
psql -U thefunkopop -c "CREATE DATABASE platillo;"
```

## Migraciones (correr una sola vez)

```bash
cd app-cocina-core/Back
psql -U thefunkopop -d platillo -f migrations/001_create_usuarios.sql
psql -U thefunkopop -d platillo -f migrations/002_create_platos.sql
psql -U thefunkopop -d platillo -f migrations/003_create_relaciones.sql
```

---

## Backend (Go)

```bash
cd app-cocina-core/Back

# Primera vez
cp .env.example .env     # completar las variables
go mod tidy

# Iniciar
go run ./cmd/main.go

# Detener
Ctrl + C
```

El servidor corre en `http://localhost:8080` por defecto.

---

## Simulador iOS (Mac)

```bash
# Abrir el simulador directamente
open -a Simulator

# Aceptar licencia de Xcode (solo la primera vez)
sudo xcodebuild -license accept
```

> Requiere Xcode instalado desde la App Store.

---

## Frontend (Expo / React Native)

```bash
cd app-cocina-core/Front

# Primera vez
npm install

# Iniciar (menú interactivo en terminal)
npx expo start

# Desde el menú de Expo, presionás:
#   i  →  abre en simulador iOS
#   a  →  abre en emulador Android
#   w  →  abre en navegador web

# O directamente con flag:
npx expo start --ios
npx expo start --android

# Detener
Ctrl + C
```

> Requiere Node 20 LTS. Si usás `nvm`: `nvm use 20`.
> Si aparece error `EMFILE: too many open files`, instalá Watchman: `brew install watchman`.
