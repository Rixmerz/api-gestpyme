package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	mw "gestpyme/internal/middleware"
	"gestpyme/internal/models"
	"gestpyme/internal/repositories"

	"github.com/go-chi/chi/v5"
	"github.com/golang-jwt/jwt/v5"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Handler struct {
	Repo *repositories.Repo
}

func New(r *repositories.Repo) *Handler { return &Handler{Repo: r} }

// ---------- helpers ----------

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func parseID(w http.ResponseWriter, r *http.Request, name string) (primitive.ObjectID, bool) {
	id, err := primitive.ObjectIDFromHex(chi.URLParam(r, name))
	if err != nil {
		writeErr(w, http.StatusBadRequest, name+" inválido")
		return primitive.NilObjectID, false
	}
	return id, true
}

// ---------- auth ----------

type loginInput struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Tenant   string `json:"tenant"`
}

// Demo: usuarios hardcoded para el MVP. En producción, reemplazar por tabla users.
var demoUsers = map[string]struct {
	Pass string
	Role string
}{
	"admin":    {"admin123", "admin"},
	"operador": {"oper123", "operador"},
	"lectura":  {"read123", "lectura"},
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var in loginInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeErr(w, 400, "json inválido")
		return
	}
	u, ok := demoUsers[in.Username]
	if !ok || u.Pass != in.Password {
		writeErr(w, 401, "credenciales inválidas")
		return
	}
	tenant := in.Tenant
	if tenant == "" {
		tenant = "demo"
	}
	claims := mw.Claims{
		Tenant: tenant,
		Role:   u.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   in.Username,
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := tok.SignedString(mw.Secret())
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, map[string]any{
		"token":      signed,
		"tenant":     tenant,
		"role":       u.Role,
		"expires_in": 86400,
	})
}

// ---------- health ----------

func (h *Handler) Healthz(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, map[string]string{"status": "ok"})
}

func (h *Handler) Readyz(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := contextWithTimeout(r, 3*time.Second)
	defer cancel()
	if err := h.Repo.Ping(ctx); err != nil {
		writeErr(w, 503, "mongo no disponible: "+err.Error())
		return
	}
	writeJSON(w, 200, map[string]string{"status": "ready"})
}

// ---------- products ----------

type productInput struct {
	SKU       string  `json:"sku"`
	Nombre    string  `json:"nombre"`
	Categoria string  `json:"categoria"`
	Precio    float64 `json:"precio"`
	Costo     float64 `json:"costo"`
	Stock     int     `json:"stock"`
	StockMin  int     `json:"stock_min"`
}

func (p productInput) validate() error {
	if strings.TrimSpace(p.SKU) == "" {
		return errors.New("sku es requerido")
	}
	if strings.TrimSpace(p.Nombre) == "" {
		return errors.New("nombre es requerido")
	}
	if p.Precio < 0 {
		return errors.New("precio no puede ser negativo")
	}
	if p.Stock < 0 {
		return errors.New("stock no puede ser negativo")
	}
	return nil
}

func (h *Handler) CreateProduct(w http.ResponseWriter, r *http.Request) {
	var in productInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeErr(w, 400, "json inválido")
		return
	}
	if err := in.validate(); err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	p := &models.Product{
		SKU: in.SKU, Nombre: in.Nombre, Categoria: in.Categoria,
		Precio: in.Precio, Costo: in.Costo, Stock: in.Stock, StockMin: in.StockMin,
	}
	if err := h.Repo.CreateProduct(r.Context(), mw.TenantFrom(r.Context()), p); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 201, p)
}

func (h *Handler) ListProducts(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")
	out, err := h.Repo.ListProducts(r.Context(), mw.TenantFrom(r.Context()), q)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, out)
}

func (h *Handler) GetProduct(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r, "id")
	if !ok {
		return
	}
	p, err := h.Repo.GetProduct(r.Context(), mw.TenantFrom(r.Context()), id)
	if errors.Is(err, repositories.ErrNotFound) {
		writeErr(w, 404, "producto no encontrado")
		return
	}
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, p)
}

func (h *Handler) UpdateProduct(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r, "id")
	if !ok {
		return
	}
	var in map[string]any
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeErr(w, 400, "json inválido")
		return
	}
	allowed := map[string]bool{"sku": true, "nombre": true, "categoria": true, "precio": true, "costo": true, "stock": true, "stock_min": true}
	update := bson.M{}
	for k, v := range in {
		if allowed[k] {
			update[k] = v
		}
	}
	if len(update) == 0 {
		writeErr(w, 400, "sin campos válidos para actualizar")
		return
	}
	p, err := h.Repo.UpdateProduct(r.Context(), mw.TenantFrom(r.Context()), id, update)
	if errors.Is(err, repositories.ErrNotFound) {
		writeErr(w, 404, "producto no encontrado")
		return
	}
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, p)
}

func (h *Handler) DeleteProduct(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r, "id")
	if !ok {
		return
	}
	if err := h.Repo.DeleteProduct(r.Context(), mw.TenantFrom(r.Context()), id); err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			writeErr(w, 404, "producto no encontrado")
			return
		}
		writeErr(w, 500, err.Error())
		return
	}
	w.WriteHeader(204)
}

// ---------- stock movements ----------

type movementInput struct {
	ProductoID string `json:"producto_id"`
	SucursalID string `json:"sucursal_id"`
	Tipo       string `json:"tipo"`
	Cantidad   int    `json:"cantidad"`
	Motivo     string `json:"motivo"`
}

