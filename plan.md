# Plan de Proyecto — GestPyme API

> Plan de ejecución basado en `spec.md` (v1.0.0). Contempla **MVP del informe** y una segunda **fase de levantamiento y testing**. La conexión a MongoDB y la colección operativa se resuelven exclusivamente desde las variables de entorno del archivo `.env`:
>
> - `DATABASE_URL` — URI de conexión MongoDB Atlas.
> - `COLECCION` — Nombre de la colección base (valor actual: `colecciontest0`).

---

## 0. Principios rectores

- **Configuración por entorno**: ningún valor sensible o de infraestructura va hardcodeado. El loader de config (viper) leerá `DATABASE_URL` y `COLECCION` desde `.env` / variables de entorno del SO.
- **Entrega incremental**: primero un MVP funcional demostrable, luego endurecimiento (tests, observabilidad, cobertura ≥80%).
- **Trazabilidad**: cada commit referencia un ítem de MoSCoW (M1, M2, …).
- **Documentación viva**: Swagger se actualiza junto con el handler en el mismo PR.

---

## 1. FASE 1 — MVP del Informe

> Objetivo: entregar una API mínima ejecutable que demuestre el dominio principal (productos + stock) usando `DATABASE_URL` y `COLECCION`, con Swagger navegable y healthchecks. Cubre los MUST críticos para el informe.

### 1.1 Alcance MVP

Incluye los siguientes ítems del MoSCoW:

| ID  | Funcionalidad                                          | Estado MVP |
| --- | ------------------------------------------------------ | ---------- |
| M1  | CRUD Productos (`/api/v1/products`)                    | ✅          |
| M3  | Registro de movimientos de stock (entrada/salida)      | ✅          |
| M4  | Consulta de stock actual por producto                  | ✅          |
| M7  | Persistencia MongoDB con índices básicos               | ✅          |
| M8  | Documentación Swagger de los endpoints anteriores      | ✅          |
| M11 | Healthchecks `/healthz` y `/readyz`                    | ✅          |
| M2  | CRUD Sucursales                                        | ⏳ stub     |
| M5  | Auth JWT                                               | ⏳ diferido |
| M6  | Multi-tenancy header                                   | ⏳ diferido |
| M9  | OpenTelemetry                                          | ⏳ Fase 2   |
| M10 | Coverage ≥ 80%                                         | ⏳ Fase 2   |

### 1.2 Hitos MVP

#### H1 — Bootstrap del proyecto
- Inicializar `go mod init gestpyme`.
- Estructura de carpetas según §5 de la spec.
- Makefile con targets: `run`, `build`, `test`, `swag`, `docker`.
- `Dockerfile` multi-stage + `docker-compose.yml` (solo servicio API; Mongo es Atlas remoto vía `DATABASE_URL`).

#### H2 — Configuración por entorno
- `internal/config/config.go` con viper:
  ```go
  type Config struct {
      DatabaseURL string `mapstructure:"DATABASE_URL"`
      Coleccion   string `mapstructure:"COLECCION"`
      Port        string `mapstructure:"PORT"`
  }
  ```
- Carga automática desde `.env` (dev) y env vars (prod).
- Validación al arranque: si `DATABASE_URL` o `COLECCION` están vacíos → fail-fast.

#### H3 — Capa de persistencia Mongo
- `internal/repositories/mongo_client.go`: cliente único con `mongo.Connect(ctx, options.Client().ApplyURI(cfg.DatabaseURL))`.
- Repositorio `ProductRepository` que opera sobre `db.Collection(cfg.Coleccion)`.
- Índices al arranque: `{sku: 1}` único, `{nombre: "text"}`.

#### H4 — Dominio Productos (M1)
- Modelo `Product{ID, SKU, Nombre, Categoria, Precio, Stock, CreatedAt, UpdatedAt}`.
- Handlers chi:
  - `POST   /api/v1/products`
  - `GET    /api/v1/products`
  - `GET    /api/v1/products/{id}`
  - `PUT    /api/v1/products/{id}`
  - `DELETE /api/v1/products/{id}`
- Validación con `validator/v10`.

#### H5 — Movimientos de stock (M3, M4)
- Endpoint `POST /api/v1/stock/movements` con `{producto_id, tipo: entrada|salida|ajuste, cantidad}`.
- Recalcula `stock` del producto en la misma operación.
- `GET /api/v1/stock/{producto_id}` devuelve stock actual.

#### H6 — Healthchecks (M11)
- `/healthz` → 200 siempre (liveness).
- `/readyz` → ping a MongoDB; 503 si falla.

#### H7 — Swagger (M8)
- Anotaciones `@Summary`, `@Param`, `@Success` en cada handler.
- `make swag` regenera `api/docs/`.
- UI en `/swagger/index.html`.

#### H8 — Smoke test manual
- Colección Postman / archivo `.http` con flujo: crear producto → registrar entrada → consultar stock.
- README con instrucciones de arranque (`cp .env.example .env`, `make run`).

### 1.3 Criterios de cierre Fase 1
- [ ] `make run` levanta la API y conecta a Atlas usando `DATABASE_URL`.
- [ ] Operaciones CRUD escriben/leen en la colección indicada por `COLECCION`.
- [ ] Swagger UI accesible y refleja los endpoints implementados.
- [ ] `/readyz` retorna 200 con Mongo conectado.
- [ ] Demo end-to-end: alta de producto → movimiento → consulta de stock.

---

## 2. FASE 2 — Levantamiento y Testing

