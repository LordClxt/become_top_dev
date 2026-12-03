package lab

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"time"
)

// Item est une ligne de commande.
type Item struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Qty  int    `json:"qty"`
}

// Order est une commande telle que l'échange le partenaire de Relay.
type Order struct {
	ID          string    `json:"id"`
	DateOrdered time.Time `json:"date_ordered"`
	CustomerID  string    `json:"customer_id"`
	Items       []Item    `json:"items"`
	Note        string    `json:"note,omitempty"`
	CancelledAt time.Time `json:"cancelled_at,omitzero"`
	internalTag string
}

// MarshalJSON écrit date_ordered au format RFC 822 avec décalage numérique, et items en tableau
// vide plutôt qu'en null.
func (o Order) MarshalJSON() ([]byte, error) {
	type dup Order // mêmes champs, sans les méthodes : pas de récursion infinie
	tmp := struct {
		DateOrdered string `json:"date_ordered"`
		dup
	}{dup: dup(o)}
	tmp.DateOrdered = o.DateOrdered.Format(time.RFC822Z)
	if tmp.Items == nil {
		tmp.Items = []Item{}
	}
	return json.Marshal(tmp)
}

// UnmarshalJSON lit date_ordered au format RFC 822 avec décalage numérique ; null ou absent la
// laisse à zéro.
func (o *Order) UnmarshalJSON(b []byte) error {
	type dup Order
	tmp := struct {
		DateOrdered *string `json:"date_ordered"`
		*dup
	}{dup: (*dup)(o)}
	if err := json.Unmarshal(b, &tmp); err != nil {
		return err
	}
	if tmp.DateOrdered == nil {
		return nil
	}
	t, err := time.Parse(time.RFC822Z, *tmp.DateOrdered)
	if err != nil {
		return fmt.Errorf("date_ordered: %w", err)
	}
	o.DateOrdered = t
	return nil
}

// DecodeStream lit des commandes au format NDJSON (un objet JSON par ligne) et appelle fn pour
// chacune. Elle s'arrête à la première erreur, qui cite le numéro de la commande (à partir de 1),
// et renvoie le nombre de commandes traitées avec succès.
func DecodeStream(r io.Reader, fn func(Order) error) (int, error) {
	dec := json.NewDecoder(r)
	n := 0
	for {
		var o Order
		err := dec.Decode(&o)
		if errors.Is(err, io.EOF) {
			return n, nil
		}
		if err != nil {
			return n, fmt.Errorf("order %d: %w", n+1, err)
		}
		if err := fn(o); err != nil {
			return n, fmt.Errorf("order %d (%s): %w", n+1, o.ID, err)
		}
		n++
	}
}

// EncodeStream écrit les commandes au format NDJSON.
func EncodeStream(w io.Writer, orders []Order) error {
	enc := json.NewEncoder(w)
	for _, o := range orders {
		if err := enc.Encode(o); err != nil {
			return err
		}
	}
	return nil
}
