# Protéger la configuration de Relay

Relay lit sa configuration dans cet ordre : des valeurs par défaut, puis un fichier `clé=valeur`, puis les variables d'environnement `RELAY_PORT`, `RELAY_LOG_LEVEL` et `RELAY_WORKERS`, qui l'emportent. Le code de `config.go` est **correct** et tu ne dois pas le modifier.

Ton travail : écrire, dans `config_test.go`, les tests qui empêcheront un collègue de le casser sans s'en rendre compte.

## Comment c'est noté : des mutants

Le correcteur fabrique des copies de `config.go` avec **un seul petit bug** chacune : un défaut changé, une borne décalée de 1, un `%w` remplacé par `%v`, une variable d'environnement ignorée… C'est ce qu'on appelle un **mutant**. Pour chaque mutant, il relance **tes** tests :

- si au moins un de tes tests échoue, le mutant est **éliminé** : tes tests auraient vu ce bug ;
- si tous tes tests passent, le mutant **survit** : ce bug serait passé en production.

Tes tests doivent aussi passer sur le vrai `config.go`. Un test qui échoue toujours n'élimine rien : il est faux.

## Ce que tu dois faire

1. Reste dans le paquet **`config_test`** : tu testes l'API publique, comme le fera le reste de Relay.
2. Teste `Default()` en entier, pas seulement le port.
3. Charge **`testdata/full.conf`** (fourni, avec un commentaire, une ligne vide et des espaces) et vérifie les trois valeurs.
4. Pour les autres cas, écris des fichiers dans **`t.TempDir()`** : un fichier qui ne fixe que le port (les autres valeurs gardent leur défaut), une clé inconnue, les ports 0, 1, 65535 et 65536.
5. Vérifie qu'un fichier absent donne une erreur, reconnue par `errors.Is(err, fs.ErrNotExist)`, et qu'un port hors bornes donne une erreur reconnue par `errors.Is(err, config.ErrBadPort)`.
6. Avec **`t.Setenv`**, vérifie que les variables `RELAY_*` l'emportent sur le fichier, et qu'une valeur invalide (`RELAY_PORT=abc`) donne une erreur.

Le correcteur te dit quels mutants survivent, en une phrase chacun : c'est la liste des tests qui te manquent.
