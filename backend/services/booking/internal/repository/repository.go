package repository

import (
	"context"
	"errors"
	"time"

	"github.com/travelohi/services/booking/internal/domain"
	"gorm.io/gorm"
)

var (
	ErrNotFound  = errors.New("not found")
	ErrDuplicate = errors.New("duplicate")
)

type CartRepository interface {
	Upsert(ctx context.Context, c *domain.Cart) error
	Get(ctx context.Context, userID string) (*domain.Cart, error)
	ListItems(ctx context.Context, userID string) ([]domain.CartItem, error)
	GetItem(ctx context.Context, userID, itemID string) (*domain.CartItem, error)
	AddItem(ctx context.Context, item *domain.CartItem) error
	UpdateItemQuantity(ctx context.Context, userID, itemID string, qty int) error
	// UpdateHotelDates patches the stay window AND the recomputed unit_price +
	// display_name in one statement. Used by UpdateCartItem when the FE edits
	// a hotel row's dates and the server has freshly looked up the new rate.
	UpdateHotelDates(ctx context.Context, userID, itemID string, checkIn, checkOut *time.Time, unitPrice int64, displayName string) error
	DeleteItem(ctx context.Context, userID, itemID string) error
	ClearItems(ctx context.Context, userID string) error
	ClearPromo(ctx context.Context, userID string) error
}

type PromoRepository interface {
	List(ctx context.Context) ([]domain.PromoCode, error)
	Get(ctx context.Context, code string) (*domain.PromoCode, error)
	Insert(ctx context.Context, p *domain.PromoCode) error
	Update(ctx context.Context, p *domain.PromoCode) error
	RedeemAtomically(ctx context.Context, code, userID, orderID string) (*domain.PromoCode, error)
}

type OrderRepository interface {
	CreateWithItems(ctx context.Context, o *domain.Order, items []domain.OrderItem) error
	List(ctx context.Context, userID string, page, pageSize int) ([]domain.Order, int64, error)
	// ItemsForOrders batch-loads the line items for many orders in a single
	// query, grouped by order id. Used by the order LIST so each order can be
	// returned with its items (and the client can filter flights vs hotels)
	// without an N+1 per-order fetch.
	ItemsForOrders(ctx context.Context, orderIDs []string) (map[string][]domain.OrderItem, error)
	Get(ctx context.Context, userID, orderID string) (*domain.Order, []domain.OrderItem, error)
	SetStatus(ctx context.Context, id, status string) error
}

// ---------------------------------------------------------------------------

type cartRepository struct{ db *gorm.DB }
type promoRepository struct{ db *gorm.DB }
type orderRepository struct{ db *gorm.DB }

func NewCartRepository(db *gorm.DB) CartRepository   { return &cartRepository{db: db} }
func NewPromoRepository(db *gorm.DB) PromoRepository { return &promoRepository{db: db} }
func NewOrderRepository(db *gorm.DB) OrderRepository { return &orderRepository{db: db} }

// ---------------------------------------------------------------------------

func (r *cartRepository) Upsert(ctx context.Context, c *domain.Cart) error {
	c.UpdatedAt = time.Now().UTC()
	return r.db.WithContext(ctx).Save(c).Error
}

func (r *cartRepository) Get(ctx context.Context, userID string) (*domain.Cart, error) {
	var c domain.Cart
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).First(&c).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &c, nil
}

func (r *cartRepository) ListItems(ctx context.Context, userID string) ([]domain.CartItem, error) {
	var out []domain.CartItem
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).Order("created_at ASC").Find(&out).Error
	return out, err
}

func (r *cartRepository) GetItem(ctx context.Context, userID, itemID string) (*domain.CartItem, error) {
	var item domain.CartItem
	err := r.db.WithContext(ctx).Where("user_id = ? AND id = ?", userID, itemID).First(&item).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &item, nil
}

func (r *cartRepository) AddItem(ctx context.Context, item *domain.CartItem) error {
	return r.db.WithContext(ctx).Create(item).Error
}

