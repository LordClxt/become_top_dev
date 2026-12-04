# Relay : retrouver le type d'un job à partir de son nom

Un job de Relay est une structure avec une méthode `Handle(ctx) error`. Quand l'API en reçoit un, elle le range dans la file ; plus tard, un worker le reprend et l'exécute. Mais la file ne stocke que des **octets**. Le worker doit donc retrouver, à partir de ces octets, **quel type** créer et remplir.

C'est exactement ce que fait le framework Laravel Go : chaque job est enregistré par une valeur zéro dans une liste, la file stocke son **nom** avec ses champs en JSON, et le worker retrouve le type par ce nom. Tu vas écrire ce registre dans `registry.go`. Les types et les erreurs sont déjà déclarés dans `job.go`, que tu ne modifies pas.

```go
r := jobs.NewRegistry()
r.Register(mail.SendEmail{}, &images.Resize{}) // des valeurs zéro : seul le type compte

raw, _ := r.Encode(mail.SendEmail{To: "ops@relay.dev"})
// {"name":"relay/mail.SendEmail","data":{"to":"ops@relay.dev"}}

err := r.Run(ctx, raw) // recrée un SendEmail et appelle Handle
```

## Étape 1 : un nom pour chaque type

- `Name(job)` : si le job implémente `Namer`, son `JobName()`. Sinon, le **chemin du paquet** suivi d'un point et du **nom du type**, sans l'étoile si c'est un pointeur : `relay/mail.SendEmail`. `Name((*Resize)(nil))` doit marcher, y compris si `JobName` a un récepteur par valeur.
- `Register(jobs...)` : refuse `nil` (`ErrNilJob`), un type qui n'est ni une structure ni un pointeur vers une structure (`ErrNotStruct`), un nom déjà pris, ou présent deux fois dans l'appel (`ErrDuplicate`, avec le nom dans le message). En cas d'erreur, **aucun** job de l'appel n'est enregistré.
- `Names()` renvoie les noms enregistrés, triés.

## Étape 2 : encoder, décoder, exécuter

- `Encode(job)` renvoie le JSON d'un `Payload` : le nom, et les champs du job en JSON. Il refuse un job dont le type n'est pas celui qui est enregistré sous ce nom (`ErrUnknownJob`) : aucun worker ne saurait l'exécuter.
- `Decode(raw)` lit le `Payload`, retrouve le type, crée une **nouvelle** valeur et y décode les données. Si le type a été enregistré par pointeur (`&Resize{}`), renvoie un `*Resize` ; sinon une valeur (`SendEmail`). Un nom inconnu donne `ErrUnknownJob` ; un JSON illisible ou un `data` absent, `ErrBadPayload`.
- `Run(ctx, raw)` décode puis appelle `Handle(ctx)`. Une panique de `Handle` est rattrapée et renvoyée sous forme de `*PanicError`. Les tests lancent plusieurs `Run` en parallèle sous `-race`.

## Étape 3 : refuser ce qu'une file ne peut pas stocker

Un job qui contient une fonction ou un canal ne survivra pas au passage par la file. Mieux vaut le refuser **au démarrage**, dans `Register`, qu'à 3 h du matin dans un worker.

Parcours récursivement les champs **exportés** du type (sans `json:"-"`), à travers les pointeurs, slices, tableaux, maps et structures imbriquées. Refuse un champ de kind `Func`, `Chan`, `UnsafePointer`, `Complex64` ou `Complex128`, et une map dont la clé n'est ni une chaîne ni un entier. Renvoie une `*FieldError` avec le nom du job, le **chemin** du champ (`Hooks[].OnDone` pour le champ `OnDone` des éléments de la slice `Hooks`, `Inner.Z` pour un champ de structure imbriquée) et le kind fautif. Attention aux types récursifs (`type Node struct { Next *Node }`) : ton parcours doit se terminer.

> **Dans Laravel Go :** c'est le mécanisme décrit par la documentation des files : « Laravel records each job's name in the queue payload and finds the job's type by that name when a worker runs it. By default, the name is the type's package path and name (app/jobs.ProcessPodcast, for example). » Le `JobName` de l'étape 1 vient de là : « To keep a job's name stable across refactors, give it a JobName method ». Et la règle de l'étape 3 aussi : « Because the queue stores a job's exported fields as JSON until a worker runs it, a job should carry plain data or models rather than database connections or open files » ([Queues](https://laravel.com/go/docs/queues)). Documentation 0.x consultée le 3 décembre 2026.
