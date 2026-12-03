## Le ticket

> **#212. « relay version » inutilisable en prod.** Le support demande toujours aux clients de lancer `relay version` pour savoir quelle release tourne chez eux. Depuis la refonte du build, la réponse est la même partout : `relaydev(go1.27.2)`. Impossible de savoir si un client a la v1.4.2 avec le correctif ou une vieille version. La CI construit pourtant avec `make build VERSION=v1.4.2`, le build est vert, et `go vet` ne signale rien.

Le résultat attendu, pour une release :

```
$ make build VERSION=v1.4.2 && ./bin/relay version
relay v1.4.2 (go1.27.2)
```

Et pour un build local, sans `VERSION` : `relay dev (go1.27.2)`. La version de Go est celle qui a compilé le binaire.

## Ta mission

Le code est réparti entre `Makefile`, `cmd/relay/main.go`, `internal/cli/cli.go` et `internal/buildinfo/buildinfo.go`. Les tests construisent le binaire comme la CI, avec la variable `LDFLAGS` du Makefile, puis le lancent.

Trouve **toutes** les causes racines et corrige-les là où elles sont. Ne code pas la version en dur : elle doit venir du build.

Avant de corriger, note pour toi-même, cause par cause : quel outil aurait dû la signaler, et pourquoi il est resté muet.
