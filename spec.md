================================================================================
SPEC TÉCNICA — API "GestPyme": Gestión de Inventario para Pequeños Comercios
================================================================================
Versión:    1.0.0
Fecha:      2026-05-04
Autor:      Equipo Backend--------------------------------------
Stack:      Go 1.22+ · MongoDB 7 · Swagger/OpenAPI 3.0 · OpenTelemetry · Coverage ≥80%

--------------------------------------------------------------------------------
1. PROBLEMÁTICA
------------------------------------------
Las pequeñas y medianas empresas (PyMEs) del rubro retail en Latinoamérica
gestionan su inventario mediante planillas Excel descentralizadas, cuadernos
físicos o sistemas legacy de escritorio sin sincronización. Esto provoca:

  - Pérdida de stock por falta de trazabilidad en tiempo real.
  - Quiebres de stock invisibles hasta que el cliente reclama.
  - Imposibilidad de operar multi-sucursal de forma coherente.
  - Cero observabilidad: nadie sabe qué producto se mueve más, ni cuándo.
  - Reportes manuales que toman días en consolidarse.
  - Errores humanos en la digitación de SKU, precios y movimientos.

Se necesita una plataforma centralizada, accesible vía HTTP, multi-tenant,
auditable y con métricas que permita a una PyME operar su inventario desde
cualquier dispositivo sin instalación local.

--------------------------------------------------------------------------------
2. SOLUCIÓN PROPUESTA
--------------------------------------------------------------------------------
Construir una API REST en Go que exponga los siguientes dominios:

  - Productos (CRUD, búsqueda por SKU/nombre/categoría).
  - Stock (entradas, salidas, ajustes, transferencias entre sucursales).
  - Sucursales (alta/baja, configuración).
  - Movimientos (historial inmutable tipo ledger).
  - Reportes (productos top, quiebres, valorización de inventario).
  - Auth (JWT, roles: admin, operador, lectura).

Persistencia en MongoDB (justificación obligatoria del stack):

  - Esquema flexible: cada PyME puede agregar atributos custom al producto
    (talla, color, vencimiento, lote) sin migraciones rígidas.
  - Documentos embebidos para movimientos recientes en cada producto.
  - Agregaciones potentes ($group, $lookup) para reportes en tiempo real.
  - Índices compuestos sobre {tenant_id, sku} y {tenant_id, fecha}.
  - Replica Set para alta disponibilidad.
  - TTL indexes sobre tokens y sesiones temporales.

Observabilidad con OpenTelemetry:

  - Traces distribuidos (otelhttp middleware en cada handler).
  - Métricas RED (Rate, Errors, Duration) por endpoint.
  - Logs estructurados correlacionados por trace_id.
  - Exportador OTLP hacia Jaeger / Grafana Tempo / Prometheus.
  - Instrumentación del driver oficial de MongoDB (otelmongo).

Documentación con Swagger/OpenAPI 3.0:

  - Anotaciones en código mediante swaggo/swag.
  - UI servida en /swagger/index.html.
  - Contrato OpenAPI exportable a /openapi.json.
  - Ejemplos de request/response en cada endpoint.
  - Esquemas de seguridad (Bearer JWT) declarados.

Calidad — Coverage ≥ 80%:

  - go test ./... -coverprofile=coverage.out
  - go tool cover -func=coverage.out  → exigir ≥ 80% global.
  - Tests unitarios (handlers, services, repos con mock de mongo).
  - Tests de integración con testcontainers-go + MongoDB real.
  - CI bloquea merge si coverage baja del umbral.

--------------------------------------------------------------------------------
3. MOSCOW — Priorización de funcionalidades
--------------------------------------------------------------------------------

[MUST HAVE] — Imprescindible para v1.0
  M1. CRUD de Productos (POST/GET/PUT/DELETE /api/v1/products).
  M2. CRUD de Sucursales.
  M3. Registro de movimientos de stock (entrada, salida, ajuste).
  M4. Consulta de stock actual por producto y sucursal.
  M5. Autenticación JWT + middleware de autorización por rol.
  M6. Multi-tenancy via header X-Tenant-ID + filtro automático en queries.
  M7. Persistencia en MongoDB con índices definidos.
  M8. Documentación Swagger completa de todos los endpoints anteriores.
  M9. Tracing OpenTelemetry en todos los handlers.
  M10. Coverage ≥ 80% verificado en CI.
  M11. Healthcheck /healthz y /readyz.

[SHOULD HAVE] — Importante, pero no bloquea v1.0
  S1. Transferencias de stock entre sucursales (con transacción Mongo).
  S2. Reporte de productos con stock bajo umbral mínimo.
  S3. Reporte de valorización de inventario (qty * costo).
  S4. Búsqueda full-text sobre nombre/descripción de productos.
  S5. Métricas Prometheus expuestas en /metrics.
  S6. Rate limiting por tenant.
  S7. Paginación cursor-based en listados.

[COULD HAVE] — Deseable si hay tiempo
  C1. Carga masiva de productos vía CSV.
  C2. Webhooks salientes ante eventos (stock_low, product_created).
  C3. Auditoría de cambios (quién modificó qué y cuándo).
  C4. Soft-delete con restauración.
  C5. Exportación de reportes a Excel/PDF.
  C6. Cache Redis sobre lecturas frecuentes.

[WON'T HAVE] — Fuera de alcance v1.0
  W1. Frontend web/mobile (solo API).
  W2. Integración con SII/facturación electrónica.
  W3. Módulo contable.
  W4. Pasarela de pagos.
  W5. App offline-first con sincronización.
  W6. Machine learning para predicción de demanda.

--------------------------------------------------------------------------------
4. STACK TÉCNICO DETALLADO
--------------------------------------------------------------------------------
  Lenguaje:        Go 1.22+
  HTTP Router:     chi (github.com/go-chi/chi/v5)
  MongoDB Driver:  go.mongodb.org/mongo-driver
  JWT:             github.com/golang-jwt/jwt/v5
  Validación:      github.com/go-playground/validator/v10
  Swagger:         github.com/swaggo/swag + swaggo/http-swagger
  OpenTelemetry:   go.opentelemetry.io/otel (otlp, otelhttp, otelmongo)
  Logging:         log/slog (stdlib)
  Config:          github.com/spf13/viper
  Testing:         stdlib + testify + testcontainers-go
  Build:           Makefile + Dockerfile multi-stage

--------------------------------------------------------------------------------
5. ESTRUCTURA DE PROYECTO PROPUESTA
--------------------------------------------------------------------------------
  gestpyme/
    cmd/api/main.go
    internal/
      config/
      handlers/
      middleware/        (auth, tenant, otel, recover)
      models/
      repositories/      (mongo)
      services/
      observability/     (tracer, meter)
    api/
      openapi.yaml
      docs/              (generado por swag)
    test/
      integration/
    Makefile
    Dockerfile
    docker-compose.yml   (mongo + jaeger)
    go.mod

--------------------------------------------------------------------------------
6. CRITERIOS DE ACEPTACIÓN
--------------------------------------------------------------------------------
  [✓] Todos los MUST implementados y testeados.
  [✓] go test ./... -cover reporta ≥ 80%.
  [✓] /swagger/index.html responde 200 con la UI completa.
  [✓] Cada request genera un trace visible en Jaeger.
  [✓] docker-compose up levanta el sistema completo en <30s.
  [✓] README documenta cómo correr, testear y desplegar.

================================================================================
FIN DE LA SPEC
================================================================================
