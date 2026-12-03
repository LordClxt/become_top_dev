package lab

import "fmt"

// Audit garde l'historique des modifications d'un enregistrement.
type Audit struct {
	CreatedBy string
	UpdatedBy string
	Version   int
}

// Touch enregistre une modification faite par by.
func (a *Audit) Touch(by string) {
	if a.CreatedBy == "" {
		a.CreatedBy = by
	}
	a.UpdatedBy = by
	a.Version++
}

// Describe résume l'historique : "v2 by bob".
func (a Audit) Describe() string {
	return fmt.Sprintf("v%d by %s", a.Version, a.UpdatedBy)
}

// Toucher est tout ce qui peut enregistrer une modification.
type Toucher interface{ Touch(by string) }

// Describer est tout ce qui sait résumer son historique.
type Describer interface{ Describe() string }

// Document est un document éditable.
type Document struct {
	Audit
	Title string
}

// Invoice est une facture ; Version est la version du modèle de facture.
type Invoice struct {
	Audit
	Number  string
	Version string
}

// TouchAll enregistre une modification sur chaque élément.
func TouchAll(items []Toucher, by string) {
	for _, it := range items {
		it.Touch(by)
	}
}
