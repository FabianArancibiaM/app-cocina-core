# Platillo — Planning & Architecture

Red social de platillos con foco en filtros inteligentes por ingredientes.

---

## Idea central

Una red social donde cocineros caseros comparten platos. El diferenciador clave no es la parte social sino **el ingrediente como protagonista**: el usuario ingresa lo que tiene en casa y la app le muestra qué puede cocinar.

---

## Stack tecnológico

| Capa | Tecnología |
|------|-----------|
| Mobile | React Native (iOS + Android) |
| Backend | Go con Gin |
| Base de datos | PostgreSQL (Supabase en desarrollo) |
| Imágenes | Cloudinary |
| IA / Auto-tagging | Anthropic Claude API |
| Infra | Railway o Render (tier gratuito al inicio) |

---

## Pantallas principales (5 tabs)

1. **Feed** — estilo Instagram, stories arriba con perfiles seguidos, cards con foto, tags y puntuación
2. **Búsqueda** — buscador + filtros (vegano, sin gluten, rápido) + sección "¿Qué tengo en casa?" con ingredientes
3. **Crear** — subir foto, nombre, ingredientes, preparación. Claude asigna tags automáticamente
4. **Guardados** — platos guardados por el usuario
5. **Perfil** — stats (platos, seguidores, siguiendo), grilla de platos propios

---

## Modelo de datos

### USUARIO
```
id (uuid PK), nombre, email, avatar_url, bio, created_at
```

### PLATO
```
id (uuid PK), usuario_id (FK), nombre, descripcion, foto_url, tiempo_minutos, pasos, created_at
```

### INGREDIENTE
```
id (uuid PK), nombre, unidad
```

### PLATO_INGREDIENTE (tabla intermedia)
```
plato_id (FK), ingrediente_id (FK), cantidad
```

### TAG
```
id (uuid PK), nombre, categoria
```

### PLATO_TAG (tabla intermedia)
```
plato_id (FK), tag_id (FK)
```

### PUNTUACION
```
id (uuid PK), plato_id (FK), usuario_id (FK), sabor (int), facilidad (int), costo (int), tiempo (int)
```

### COMENTARIO
```
id (uuid PK), plato_id (FK), usuario_id (FK), texto, created_at
```

### SEGUIMIENTO
```
seguidor_id (FK → USUARIO), seguido_id (FK → USUARIO), created_at
```

### GUARDADO
```
usuario_id (FK), plato_id (FK), created_at
```

---

## Endpoints API REST

### Auth
```
POST   /auth/register         — Crear cuenta
POST   /auth/login            — Login, retorna JWT
POST   /auth/refresh          — Renovar token
```

### Usuarios
```
GET    /usuarios/:id          — Perfil público
PUT    /usuarios/me           — Editar perfil propio [auth]
POST   /usuarios/:id/seguir   — Seguir / dejar de seguir [auth]
GET    /usuarios/:id/seguidores
GET    /usuarios/:id/siguiendo
```

### Platos
```
GET    /platos                — Feed general
GET    /platos/feed           — Feed personalizado (seguidos) [auth]
GET    /platos/buscar         — Buscar por nombre, tags, ingredientes
                                ?ingredientes=huevo,tomate&tags=vegano
GET    /platos/:id            — Detalle de un plato
POST   /platos                — Crear plato (llama Claude para auto-tagging) [auth]
PUT    /platos/:id            — Editar plato propio [auth]
DELETE /platos/:id            — Eliminar plato propio [auth]
POST   /platos/:id/guardar    — Guardar / quitar de guardados [auth]
```

### Puntuaciones y comentarios
```
POST   /platos/:id/puntuar         — Dar puntuación (sabor, facilidad, costo, tiempo) [auth]
GET    /platos/:id/comentarios     — Ver comentarios
POST   /platos/:id/comentarios     — Agregar comentario [auth]
DELETE /comentarios/:id            — Eliminar comentario propio [auth]
```

