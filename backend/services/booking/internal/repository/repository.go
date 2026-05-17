package repository

import (
	"context"
	"errors"
	"time"

	"github.com/travelohi/backend/services/booking/internal/domain"
	"gorm.io/gorm"
)

var (
	ErrNotFound  = errors.New("not found")
	ErrDuplicate = errors.New("duplicate")
)

type CartRepository interface {
	Upsert(ctx context.Context, cart *domain.Cart) error
	Get(ctx context.Context, userID string) (*domain.Cart, error)
	ListItems(ctx context.Context, userID string) ([]domain.CartItem, error)
	GetItem(ctx context.Context, userID, itemID string) (*domain.CartItem, error)
	AddItem(ctx context.Context, item *domain.CartItem) error
	UpdateItemQuantity(ctx context.Context, userID, itemID string, qty int) error
	UpdateHotelDates(ctx context.Context, userID, itemID string, checkIn, checkOut *time.Time, unitPrice int64, displayName string) error
	DeleteItem(ctx context.Context, userID, itemID string) error
	ClearItems(ctx context.Context, userID string) error
	ClearPromo(ctx context.Context, userID string) error
}

type PromoRepository interface {
	List(ctx context.Context) ([]domain.PromoCode, error)
	Get(ctx context.Context, code string) (*domain.PromoCode, error)
	Insert(ctx context.Context, promo *domain.PromoCode) error
	Update(ctx context.Context, promo *domain.PromoCode) error
	RedeemAtomically(ctx context.Context, code, userID, orderID string) (*domain.PromoCode, error)
}

type OrderRepository interface {
	CreateWithItems(ctx context.Context, order *domain.Order, items []domain.OrderItem) error
	List(ctx context.Context, userID string, page, pageSize int) ([]domain.Order, int64, error)
	Get(ctx context.Context, userID, orderID string) (*domain.Order, []domain.OrderItem, error)
	SetStatus(ctx context.Context, id, status string) error
}

type cartRepository struct{ db *gorm.DB }
type promoRepository struct{ db *gorm.DB }
type orderRepository struct{ db *gorm.DB }

func NewCartRepository(db *gorm.DB) CartRepository   { return &cartRepository{db: db} }
func NewPromoRepository(db *gorm.DB) PromoRepository { return &promoRepository{db: db} }
func NewOrderRepository(db *gorm.DB) OrderRepository { return &orderRepository{db: db} }

func (repo *cartRepository) Upsert(ctx context.Context, cart *domain.Cart) error {
	cart.UpdatedAt = time.Now().UTC()
	return repo.db.WithContext(ctx).Save(cart).Error
}

func (repo *cartRepository) Get(ctx context.Context, userID string) (*domain.Cart, error) {
	var cart domain.Cart
	err := repo.db.WithContext(ctx).Where("user_id = ?", userID).First(&cart).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &cart, nil
}

func (repo *cartRepository) ListItems(ctx context.Context, userID string) ([]domain.CartItem, error) {
	var out []domain.CartItem
	err := repo.db.WithContext(ctx).Where("user_id = ?", userID).Order("created_at ASC").Find(&out).Error
	return out, err
}

func (repo *cartRepository) GetItem(ctx context.Context, userID, itemID string) (*domain.CartItem, error) {
	var item domain.CartItem
	err := repo.db.WithContext(ctx).Where("user_id = ? AND id = ?", userID, itemID).First(&item).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &item, nil
}

func (repo *cartRepository) AddItem(ctx context.Context, item *domain.CartItem) error {
	return repo.db.WithContext(ctx).Create(item).Error
}

