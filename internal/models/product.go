package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Product struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id,omitempty"`
	TenantID  string             `bson:"tenant_id" json:"tenant_id"`
	SKU       string             `bson:"sku" json:"sku"`
	Nombre    string             `bson:"nombre" json:"nombre"`
	Categoria string             `bson:"categoria,omitempty" json:"categoria,omitempty"`
	Precio    float64            `bson:"precio" json:"precio"`
	Costo     float64            `bson:"costo,omitempty" json:"costo,omitempty"`
	Stock     int                `bson:"stock" json:"stock"`
	StockMin  int                `bson:"stock_min,omitempty" json:"stock_min,omitempty"`
	CreatedAt time.Time          `bson:"created_at" json:"created_at"`
	UpdatedAt time.Time          `bson:"updated_at" json:"updated_at"`
}

type StockMovement struct {
	ID         primitive.ObjectID `bson:"_id,omitempty" json:"id,omitempty"`
	TenantID   string             `bson:"tenant_id" json:"tenant_id"`
	ProductoID primitive.ObjectID `bson:"producto_id" json:"producto_id"`
	SucursalID string             `bson:"sucursal_id,omitempty" json:"sucursal_id,omitempty"`
	Tipo       string             `bson:"tipo" json:"tipo"`
	Cantidad   int                `bson:"cantidad" json:"cantidad"`
	Motivo     string             `bson:"motivo,omitempty" json:"motivo,omitempty"`
	Usuario    string             `bson:"usuario,omitempty" json:"usuario,omitempty"`
	CreatedAt  time.Time          `bson:"created_at" json:"created_at"`
}

type Branch struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id,omitempty"`
	TenantID  string             `bson:"tenant_id" json:"tenant_id"`
	Codigo    string             `bson:"codigo" json:"codigo"`
	Nombre    string             `bson:"nombre" json:"nombre"`
	Direccion string             `bson:"direccion,omitempty" json:"direccion,omitempty"`
	Activa    bool               `bson:"activa" json:"activa"`
	CreatedAt time.Time          `bson:"created_at" json:"created_at"`
	UpdatedAt time.Time          `bson:"updated_at" json:"updated_at"`
}
