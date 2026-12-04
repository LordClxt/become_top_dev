package pricing

import (
	"regexp"
	"testing"
)

var mutants = []mutant{
	{"le prix additionne quantité et prix unitaire au lieu de les multiplier (le bug du livre)", "pricing.go", "total := qty * unit", "total := qty + unit"},
	{"une quantité nulle est acceptée", "pricing.go", "if qty <= 0 {", "if qty < 0 {"},
	{"la remise de 5 % commence à 11 crédits", "pricing.go", "case qty >= 10:", "case qty > 10:"},
	{"la remise de 10 % commence à 101 crédits", "pricing.go", "case qty >= 100:", "case qty > 100:"},
	{"la remise de 5 % devient 4 %", "pricing.go", "total * 95 / 100", "total * 96 / 100"},
	{"la remise de 10 % devient 9 %", "pricing.go", "total * 90 / 100", "total * 91 / 100"},
	{"le coupon peut rendre le total négatif", "pricing.go", "if total < 0 {\n\t\t\ttotal = 0", "if total < -1000000 {\n\t\t\ttotal = 0"},
	{"le coupon retire 400 au lieu de 500", "pricing.go", "total -= 500", "total -= 400"},
	{"un coupon inconnu est ignoré", "pricing.go", "return 0, ErrCoupon", "return total + Shipping, nil"},
	{"la livraison reste payante à 5000 tout juste", "pricing.go", "if total < FreeShippingFrom {", "if total <= FreeShippingFrom {"},
	{"la livraison est offerte dès 4999", "pricing.go", "if total < FreeShippingFrom {", "if total < FreeShippingFrom-1 {"},
}

var subtestRe = regexp.MustCompile(`(?m)^=== RUN\s+Test\w+/\S+`)

func TestUsesTable(t *testing.T) {
	dir := copyModule(t, []string{"pricing.go", "pricing_test.go"})
	ok, out := goTest(t, dir, "-v", "-run", "^Test")
	if !ok {
		t.Fatalf("tes tests échouent sur le code correct :\n%s", out)
	}
	if n := len(subtestRe.FindAllString(out, -1)); n < 8 {
		t.Errorf("%d sous-tests seulement : écris un test de table, avec t.Run pour chaque cas (au moins 8)", n)
	}
}

func TestMutants(t *testing.T) {
	checkSuite(t, []string{"pricing.go"}, []string{"pricing_test.go"}, mutants)
}