func (repo *cartRepository) UpdateHotelDates(ctx context.Context, userID, itemID string, checkIn, checkOut *time.Time, unitPrice int64, displayName string) error {
	res := repo.db.WithContext(ctx).Model(&domain.CartItem{}).
		Where("user_id = ? AND id = ?", userID, itemID).
		Updates(map[string]any{
			"check_in_date":  checkIn,
			"check_out_date": checkOut,
			"unit_price":     unitPrice,
			"display_name":   displayName,
		})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (repo *cartRepository) UpdateItemQuantity(ctx context.Context, userID, itemID string, qty int) error {
	if qty <= 0 {
		return repo.DeleteItem(ctx, userID, itemID)
	}
	res := repo.db.WithContext(ctx).Model(&domain.CartItem{}).
		Where("user_id = ? AND id = ?", userID, itemID).
		Update("quantity", qty)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (repo *cartRepository) DeleteItem(ctx context.Context, userID, itemID string) error {
	res := repo.db.WithContext(ctx).Where("user_id = ? AND id = ?", userID, itemID).Delete(&domain.CartItem{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (repo *cartRepository) ClearItems(ctx context.Context, userID string) error {
	return repo.db.WithContext(ctx).Where("user_id = ?", userID).Delete(&domain.CartItem{}).Error
}

func (repo *cartRepository) ClearPromo(ctx context.Context, userID string) error {
	return repo.db.WithContext(ctx).Model(&domain.Cart{}).Where("user_id = ?", userID).Update("promo_code", "").Error
}

func (repo *promoRepository) List(ctx context.Context) ([]domain.PromoCode, error) {
	var out []domain.PromoCode
	err := repo.db.WithContext(ctx).Order("code ASC").Find(&out).Error
	return out, err
}

func (repo *promoRepository) Get(ctx context.Context, code string) (*domain.PromoCode, error) {
	var promo domain.PromoCode
	err := repo.db.WithContext(ctx).Where("code = ?", code).First(&promo).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &promo, nil
}

func (repo *promoRepository) Insert(ctx context.Context, p *domain.PromoCode) error {
	if err := repo.db.WithContext(ctx).Create(p).Error; err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return ErrDuplicate
		}
		return err
	}
	return nil
}

func (repo *promoRepository) Update(ctx context.Context, p *domain.PromoCode) error {
	res := repo.db.WithContext(ctx).Model(&domain.PromoCode{}).
		Where("code = ?", p.Code).
		Updates(map[string]any{
			"discount_amount":  p.DiscountAmount,
			"expires_at":       p.ExpiresAt,
			"max_redemptions":  p.MaxRedemptions,
		})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (repo *promoRepository) RedeemAtomically(ctx context.Context, code, userID, orderID string) (*domain.PromoCode, error) {
	var redeemed *domain.PromoCode
	err := repo.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var promo domain.PromoCode
		if err := tx.Set("gorm:query_option", "FOR UPDATE").Where("code = ?", code).First(&promo).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrNotFound
			}
			return err
		}
		if promo.ExpiresAt != nil && promo.ExpiresAt.Before(time.Now().UTC()) {
			return ErrNotFound
		}
		if promo.RedeemedCount >= promo.MaxRedemptions {
			return ErrNotFound
		}

		red := domain.PromoRedemption{Code: code, UserID: userID, OrderID: orderID, CreatedAt: time.Now().UTC()}
		if err := tx.Create(&red).Error; err != nil {
			return ErrDuplicate
		}
		if err := tx.Model(&promo).Update("redeemed_count", promo.RedeemedCount+1).Error; err != nil {
			return err
		}
		promo.RedeemedCount++
		redeemed = &promo
		return nil
	})
	if err != nil {
		return nil, err
	}
	return redeemed, nil
}

func (repo *orderRepository) CreateWithItems(ctx context.Context, order *domain.Order, items []domain.OrderItem) error {
	return repo.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(order).Error; err != nil {
			return err
		}
		for i := range items {
			items[i].OrderID = order.ID
		}
		if len(items) > 0 {
			if err := tx.Create(&items).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (repo *orderRepository) List(ctx context.Context, userID string, page, pageSize int) ([]domain.Order, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	var total int64
	if err := repo.db.WithContext(ctx).Model(&domain.Order{}).Where("user_id = ?", userID).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var out []domain.Order
	err := repo.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&out).Error
	return out, total, err
}

func (repo *orderRepository) Get(ctx context.Context, userID, orderID string) (*domain.Order, []domain.OrderItem, error) {
	var order domain.Order
	err := repo.db.WithContext(ctx).Where("user_id = ? AND id = ?", userID, orderID).First(&order).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil, ErrNotFound
		}
		return nil, nil, err
	}
	var items []domain.OrderItem
	if err := repo.db.WithContext(ctx).Where("order_id = ?", orderID).Order("id ASC").Find(&items).Error; err != nil {
		return nil, nil, err
	}
	return &order, items, nil
}

func (repo *orderRepository) SetStatus(ctx context.Context, id, status string) error {
	return repo.db.WithContext(ctx).Model(&domain.Order{}).Where("id = ?", id).Update("status", status).Error
}