> Objetivo: endurecer el MVP, completar los MUST restantes, alcanzar **coverage ≥ 80%** y dejar la observabilidad operativa para entrar a v1.0.

### 2.1 Levantamiento funcional

#### L1 — Auth & Multi-tenancy (M5, M6)
- Middleware JWT (`golang-jwt/jwt/v5`): valida `Authorization: Bearer …`.
- Roles: `admin`, `operador`, `lectura`. Decorador por endpoint.
- Middleware `tenant`: lee `X-Tenant-ID` y lo inyecta en context; los repos lo agregan automáticamente como filtro `{tenant_id: ...}` en toda query a `COLECCION`.
- Índice compuesto `{tenant_id: 1, sku: 1}` único.

#### L2 — Sucursales completas (M2)
- CRUD `/api/v1/branches`.
- Stock pasa a ser por `{producto_id, sucursal_id}`.

#### L3 — Observabilidad (M9)
- `internal/observability/tracer.go`: provider OTLP.
- Middleware `otelhttp` en el router chi.
- Instrumentación `otelmongo` en el cliente.
- Logs `slog` con `trace_id` correlacionado.
- `docker-compose.yml` agrega Jaeger (UI :16686) para verificación local.

#### L4 — Should-haves prioritarios
- S2: `/api/v1/reports/low-stock?threshold=N`.
- S5: `/metrics` Prometheus.
- S7: paginación cursor-based en `GET /products`.

### 2.2 Estrategia de Testing

#### T1 — Tests unitarios
- `services/` y `handlers/` con mocks del repo (interface + testify/mock).
- Cobertura objetivo por paquete: ≥ 80%.

#### T2 — Tests de integración
- `testcontainers-go` levanta un MongoDB efímero.
- **Importante**: en CI los tests usan el contenedor; en pruebas locales opcionales contra Atlas se reutilizan `DATABASE_URL` y `COLECCION` (con sufijo `_test` para evitar contaminar datos productivos).
- Suite cubre: ciclo CRUD completo, movimiento de stock, multi-tenancy (dos tenants no se ven entre sí), índices únicos.

#### T3 — Tests de contrato (Swagger)
- Validar que el `openapi.json` generado parsea contra el spec real (`kin-openapi`).
- Smoke test: arrancar API, hacer request a cada endpoint documentado, verificar status esperado.

#### T4 — Cobertura y CI (M10)
- Pipeline (GitHub Actions / GitLab CI):
  1. `go vet ./...`
  2. `go test ./... -race -coverprofile=coverage.out`
  3. `go tool cover -func=coverage.out | awk '/total/ {exit ($3+0 < 80)}'` → falla si <80%.
  4. `make swag` y verifica que no hay diff (docs sincronizadas).
- Badge de coverage en README.

#### T5 — Pruebas de carga (opcional)
- `k6` o `vegeta` contra `POST /products` y `POST /stock/movements`.
- Línea base de latencia p95 documentada.

### 2.3 Criterios de cierre Fase 2 / v1.0
- [ ] Todos los MUST (M1–M11) implementados.
- [ ] `go test ./... -cover` ≥ 80% global, verificado en CI.
- [ ] `/swagger/index.html` documenta el 100% de los endpoints.
- [ ] Cada request produce un trace visible en Jaeger.
- [ ] `docker-compose up` levanta API + Jaeger en <30s (Mongo sigue siendo Atlas vía `DATABASE_URL`).
- [ ] README final con: arranque, testing, despliegue, troubleshooting.

---

## 3. Cronograma sugerido

| Semana | Fase | Entregables                                    |
| ------ | ---- | ---------------------------------------------- |
| 1      | 1    | H1–H3 (bootstrap, config, Mongo client)        |
| 2      | 1    | H4–H6 (productos, stock, healthchecks)         |
| 3      | 1    | H7–H8 (Swagger, demo MVP) → **entrega informe** |
| 4      | 2    | L1–L2 (auth, multi-tenancy, sucursales)        |
| 5      | 2    | L3–L4 (OTel, reportes, métricas)               |
| 6      | 2    | T1–T4 (testing, coverage, CI) → **v1.0**       |

---

## 4. Riesgos y mitigaciones

| Riesgo                                              | Mitigación                                                            |
| --------------------------------------------------- | --------------------------------------------------------------------- |
| Credenciales `DATABASE_URL` expuestas en el repo    | `.env` en `.gitignore`; commitear solo `.env.example` con placeholders |
| Una sola `COLECCION` mezcla productos y movimientos | En Fase 2 separar en `${COLECCION}_products`, `${COLECCION}_movements` |
| Coverage <80% al final                              | TDD desde Fase 2; revisar coverage en cada PR                          |
| Latencia Atlas en tests locales                     | Usar testcontainers para CI/test rápido                                |
| Cambio de schema sin migraciones                    | Versionar el modelo (`schema_version` field) desde el inicio           |

---

## 5. Anexos

### 5.1 `.env.example` propuesto
```env
DATABASE_URL=mongodb+srv://USER:PASS@cluster.mongodb.net/?appName=App
COLECCION=colecciontest0
PORT=8080
```

### 5.2 Variables consumidas por el código
- `cfg.DatabaseURL` → `mongo.Connect(...)`.
- `cfg.Coleccion`   → `client.Database("gestpyme").Collection(cfg.Coleccion)`.

Ningún otro punto del código debe leer estos valores directamente; siempre vía `internal/config`.
