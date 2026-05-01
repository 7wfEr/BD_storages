package models

import (
	"context"
	"time"
)

type Productrepo interface {
	GetProducts(ctx context.Context) ([]Products, error)
	GetProductsByStorage(ctx context.Context, storageID uint) ([]Products, error)
	AddProduct(ctx context.Context, p *Products) error
	UpdateProduct(ctx context.Context, p *Products) error
	DeleteProduct(ctx context.Context, code uint) error
}

type StaffRepo interface {
	GetStaff(ctx context.Context) ([]Staff, error)
	GetStaffByStorage(ctx context.Context, storageID uint) ([]Staff, error) // ДОБАВИТЬ ЭТО
	AddStaff(ctx context.Context, s *Staff) error
	UpdateStaff(ctx context.Context, s *Staff) error
	DeleteStaff(ctx context.Context, inn string) error
}

type StorageRepo interface {
	GetStorages(ctx context.Context) ([]Storages, error)
	AddStorage(ctx context.Context, s *Storages) error
	UpdateStorage(ctx context.Context, s *Storages) error
	DeleteStorage(ctx context.Context, id uint) error
}
type PositionRepo interface {
	GetPositions(ctx context.Context) ([]Positions, error)
	AddPosition(ctx context.Context, p *Positions) error
	UpdatePosition(ctx context.Context, p *Positions) error
	DeletePosition(ctx context.Context, id uint) error
}
type Shipmentrepo interface {
	CreateIncomingShipment(ctx context.Context, shipment *IncomingShipments) error
	CreateOutgoingShipment(ctx context.Context, shipment *OutgoingShipments) error
	GetIncomingShipments(ctx context.Context) ([]IncomingShipments, error)
	GetOutgoingShipments(ctx context.Context) ([]OutgoingShipments, error) // ПРОВЕРЬ ЭТО
}

type ReportRepo interface {
	GetHighValueReport(ctx context.Context, storageID uint) ([]HighValueReport, error)
	GetStockReport(ctx context.Context, storageID uint) ([]HighValueReport, error)
	GetDeficitReport(ctx context.Context, storageID uint, limit int) ([]Products, error)
}

type HighValueReport struct {
	StorageName        string  `gorm:"column:storage_name"`
	TotalStorageIncome float64 `gorm:"column:total_storage_income"`
}
type Storages struct {
	StorageID   uint   `gorm:"primaryKey;column:storage_id"`
	StorageName string `gorm:"column:storage_name"`
	ManagerName string `gorm:"column:manager_name"`
}
type Positions struct {
	PositionCode uint   `gorm:"primaryKey;column:position_code"`
	PositionName string `gorm:"column:position_name"`
}
type Staff struct {
	Inn          string `gorm:"primaryKey;column:inn"`
	FullName     string `gorm:"column:full_name"`
	StorageID    uint   `gorm:"column:storage_id"`
	PositionCode uint   `gorm:"column:position_code"`
}
type Products struct {
	ProductCode uint   `gorm:"primaryKey;column:product_code"`
	ProductName string `gorm:"column:product_name"`
	Stock       int    `gorm:"column:stock"`
}
type IncomingShipments struct {
	InvoiceNumber uint                     `gorm:"primaryKey;column:invoice_number"`
	StorageID     uint                     `gorm:"column:storage_id"`
	ShipmentDate  time.Time                `gorm:"column:shipment_date"`
	Details       []IncomingInvoiceDetails `gorm:"foreignKey:InvoiceNumber"`
}
type IncomingInvoiceDetails struct {
	ID                 uint    `gorm:"primaryKey;column:id"`
	InvoiceNumber      uint    `gorm:"column:invoice_number"`
	ProductCode        uint    `gorm:"column:product_code"`
	NomenclatureNumber string  `gorm:"column:nomenclature_number"`
	Price              float64 `gorm:"column:price"`
	Quantity           int     `gorm:"column:quantity"`
}
type OutgoingShipments struct {
	InvoiceNumber uint                     `gorm:"primaryKey;column:invoice_number"`
	StorageID     uint                     `gorm:"column:storage_id"`
	OutgoingDate  time.Time                `gorm:"column:outgoing_date"`
	Details       []OutgoingInvoiceDetails `gorm:"foreignKey:InvoiceNumber"`
}
type OutgoingInvoiceDetails struct {
	ID                 uint    `gorm:"primaryKey;column:id"`
	InvoiceNumber      uint    `gorm:"column:invoice_number"`
	ProductCode        uint    `gorm:"column:product_code"`
	NomenclatureNumber string  `gorm:"column:nomenclature_number"`
	Price              float64 `gorm:"column:price"`
	Quantity           int     `gorm:"column:quantity"`
}

type StorageProducts struct {
	StorageID   uint `gorm:"primaryKey;column:storage_id"`
	ProductCode uint `gorm:"primaryKey;column:product_code"`
	Stock       int  `gorm:"column:stock"`
}

func (Staff) TableName() string {
	return "staff"
}
func (IncomingShipments) TableName() string      { return "incoming_shipments" }
func (IncomingInvoiceDetails) TableName() string { return "incoming_invoice_details" }
func (OutgoingShipments) TableName() string      { return "outgoing_shipments" }
func (OutgoingInvoiceDetails) TableName() string { return "outgoing_invoice_details" }
