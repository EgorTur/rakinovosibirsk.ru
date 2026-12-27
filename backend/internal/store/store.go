// Package store implements PostgreSQL persistence for the site.
package store

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/EgorTur/rakinovosibirsk.ru/backend/internal/domain"
)

// Store is a PostgreSQL-backed repository.
type Store struct {
	pool *pgxpool.Pool
}

// New wraps an existing connection pool.
func New(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

// Ping checks database connectivity.
func (s *Store) Ping(ctx context.Context) error {
	return s.pool.Ping(ctx)
}

// ListCatalog returns active categories with their active products in display order.
func (s *Store) ListCatalog(ctx context.Context) ([]domain.Category, error) {
	rows, err := s.pool.Query(ctx, `SELECT slug, name FROM categories ORDER BY sort_order, id`)
	if err != nil {
		return nil, fmt.Errorf("list categories: %w", err)
	}
	categories := make([]domain.Category, 0)
	index := make(map[string]int)
	for rows.Next() {
		var c domain.Category
		if err := rows.Scan(&c.Slug, &c.Name); err != nil {
			rows.Close()
			return nil, fmt.Errorf("scan category: %w", err)
		}
		c.Products = make([]domain.Product, 0)
		index[c.Slug] = len(categories)
		categories = append(categories, c)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, fmt.Errorf("iterate categories: %w", err)
	}
	rows.Close()

	productRows, err := s.pool.Query(ctx, `
		SELECT p.id, c.slug, p.slug, p.name, p.badge, p.weight_per_piece, p.pieces_per_kg,
		       p.composition, p.package_info, p.description, p.unit, p.price_kopecks,
		       p.availability, p.photo_url
		FROM products p
		JOIN categories c ON c.id = p.category_id
		WHERE p.is_active
		ORDER BY c.sort_order, c.id, p.sort_order, p.id`)
	if err != nil {
		return nil, fmt.Errorf("list products: %w", err)
	}
	defer productRows.Close()

	for productRows.Next() {
		p, err := scanProduct(productRows)
		if err != nil {
			return nil, err
		}
		if i, ok := index[p.CategorySlug]; ok {
			categories[i].Products = append(categories[i].Products, p)
		}
	}
	if err := productRows.Err(); err != nil {
		return nil, fmt.Errorf("iterate products: %w", err)
	}
	return categories, nil
}

// GetProductBySlug returns one active product by its slug.
func (s *Store) GetProductBySlug(ctx context.Context, slug string) (domain.Product, error) {
	row := s.pool.QueryRow(ctx, `
		SELECT p.id, c.slug, p.slug, p.name, p.badge, p.weight_per_piece, p.pieces_per_kg,
		       p.composition, p.package_info, p.description, p.unit, p.price_kopecks,
		       p.availability, p.photo_url
		FROM products p
		JOIN categories c ON c.id = p.category_id
		WHERE p.slug = $1 AND p.is_active`, slug)
	p, err := scanProduct(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Product{}, domain.ErrNotFound
	}
	return p, err
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanProduct(row rowScanner) (domain.Product, error) {
	var p domain.Product
	if err := row.Scan(
		&p.ID, &p.CategorySlug, &p.Slug, &p.Name, &p.Badge,
		&p.WeightPerPiece, &p.PiecesPerKg, &p.Composition, &p.PackageInfo,
		&p.Description, &p.Unit, &p.PriceKopecks, &p.Availability, &p.PhotoURL,
	); err != nil {
		return domain.Product{}, fmt.Errorf("scan product: %w", err)
	}
	return p, nil
}

// ListSizes returns the five-size comparison chart in display order.
func (s *Store) ListSizes(ctx context.Context) ([]domain.CrayfishSize, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT code, length, weight, pieces_per_kg, illustration_height
		FROM crayfish_sizes
		ORDER BY sort_order, id`)
	if err != nil {
		return nil, fmt.Errorf("list sizes: %w", err)
	}
	defer rows.Close()

	sizes := make([]domain.CrayfishSize, 0)
	for rows.Next() {
		var sz domain.CrayfishSize
		if err := rows.Scan(&sz.Code, &sz.Length, &sz.Weight, &sz.PiecesPerKg, &sz.IllustrationHeight); err != nil {
			return nil, fmt.Errorf("scan size: %w", err)
		}
		sizes = append(sizes, sz)
	}
	return sizes, rows.Err()
}

// ListContacts returns active public contacts in display order.
func (s *Store) ListContacts(ctx context.Context) ([]domain.Contact, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT kind, label, value, url
		FROM contacts
		WHERE is_active
		ORDER BY sort_order, id`)
	if err != nil {
		return nil, fmt.Errorf("list contacts: %w", err)
	}
	defer rows.Close()

	contacts := make([]domain.Contact, 0)
	for rows.Next() {
		var c domain.Contact
		if err := rows.Scan(&c.Kind, &c.Label, &c.Value, &c.URL); err != nil {
			return nil, fmt.Errorf("scan contact: %w", err)
		}
		contacts = append(contacts, c)
	}
	return contacts, rows.Err()
}

// CreateOrder validates product availability inside a transaction, recalculates
// all prices server-side and stores the order with item snapshots.
func (s *Store) CreateOrder(ctx context.Context, params domain.CreateOrderParams) (domain.Order, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return domain.Order{}, fmt.Errorf("create order: begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	// Merge duplicate lines while preserving the first-seen order.
	quantities := make(map[int64]int)
	productOrder := make([]int64, 0, len(params.Items))
	for _, item := range params.Items {
		if item.Quantity <= 0 {
			return domain.Order{}, fmt.Errorf("create order: invalid quantity %d", item.Quantity)
		}
		if _, seen := quantities[item.ProductID]; !seen {
			productOrder = append(productOrder, item.ProductID)
		}
		quantities[item.ProductID] += item.Quantity
	}

	order := domain.Order{
		Status:      domain.OrderNew,
		Customer:    params.Customer,
		Fulfillment: params.Fulfillment,
		Comment:     params.Comment,
		Items:       make([]domain.OrderItem, 0, len(productOrder)),
	}

	for _, productID := range productOrder {
		quantity := quantities[productID]
		var (
			name         string
			unit         domain.Unit
			price        int64
			availability domain.Availability
			active       bool
		)
		err := tx.QueryRow(ctx, `
			SELECT name, unit, price_kopecks, availability, is_active
			FROM products
			WHERE id = $1
			FOR SHARE`, productID).Scan(&name, &unit, &price, &availability, &active)
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Order{}, domain.ErrProductNotFound
		}
		if err != nil {
			return domain.Order{}, fmt.Errorf("create order: load product %d: %w", productID, err)
		}
		if !active || availability == domain.AvailabilityOutOfStock {
			return domain.Order{}, domain.ErrProductUnavailable
		}

		lineTotal := price * int64(quantity)
		order.Items = append(order.Items, domain.OrderItem{
			ProductID:        productID,
			ProductName:      name,
			Unit:             unit,
			PriceKopecks:     price,
			Quantity:         quantity,
			LineTotalKopecks: lineTotal,
		})
		order.TotalKopecks += lineTotal
		order.ItemsCount += quantity
	}
	if len(order.Items) == 0 {
		return domain.Order{}, errors.New("create order: no items")
	}

	var seq int64
	if err := tx.QueryRow(ctx, `SELECT nextval('order_number_seq')`).Scan(&seq); err != nil {
		return domain.Order{}, fmt.Errorf("create order: number: %w", err)
	}
	order.Number = fmt.Sprintf("RK-%06d", seq)

	err = tx.QueryRow(ctx, `
		INSERT INTO orders (
			number, customer_name, customer_phone, customer_email, contact_method,
			fulfillment_method, address, desired_at, comment, total_kopecks, items_count
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		RETURNING id, created_at`,
		order.Number,
		order.Customer.Name,
		order.Customer.Phone,
		order.Customer.Email,
		order.Customer.ContactMethod,
		order.Fulfillment.Method,
		order.Fulfillment.Address,
		order.Fulfillment.DesiredAt,
		order.Comment,
		order.TotalKopecks,
		order.ItemsCount,
	).Scan(&order.ID, &order.CreatedAt)
	if err != nil {
		return domain.Order{}, fmt.Errorf("create order: insert order: %w", err)
	}

	for _, item := range order.Items {
		if _, err := tx.Exec(ctx, `
			INSERT INTO order_items (
				order_id, product_id, product_name, unit, price_kopecks, quantity, line_total_kopecks
			) VALUES ($1, $2, $3, $4, $5, $6, $7)`,
			order.ID, item.ProductID, item.ProductName, item.Unit,
			item.PriceKopecks, item.Quantity, item.LineTotalKopecks,
		); err != nil {
			return domain.Order{}, fmt.Errorf("create order: insert item: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return domain.Order{}, fmt.Errorf("create order: commit: %w", err)
	}
	return order, nil
}
