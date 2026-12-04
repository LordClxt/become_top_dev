package comptoir

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"sync"
)

// Erreurs du domaine. Le stockage ne connaît pas HTTP.
var (
	ErrNotFound  = errors.New("not found")
	ErrCancelled = errors.New("already cancelled")
)

// StockError signale un stock insuffisant (Left vaut 0 pour un article inconnu).
type StockError struct {
	SKU        string
	Want, Left int
}

func (e *StockError) Error() string {
	return fmt.Sprintf("stock: %q: want %d, %d left", e.SKU, e.Want, e.Left)
}

// Order est une commande.
type Order struct {
	ID     int    `json:"id"`
	SKU    string `json:"sku"`
	Qty    int    `json:"qty"`
	Status string `json:"status"`

	customer *customer
}

type customer struct{ Name string }

// Store garde les commandes en mémoire. Ne le modifie pas.
type Store struct {
	mu          sync.Mutex
	stock       map[string]int
	orders      map[int]*Order
	next        int
	down        error
	exportLimit int
}

// NewStore crée un stockage avec deux articles et deux commandes. La
// commande 2 vient d'un ancien import et n'a pas de client.
func NewStore() *Store {
	return &Store{
		stock: map[string]int{"mug": 5, "tee": 2},
		orders: map[int]*Order{
			1: {ID: 1, SKU: "mug", Qty: 1, Status: "placed", customer: &customer{"Ana"}},
			2: {ID: 2, SKU: "tee", Qty: 1, Status: "placed"},
		},
		next: 3,
	}
}

// SetDown simule une base de données indisponible : toutes les opérations
// renvoient err (nil la rétablit).
func (s *Store) SetDown(err error) { s.mu.Lock(); s.down = err; s.mu.Unlock() }

// FailExportAfter fait échouer Each après n commandes (0 : jamais).
func (s *Store) FailExportAfter(n int) { s.mu.Lock(); s.exportLimit = n; s.mu.Unlock() }

// Get renvoie la commande id.
func (s *Store) Get(ctx context.Context, id int) (Order, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.down != nil {
		return Order{}, fmt.Errorf("store: get order %d: %w", id, s.down)
	}
	o, ok := s.orders[id]
	if !ok {
		return Order{}, fmt.Errorf("store: order %d: %w", id, ErrNotFound)
	}
	return *o, nil
}

// Place crée une commande et réserve le stock.
func (s *Store) Place(ctx context.Context, sku string, qty int) (Order, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.down != nil {
		return Order{}, fmt.Errorf("store: place order: %w", s.down)
	}
	if left := s.stock[sku]; left < qty {
		return Order{}, fmt.Errorf("store: place order: %w", &StockError{SKU: sku, Want: qty, Left: left})
	}
	s.stock[sku] -= qty
	o := &Order{ID: s.next, SKU: sku, Qty: qty, Status: "placed", customer: &customer{"web"}}
	s.orders[o.ID] = o
	s.next++
	return *o, nil
}

// Cancel annule la commande id et rend le stock.
func (s *Store) Cancel(ctx context.Context, id int) (Order, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.down != nil {
		return Order{}, fmt.Errorf("store: cancel order %d: %w", id, s.down)
	}
	o, ok := s.orders[id]
	if !ok {
		return Order{}, fmt.Errorf("store: order %d: %w", id, ErrNotFound)
	}
	if o.Status == "cancelled" {
		return Order{}, fmt.Errorf("store: cancel order %d: %w", id, ErrCancelled)
	}
	o.Status = "cancelled"
	s.stock[o.SKU] += o.Qty
	return *o, nil
}

// Invoice renvoie la facture de la commande id.
func (s *Store) Invoice(ctx context.Context, id int) (string, error) {
	o, err := s.Get(ctx, id)
	if err != nil {
		return "", err
	}
	// Bogue connu : les commandes importées n'ont pas de client.
	return fmt.Sprintf("Invoice #%d for %s: %d x %s\n", o.ID, o.customer.Name, o.Qty, o.SKU), nil
}

// Each appelle fn pour chaque commande, par identifiant croissant.
func (s *Store) Each(ctx context.Context, fn func(Order) error) error {
	s.mu.Lock()
	down, limit := s.down, s.exportLimit
	ids := slices.Sorted(maps.Keys(s.orders))
	orders := make([]Order, 0, len(ids))
	for _, id := range ids {
		orders = append(orders, *s.orders[id])
	}
	s.mu.Unlock()
	if down != nil {
		return fmt.Errorf("store: export: %w", down)
	}
	for i, o := range orders {
		if limit > 0 && i == limit {
			return errors.New("store: export: read tcp 10.0.0.7:5432: connection reset by peer")
		}
		if err := fn(o); err != nil {
			return err
		}
	}
	return nil
}
