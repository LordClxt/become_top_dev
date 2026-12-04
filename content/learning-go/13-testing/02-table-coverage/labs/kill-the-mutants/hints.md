## Hint 1
La forme de la table :
```go
tests := []struct {
	name   string
	qty    int
	unit   int
	coupon string
	want   int
	err    error
}{
	{"one credit pays shipping", 1, 300, "", 300 + Shipping, nil},
	{"zero quantity", 0, 100, "", 0, ErrQuantity},
}
```

## Hint 2
Chaque condition du code a une borne : 0 crédit, 10 et 100 crédits, un total de 5000. Pour chacune, un cas **sur** la borne et un cas **juste avant** (9 et 10, 99 et 100, 4999 et 5000). Choisis des prix unitaires qui donnent des totaux faciles à calculer, comme 100 ou 1000.

## Hint 3
Le mutant « additionne au lieu de multiplier » survit avec `Price(2, 2, …)`, comme le bug du livre avec `2 * 2`. Un cas comme `Price(3, 700, "")` le tue : 2100 n'est pas 703. Pour le coupon : un total de 3000 montre combien il retire (500), un total de 200 montre qu'il ne descend pas sous 0.
