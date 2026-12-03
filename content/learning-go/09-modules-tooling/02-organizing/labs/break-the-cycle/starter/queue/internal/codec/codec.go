// Package codec encode les jobs pour la sauvegarde de la file. Réservé au package queue.
package codec

import "strconv"

// Encode renvoie "id|priorité".
func Encode(id string, priority int) string { return id + "|" + strconv.Itoa(priority) }
