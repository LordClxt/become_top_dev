// Package pricing calcule le prix d'une commande de crédits Relay, en centimes.
// Ce fichier est correct : ne le modifie pas, écris les tests qui le protègent.
package pricing

import "errors"

var (
	ErrQuantity = errors.New("pricing: quantity must be positive")
	ErrCoupon   = errors.New("pricing: unknown coupon")
)

// FreeShippingFrom est le montant à partir duquel la livraison est offerte.
const FreeShippingFrom = 5000

// Shipping est le prix de la livraison, en centimes.
const Shipping = 499

// Price renvoie le prix total, en centimes, de qty crédits à unit centimes :
//   - à partir de 10 crédits, 5 % de remise ; à partir de 100, 10 % (sans cumul) ;
//     les remises arrondissent à l'inférieur (division entière) ;
//   - le coupon "WELCOME" retire 500 centimes, sans descendre sous 0 ; "" ne fait rien ;
//     tout autre coupon renvoie ErrCoupon ;
//   - la livraison (499) s'ajoute si le montant, remises et coupon compris,
//     est inférieur à 5000.
func Price(qty, unit int, coupon string) (int, error) {
	if qty <= 0 {
		return 0, ErrQuantity
	}
	total := qty * unit
	switch {
	case qty >= 100:
		total = total * 90 / 100
	case qty >= 10:
		total = total * 95 / 100
	}
	switch coupon {
	case "":
	case "WELCOME":
		total -= 500
		if total < 0 {
			total = 0
		}
	default:
		return 0, ErrCoupon
	}
	if total < FreeShippingFrom {
		total += Shipping
	}
	return total, nil
}