func (r *cartRepository) UpdateHotelDates(ctx context.Context, userID, itemID string, checkIn, checkOut *time.Time, unitPrice int64, displayName string) error {
	res := r.db.WithContext(ctx).Model(&domain.CartItem{}).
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

func (r *cartRepository) UpdateItemQuantity(ctx context.Context, userID, itemID string, qty int) error {
	if qty <= 0 {
		return r.DeleteItem(ctx, userID, itemID)
	}
	res := r.db.WithContext(ctx).Model(&domain.CartItem{}).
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

func (r *cartRepository) DeleteItem(ctx context.Context, userID, itemID string) error {
	res := r.db.WithContext(ctx).Where("user_id = ? AND id = ?", userID, itemID).Delete(&domain.CartItem{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *cartRepository) ClearItems(ctx context.Context, userID string) error {
	return r.db.WithContext(ctx).Where("user_id = ?", userID).Delete(&domain.CartItem{}).Error
}

func (r *cartRepository) ClearPromo(ctx context.Context, userID string) error {
	return r.db.WithContext(ctx).Model(&domain.Cart{}).Where("user_id = ?", userID).Update("promo_code", "").Error
}

// ---------------------------------------------------------------------------

func (r *promoRepository) List(ctx context.Context) ([]domain.PromoCode, error) {
	var out []domain.PromoCode
	err := r.db.WithContext(ctx).Order("code ASC").Find(&out).Error
	return out, err
}

func (r *promoRepository) Get(ctx context.Context, code string) (*domain.PromoCode, error) {
	var p domain.PromoCode
	err := r.db.WithContext(ctx).Where("code = ?", code).First(&p).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &p, nil
}

func (r *promoRepository) Insert(ctx context.Context, p *domain.PromoCode) error {
	if err := r.db.WithContext(ctx).Create(p).Error; err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return ErrDuplicate
		}
		return err
	}
	return nil
}

func (r *promoRepository) Update(ctx context.Context, p *domain.PromoCode) error {
	res := r.db.WithContext(ctx).Model(&domain.PromoCode{}).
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

// RedeemAtomically locks the promo row, inserts the redemption marker, and
// increments the counter under one transaction. The (code, user_id) PK on
// promo_redemptions guarantees a single redemption per user.
func (r *promoRepository) RedeemAtomically(ctx context.Context, code, userID, orderID string) (*domain.PromoCode, error) {
	var redeemed *domain.PromoCode
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var p domain.PromoCode
		if err := tx.Set("gorm:query_option", "FOR UPDATE").Where("code = ?", code).First(&p).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrNotFound
			}
			return err
		}
		if p.ExpiresAt != nil && p.ExpiresAt.Before(time.Now().UTC()) {
			return ErrNotFound
		}
		if p.RedeemedCount >= p.MaxRedemptions {
			return ErrNotFound
		}

		red := domain.PromoRedemption{Code: code, UserID: userID, OrderID: orderID, CreatedAt: time.Now().UTC()}
		if err := tx.Create(&red).Error; err != nil {
			return ErrDuplicate
		}
		if err := tx.Model(&p).Update("redeemed_count", p.RedeemedCount+1).Error; err != nil {
			return err
		}
		p.RedeemedCount++
		redeemed = &p
		return nil
	})
	if err != nil {
		return nil, err
	}
	return redeemed, nil
}

// ---------------------------------------------------------------------------

func (r *orderRepository) CreateWithItems(ctx context.Context, o *domain.Order, items []domain.OrderItem) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(o).Error; err != nil {
			return err
		}
		for i := range items {
			items[i].OrderID = o.ID
		}
		if len(items) > 0 {
			if err := tx.Create(&items).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *orderRepository) List(ctx context.Context, userID string, page, pageSize int) ([]domain.Order, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	var total int64
	if err := r.db.WithContext(ctx).Model(&domain.Order{}).Where("user_id = ?", userID).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var out []domain.Order
	err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&out).Error
	return out, total, err
}

func (r *orderRepository) ItemsForOrders(ctx context.Context, orderIDs []string) (map[string][]domain.OrderItem, error) {
	out := map[string][]domain.OrderItem{}
	if len(orderIDs) == 0 {
		return out, nil
	}
	var items []domain.OrderItem
	// One IN-query for all listed orders; ordering by id keeps each order's
	// items stable (order_items has no created_at), matching Get().
	if err := r.db.WithContext(ctx).
		Where("order_id IN ?", orderIDs).
		Order("id ASC").
		Find(&items).Error; err != nil {
		return nil, err
	}
	for i := range items {
		oid := items[i].OrderID
		out[oid] = append(out[oid], items[i])
	}
	return out, nil
}

func (r *orderRepository) Get(ctx context.Context, userID, orderID string) (*domain.Order, []domain.OrderItem, error) {
	var o domain.Order
	err := r.db.WithContext(ctx).Where("user_id = ? AND id = ?", userID, orderID).First(&o).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil, ErrNotFound
		}
		return nil, nil, err
	}
	var items []domain.OrderItem
	// order_items has no created_at column; ordering by id keeps the response stable.
	if err := r.db.WithContext(ctx).Where("order_id = ?", orderID).Order("id ASC").Find(&items).Error; err != nil {
		return nil, nil, err
	}
	return &o, items, nil
}

func (r *orderRepository) SetStatus(ctx context.Context, id, status string) error {
	return r.db.WithContext(ctx).Model(&domain.Order{}).Where("id = ?", id).Update("status", status).Error
}
