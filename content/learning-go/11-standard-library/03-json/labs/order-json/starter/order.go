package lab

import (
	"encoding/json"
	"io"
	"time"
)

// Item est une ligne de commande.
type Item struct {
	ID   string
	Name string
	Qty  int
}

// Order est une commande telle que l'échange le partenaire de Relay.
type Order struct {
	ID          string
	DateOrdered time.Time
	CustomerID  string
	Items       []Item
	Note        string
	CancelledAt time.Time
	internalTag string
}

// DecodeStream lit des commandes au format NDJSON et appelle fn pour chacune.
// TODO
func DecodeStream(r io.Reader, fn func(Order) error) (int, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return 0, err
	}
	var o Order
	if err := json.Unmarshal(data, &o); err != nil {
		return 0, err
	}
	return 1, fn(o)
}

// EncodeStream écrit les commandes au format NDJSON.
// TODO
func EncodeStream(w io.Writer, orders []Order) error {
	data, err := json.Marshal(orders)
	if err != nil {
		return err
	}
	_, err = w.Write(data)
	return err
}
