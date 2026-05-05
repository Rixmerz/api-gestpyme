package repositories

import (
	"context"
	"errors"
	"time"

	"gestpyme/internal/models"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var ErrNotFound = errors.New("recurso no encontrado")

type Repo struct {
	products  *mongo.Collection
	movements *mongo.Collection
	branches  *mongo.Collection
}

func NewRepo(db *mongo.Database, coleccion string) (*Repo, error) {
	r := &Repo{
		products:  db.Collection(coleccion),
		movements: db.Collection(coleccion + "_movements"),
		branches:  db.Collection(coleccion + "_branches"),
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if _, err := r.products.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "tenant_id", Value: 1}, {Key: "sku", Value: 1}},
		Options: options.Index().SetUnique(true),
	}); err != nil {
		return nil, err
	}
	// Text index opcional: si ya existe uno con otra config, lo ignoramos.
	_, _ = r.products.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: bson.D{{Key: "nombre", Value: "text"}, {Key: "categoria", Value: "text"}},
	})
	if _, err := r.movements.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "producto_id", Value: 1}, {Key: "created_at", Value: -1}},
	}); err != nil {
		return nil, err
	}
	if _, err := r.branches.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "codigo", Value: 1}}, Options: options.Index().SetUnique(true),
	}); err != nil {
		return nil, err
	}
	return r, nil
}

func tenantFilter(tenant string, extra bson.M) bson.M {
	f := bson.M{"tenant_id": tenant}
	for k, v := range extra {
		f[k] = v
	}
	return f
}

// ----- Products -----

func (r *Repo) CreateProduct(ctx context.Context, tenant string, p *models.Product) error {
	now := time.Now().UTC()
	p.TenantID = tenant
	p.CreatedAt = now
	p.UpdatedAt = now
	res, err := r.products.InsertOne(ctx, p)
	if err != nil {
		return err
	}
	p.ID = res.InsertedID.(primitive.ObjectID)
	return nil
}

