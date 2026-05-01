package database

import (
	"awesomeProject/internal/models"
	"context"
	"fmt"

	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

// тут все про продукты
func (r *Repository) AddProduct(ctx context.Context, p *models.Products) error {
	return r.db.WithContext(ctx).Create(p).Error
}
func (r *Repository) GetProductbycode(ctx context.Context, code uint) (*models.Products, error) {
	var p models.Products
	err := r.db.WithContext(ctx).First(&p, code).Error
	return &p, err
}
func (r *Repository) DeleteProduct(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&models.Products{}, id).Error
}

func (r *Repository) UpdateProduct(ctx context.Context, p *models.Products) error {
	return r.db.WithContext(ctx).Save(p).Error
}
func (r *Repository) GetProducts(ctx context.Context) ([]models.Products, error) {
	var products []models.Products
	err := r.db.WithContext(ctx).Find(&products).Error
	return products, err
}

// тут все про персонал
func (r *Repository) GetStaff(ctx context.Context) ([]models.Staff, error) {
	var results []models.Staff
	err := r.db.WithContext(ctx).Find(&results).Error
	return results, err
}

func (r *Repository) GetPositions(ctx context.Context) ([]models.Positions, error) {
	var results []models.Positions
	err := r.db.WithContext(ctx).Find(&results).Error
	return results, err
}

func (r *Repository) AddStaff(ctx context.Context, s *models.Staff) error {
	return r.db.WithContext(ctx).Create(s).Error
}
func (r *Repository) DeleteStaff(ctx context.Context, inn string) error {
	return r.db.WithContext(ctx).Delete(&models.Staff{}, inn).Error
}

// тут все про приход
func (r *Repository) CreateIncomingShipment(ctx context.Context, s *models.IncomingShipments) error {
	return r.db.WithContext(ctx).Create(s).Error
}

func (r *Repository) GetIncomingShipments(ctx context.Context) ([]models.IncomingShipments, error) {
	var results []models.IncomingShipments
	err := r.db.WithContext(ctx).Preload("Details").Find(&results).Error
	return results, err
}
func (r *Repository) CreateOutgoingShipment(ctx context.Context, s *models.OutgoingShipments) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(s).Error; err != nil {
			return err
		}
		for _, detail := range s.Details {
			result := tx.Table("storage_products").
				Where("storage_id = ? AND product_code = ?", s.StorageID, detail.ProductCode).
				Update("stock", gorm.Expr("stock - ?", detail.Quantity))

			if result.Error != nil {
				return result.Error
			}
			if result.RowsAffected == 0 {
				return fmt.Errorf("товар %d не найден на складе %d", detail.ProductCode, s.StorageID)
			}
		}
		return nil
	})
}
func (r *Repository) GetHighValueReport(ctx context.Context, storageID uint) ([]models.HighValueReport, error) {
	var report []models.HighValueReport
	err := r.db.WithContext(ctx).Raw(`
		SELECT storage_name, total_storage_income 
		FROM view_storage_high_value_income 
		WHERE storage_id = ?`, storageID).Scan(&report).Error
	return report, err
}
func (r *Repository) UpdateStaff(ctx context.Context, s *models.Staff) error {
	return r.db.WithContext(ctx).Save(s).Error
}
func (r *Repository) GetStorages(ctx context.Context) ([]models.Storages, error) {
	var results []models.Storages
	err := r.db.WithContext(ctx).Find(&results).Error
	return results, err
}
func (r *Repository) UpdateStorage(ctx context.Context, s *models.Storages) error {
	return r.db.WithContext(ctx).Save(s).Error
}
func (r *Repository) AddStorage(ctx context.Context, s *models.Storages) error {
	return r.db.WithContext(ctx).Create(s).Error
}
func (r *Repository) DeleteStorage(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&models.Storages{}, id).Error
}

func (r *Repository) AddPosition(ctx context.Context, p *models.Positions) error {
	return r.db.WithContext(ctx).Create(p).Error
}

func (r *Repository) UpdatePosition(ctx context.Context, p *models.Positions) error {
	return r.db.WithContext(ctx).Save(p).Error
}

func (r *Repository) DeletePosition(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&models.Positions{}, id).Error
}

// Получить персонал конкретного склада
func (r *Repository) GetStaffByStorage(ctx context.Context, storageID uint) ([]models.Staff, error) {
	var results []models.Staff
	err := r.db.WithContext(ctx).Where("storage_id = ?", storageID).Find(&results).Error
	return results, err
}

func (r *Repository) GetProductsByStorage(ctx context.Context, storageID uint) ([]models.Products, error) {
	var products []models.Products
	err := r.db.WithContext(ctx).
		Table("products").
		Select("products.product_code, products.product_name, COALESCE(storage_products.stock, 0) as stock").
		Joins("LEFT JOIN storage_products ON storage_products.product_code = products.product_code AND storage_products.storage_id = ?", storageID).
		Scan(&products).Error

	return products, err
}
func (r *Repository) GetOutgoingShipments(ctx context.Context) ([]models.OutgoingShipments, error) {
	var results []models.OutgoingShipments
	err := r.db.WithContext(ctx).Preload("Details").Find(&results).Error
	return results, err
}
func (r *Repository) GetStockReport(ctx context.Context, storageID uint) ([]models.HighValueReport, error) {
	var result []models.HighValueReport
	err := r.db.WithContext(ctx).Raw(`
		SELECT s.storage_name, SUM(sp.stock) as total_storage_income
		FROM storage_products sp
		JOIN storages s ON s.storage_id = sp.storage_id
		WHERE sp.storage_id = ?
		GROUP BY s.storage_name
	`, storageID).Scan(&result).Error
	return result, err
}

func (r *Repository) GetDeficitReport(ctx context.Context, storageID uint, limit int) ([]models.Products, error) {
	var products []models.Products
	err := r.db.WithContext(ctx).
		Table("storage_products").
		Select("products.product_name as product_name, storage_products.stock as stock"). // Явно указываем алиасы
		Joins("inner join products on products.product_code = storage_products.product_code").
		Where("storage_products.storage_id = ? AND storage_products.stock <= ?", storageID, limit).
		Scan(&products).Error
	return products, err
}