func (h *Handler) CreateMovement(w http.ResponseWriter, r *http.Request) {
	var in movementInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeErr(w, 400, "json inválido")
		return
	}
	pid, err := primitive.ObjectIDFromHex(in.ProductoID)
	if err != nil {
		writeErr(w, 400, "producto_id inválido")
		return
	}
	if in.Cantidad == 0 {
		writeErr(w, 400, "cantidad no puede ser 0")
		return
	}
	delta := 0
	switch in.Tipo {
	case "entrada":
		if in.Cantidad < 0 {
			writeErr(w, 400, "entrada requiere cantidad > 0")
			return
		}
		delta = in.Cantidad
	case "salida":
		if in.Cantidad < 0 {
			writeErr(w, 400, "salida requiere cantidad > 0")
			return
		}
		delta = -in.Cantidad
	case "ajuste":
		delta = in.Cantidad
	default:
		writeErr(w, 400, "tipo debe ser entrada|salida|ajuste")
		return
	}
	m := &models.StockMovement{
		ProductoID: pid, SucursalID: in.SucursalID, Tipo: in.Tipo,
		Cantidad: in.Cantidad, Motivo: in.Motivo, Usuario: mw.UserFrom(r.Context()),
	}
	p, err := h.Repo.CreateMovement(r.Context(), mw.TenantFrom(r.Context()), m, delta)
	if errors.Is(err, repositories.ErrNotFound) {
		writeErr(w, 404, "producto no encontrado")
		return
	}
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 201, map[string]any{"movement": m, "product": p})
}

func (h *Handler) GetStock(w http.ResponseWriter, r *http.Request) {
	id, err := primitive.ObjectIDFromHex(chi.URLParam(r, "producto_id"))
	if err != nil {
		writeErr(w, 400, "producto_id inválido")
		return
	}
	tenant := mw.TenantFrom(r.Context())
	p, err := h.Repo.GetProduct(r.Context(), tenant, id)
	if errors.Is(err, repositories.ErrNotFound) {
		writeErr(w, 404, "producto no encontrado")
		return
	}
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	movs, _ := h.Repo.ListMovements(r.Context(), tenant, id)
	writeJSON(w, 200, map[string]any{
		"producto_id": p.ID,
		"sku":         p.SKU,
		"nombre":      p.Nombre,
		"stock":       p.Stock,
		"movimientos": movs,
	})
}

// ---------- branches ----------

type branchInput struct {
	Codigo    string `json:"codigo"`
	Nombre    string `json:"nombre"`
	Direccion string `json:"direccion"`
	Activa    *bool  `json:"activa"`
}

func (h *Handler) CreateBranch(w http.ResponseWriter, r *http.Request) {
	var in branchInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeErr(w, 400, "json inválido")
		return
	}
	if strings.TrimSpace(in.Codigo) == "" || strings.TrimSpace(in.Nombre) == "" {
		writeErr(w, 400, "codigo y nombre son requeridos")
		return
	}
	activa := true
	if in.Activa != nil {
		activa = *in.Activa
	}
	b := &models.Branch{Codigo: in.Codigo, Nombre: in.Nombre, Direccion: in.Direccion, Activa: activa}
	if err := h.Repo.CreateBranch(r.Context(), mw.TenantFrom(r.Context()), b); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 201, b)
}

func (h *Handler) ListBranches(w http.ResponseWriter, r *http.Request) {
	out, err := h.Repo.ListBranches(r.Context(), mw.TenantFrom(r.Context()))
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, out)
}

func (h *Handler) GetBranch(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r, "id")
	if !ok {
		return
	}
	b, err := h.Repo.GetBranch(r.Context(), mw.TenantFrom(r.Context()), id)
	if errors.Is(err, repositories.ErrNotFound) {
		writeErr(w, 404, "sucursal no encontrada")
		return
	}
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, b)
}

func (h *Handler) UpdateBranch(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r, "id")
	if !ok {
		return
	}
	var in map[string]any
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeErr(w, 400, "json inválido")
		return
	}
	allowed := map[string]bool{"codigo": true, "nombre": true, "direccion": true, "activa": true}
	upd := bson.M{}
	for k, v := range in {
		if allowed[k] {
			upd[k] = v
		}
	}
	if len(upd) == 0 {
		writeErr(w, 400, "sin campos válidos")
		return
	}
	b, err := h.Repo.UpdateBranch(r.Context(), mw.TenantFrom(r.Context()), id, upd)
	if errors.Is(err, repositories.ErrNotFound) {
		writeErr(w, 404, "sucursal no encontrada")
		return
	}
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, b)
}

func (h *Handler) DeleteBranch(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r, "id")
	if !ok {
		return
	}
	if err := h.Repo.DeleteBranch(r.Context(), mw.TenantFrom(r.Context()), id); err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			writeErr(w, 404, "sucursal no encontrada")
			return
		}
		writeErr(w, 500, err.Error())
		return
	}
	w.WriteHeader(204)
}

// ---------- reports ----------

func (h *Handler) ReportLowStock(w http.ResponseWriter, r *http.Request) {
	thr := 5
	if v := r.URL.Query().Get("threshold"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			thr = n
		}
	}
	out, err := h.Repo.LowStock(r.Context(), mw.TenantFrom(r.Context()), thr)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, out)
}

func (h *Handler) ReportValorizacion(w http.ResponseWriter, r *http.Request) {
	v, err := h.Repo.Valorizacion(r.Context(), mw.TenantFrom(r.Context()))
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, v)
}
