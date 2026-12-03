// Package lab calcule les totaux de Relay pendant la migration de add v1 vers add v2.
package lab

import (
	addv1 "example.com/add"
	"example.com/add/v2"
)

// Cents est un montant en centimes.
type Cents int64

// JobCount additionne deux nombres de jobs avec l'ancienne API, encore utilisée ici.
func JobCount(a, b int) int { return addv1.Add(a, b) }

// Revenue additionne deux montants avec la nouvelle API générique.
func Revenue(a, b Cents) Cents { return add.Add(a, b) }

// AvgLatency renvoie la moyenne de deux latences en millisecondes.
func AvgLatency(a, b float64) float64 { return add.Add(a, b) / 2 }