### Ingredientes y tags
```
GET    /ingredientes               — Listado para autocomplete
GET    /ingredientes/:id/platos    — Platos que usan este ingrediente
GET    /tags                       — Tags disponibles
```

---

## Estructura de carpetas (Go)

```
platillo/
├── cmd/
│   └── main.go
├── internal/
│   ├── handler/
│   │   ├── auth.go
│   │   ├── plato.go
│   │   ├── usuario.go
│   │   ├── comentario.go
│   │   └── ingrediente.go
│   ├── service/
│   │   ├── auth.go
│   │   ├── plato.go
│   │   ├── usuario.go
│   │   └── claude.go          ← auto-tagging con IA
│   ├── repository/
│   │   ├── plato.go
│   │   ├── usuario.go
│   │   ├── comentario.go
│   │   └── ingrediente.go
│   ├── model/
│   │   ├── plato.go
│   │   ├── usuario.go
│   │   └── comentario.go
│   ├── middleware/
│   │   └── auth.go            ← JWT middleware
│   └── config/
│       └── config.go
├── migrations/
│   ├── 001_create_usuarios.sql
│   ├── 002_create_platos.sql
│   └── 003_create_relaciones.sql
├── .env                       ← nunca commitear
├── .env.example
├── go.mod
└── go.sum
```

---

## Patrón de arquitectura

```
Request → Handler → Service → Repository → PostgreSQL
                 ↘
              Claude API (solo en POST /platos)
```

- **Handler** — recibe el request HTTP, valida inputs, responde
- **Service** — lógica de negocio, orquesta llamadas
- **Repository** — queries a la base de datos, solo SQL

---

## Seguridad implementada

| Nivel | Medida |
|-------|--------|
| CRÍTICO | Queries parametrizadas — nunca concatenar strings en SQL |
| CRÍTICO | Passwords con bcrypt (cost ≥ 12) |
| CRÍTICO | JWT con expiración corta (access 15min + refresh 7 días) |
| CRÍTICO | Validación estricta de inputs con go-playground/validator |
| CRÍTICO | Verificar ownership antes de editar/eliminar recursos |
| ALTO | Rate limiting en auth (5 intentos / 15 min por IP) |
| ALTO | Sanitización de texto libre con bluemonday (anti-XSS) |
| ALTO | Límite de body a 10MB |
| ALTO | Validar magic bytes en imágenes subidas |
| ALTO | Usuario PostgreSQL con mínimo privilegio (sin DROP/ALTER) |
| MEDIO | CORS configurado solo para orígenes permitidos |
| MEDIO | Security headers en todas las respuestas |
| MEDIO | Rate limiting global (100 req/min por IP) |
| BASE | HTTPS obligatorio en producción |
| CONFIG | Secrets solo en variables de entorno, nunca en código |

---

## Variables de entorno (.env.example)

```env
# Server
PORT=8080
ENV=development

# Base de datos
DB_URL=postgres://usuario:password@localhost:5432/platillo?sslmode=disable

# JWT
JWT_SECRET=cambiar_por_secret_fuerte
JWT_ACCESS_EXPIRY=15m
JWT_REFRESH_EXPIRY=168h

# Anthropic
ANTHROPIC_API_KEY=sk-ant-...

# Cloudinary
CLOUDINARY_URL=cloudinary://api_key:api_secret@cloud_name
```

---

## Dependencias Go

```bash
go get github.com/gin-gonic/gin
go get github.com/lib/pq
go get github.com/golang-jwt/jwt/v5
go get github.com/joho/godotenv
go get golang.org/x/crypto/bcrypt
go get github.com/microcosm-cc/bluemonday
go get github.com/ulule/limiter/v3
go get github.com/go-playground/validator/v10
```

---

## Metodología

Trabajo ágil e iterativo. Se avanza por features, se mejora sobre lo que funciona.