func (r *Repo) ListProducts(ctx context.Context, tenant, q string) ([]models.Product, error) {
	filter := bson.M{"tenant_id": tenant}
	if q != "" {
		filter["$text"] = bson.M{"$search": q}
	}
	cur, err := r.products.Find(ctx, filter)
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)
	out := []models.Product{}
	if err := cur.All(ctx, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (r *Repo) GetProduct(ctx context.Context, tenant string, id primitive.ObjectID) (*models.Product, error) {
	var p models.Product
	err := r.products.FindOne(ctx, tenantFilter(tenant, bson.M{"_id": id})).Decode(&p)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *Repo) UpdateProduct(ctx context.Context, tenant string, id primitive.ObjectID, update bson.M) (*models.Product, error) {
	update["updated_at"] = time.Now().UTC()
	res := r.products.FindOneAndUpdate(ctx,
		tenantFilter(tenant, bson.M{"_id": id}),
		bson.M{"$set": update},
		options.FindOneAndUpdate().SetReturnDocument(options.After),
	)
	var p models.Product
	if err := res.Decode(&p); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &p, nil
}

func (r *Repo) DeleteProduct(ctx context.Context, tenant string, id primitive.ObjectID) error {
	res, err := r.products.DeleteOne(ctx, tenantFilter(tenant, bson.M{"_id": id}))
	if err != nil {
		return err
	}
	if res.DeletedCount == 0 {
		return ErrNotFound
	}
	return nil
}

// ----- Movements -----

func (r *Repo) CreateMovement(ctx context.Context, tenant string, m *models.StockMovement, delta int) (*models.Product, error) {
	m.TenantID = tenant
	m.CreatedAt = time.Now().UTC()
	if _, err := r.movements.InsertOne(ctx, m); err != nil {
		return nil, err
	}
	res := r.products.FindOneAndUpdate(ctx,
		tenantFilter(tenant, bson.M{"_id": m.ProductoID}),
		bson.M{"$inc": bson.M{"stock": delta}, "$set": bson.M{"updated_at": time.Now().UTC()}},
		options.FindOneAndUpdate().SetReturnDocument(options.After),
	)
	var p models.Product
	if err := res.Decode(&p); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &p, nil
}

func (r *Repo) ListMovements(ctx context.Context, tenant string, productoID primitive.ObjectID) ([]models.StockMovement, error) {
	cur, err := r.movements.Find(ctx,
		tenantFilter(tenant, bson.M{"producto_id": productoID}),
		options.Find().SetSort(bson.D{{Key: "created_at", Value: -1}}))
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)
	out := []models.StockMovement{}
	if err := cur.All(ctx, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// ----- Branches -----

func (r *Repo) CreateBranch(ctx context.Context, tenant string, b *models.Branch) error {
	b.TenantID = tenant
	now := time.Now().UTC()
	b.CreatedAt = now
	b.UpdatedAt = now
	res, err := r.branches.InsertOne(ctx, b)
	if err != nil {
		return err
	}
	b.ID = res.InsertedID.(primitive.ObjectID)
	return nil
}

func (r *Repo) ListBranches(ctx context.Context, tenant string) ([]models.Branch, error) {
	cur, err := r.branches.Find(ctx, bson.M{"tenant_id": tenant})
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)
	out := []models.Branch{}
	if err := cur.All(ctx, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (r *Repo) GetBranch(ctx context.Context, tenant string, id primitive.ObjectID) (*models.Branch, error) {
	var b models.Branch
	err := r.branches.FindOne(ctx, tenantFilter(tenant, bson.M{"_id": id})).Decode(&b)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &b, nil
}

func (r *Repo) UpdateBranch(ctx context.Context, tenant string, id primitive.ObjectID, upd bson.M) (*models.Branch, error) {
	upd["updated_at"] = time.Now().UTC()
	res := r.branches.FindOneAndUpdate(ctx,
		tenantFilter(tenant, bson.M{"_id": id}),
		bson.M{"$set": upd},
		options.FindOneAndUpdate().SetReturnDocument(options.After))
	var b models.Branch
	if err := res.Decode(&b); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &b, nil
}

func (r *Repo) DeleteBranch(ctx context.Context, tenant string, id primitive.ObjectID) error {
	res, err := r.branches.DeleteOne(ctx, tenantFilter(tenant, bson.M{"_id": id}))
	if err != nil {
		return err
	}
	if res.DeletedCount == 0 {
		return ErrNotFound
	}
	return nil
}

// ----- Reports -----

type LowStockItem struct {
	ID       primitive.ObjectID `bson:"_id" json:"id"`
	SKU      string             `bson:"sku" json:"sku"`
	Nombre   string             `bson:"nombre" json:"nombre"`
	Stock    int                `bson:"stock" json:"stock"`
	StockMin int                `bson:"stock_min" json:"stock_min"`
}

func (r *Repo) LowStock(ctx context.Context, tenant string, threshold int) ([]LowStockItem, error) {
	filter := bson.M{
		"tenant_id": tenant,
		"$expr": bson.M{
			"$lte": []any{"$stock", bson.M{"$ifNull": []any{"$stock_min", threshold}}},
		},
	}
	cur, err := r.products.Find(ctx, filter)
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)
	out := []LowStockItem{}
	if err := cur.All(ctx, &out); err != nil {
		return nil, err
	}
	return out, nil
}

type Valorizacion struct {
	TotalProductos int     `json:"total_productos"`
	UnidadesTotal  int     `json:"unidades_totales"`
	ValorTotal     float64 `json:"valor_total"`
}

func (r *Repo) Valorizacion(ctx context.Context, tenant string) (*Valorizacion, error) {
	pipe := mongo.Pipeline{
		{{Key: "$match", Value: bson.M{"tenant_id": tenant}}},
		{{Key: "$group", Value: bson.M{
			"_id":             nil,
			"total_productos": bson.M{"$sum": 1},
			"unidades":        bson.M{"$sum": "$stock"},
			"valor": bson.M{"$sum": bson.M{
				"$multiply": []any{"$stock", bson.M{"$ifNull": []any{"$costo", "$precio"}}},
			}},
		}}},
	}
	cur, err := r.products.Aggregate(ctx, pipe)
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)
	var rows []struct {
		Total    int     `bson:"total_productos"`
		Unidades int     `bson:"unidades"`
		Valor    float64 `bson:"valor"`
	}
	if err := cur.All(ctx, &rows); err != nil {
		return nil, err
	}
	v := &Valorizacion{}
	if len(rows) > 0 {
		v.TotalProductos = rows[0].Total
		v.UnidadesTotal = rows[0].Unidades
		v.ValorTotal = rows[0].Valor
	}
	return v, nil
}

func (r *Repo) Ping(ctx context.Context) error {
	return r.products.Database().Client().Ping(ctx, nil)
}
