package wire

// Frame est l'ancienne structure en mémoire d'une trame : Relay en garde
// des millions en file d'attente. Ne la modifie pas.
type Frame struct {
	Urgent   bool
	ID       uint64
	Retried  bool
	Size     uint32
	Kind     uint16
	Acked    bool
	Deadline int64
	Shard    uint16
}

// PackedFrame contient exactement les mêmes champs que Frame (mêmes noms,
// mêmes types), dans un ordre qui minimise le remplissage.
//
// TODO : réordonne les champs.
type PackedFrame struct {
	Urgent   bool
	ID       uint64
	Retried  bool
	Size     uint32
	Kind     uint16
	Acked    bool
	Deadline int64
	Shard    uint16
}
