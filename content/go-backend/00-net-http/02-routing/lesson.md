---
id: gob-ch00-l02
title: "Router avec http.ServeMux : motifs, précision et 405"
source: { book: go-docs, chapter: 2, pages: "#Precedence", url: "https://go.dev/blog/routing-enhancements" }
duration_min: 40
concepts:
  - id: gob-ch00-patterns
    label: "Un motif s'écrit [MÉTHODE ][HÔTE]/CHEMIN ; {nom} prend un segment, {nom...} tout le reste, {$} ancre la fin ; r.PathValue lit la valeur ; GET couvre HEAD"
  - id: gob-ch00-precedence
    label: "Quand plusieurs motifs correspondent, le plus précis gagne (celui qui correspond à un sous-ensemble strict des requêtes de l'autre) ; si aucun ne l'est, l'enregistrement panique au démarrage"
  - id: gob-ch00-405
    label: "Un chemin connu avec une méthode inconnue reçoit 405 et un en-tête Allow ; un chemin inconnu reçoit 404 ; un chemin sale ou une racine de sous-arbre sans barre finale reçoit une redirection 307"
  - id: gob-ch00-route-pattern
    label: "Le ServeMux remplit r.Pattern (Go 1.23) pendant son ServeHTTP : une étiquette de métrique ou de trace par route, et non par chemin"
glossary:
  - term: "motif (pattern)"
    definition: "La chaîne passée à Handle ou HandleFunc, comme \"GET /orders/{id}\" : elle décrit l'ensemble des requêtes que la route accepte."
  - term: "joker (wildcard)"
    definition: "Un segment de motif entre accolades, comme {id}, qui correspond à n'importe quel segment de chemin et en garde la valeur."
  - term: "cardinalité"
    definition: "Nombre de valeurs différentes d'une étiquette de métrique. Une étiquette par identifiant de commande crée une série par commande et sature l'outil de métriques."
visuals: [gob-ch00-route-precedence]
labs: [gob-ch00-l02-lab-comptoir-routes]
xp: 60
checkpoints:
  - id: c1
    type: code-output
    prompt: "Qu'affiche ce programme ?"
    code: |
      package main

      import (
      	"fmt"
      	"net/http"
      	"net/http/httptest"
      )

      func main() {
      	mux := http.NewServeMux()
      	say := func(s string) http.HandlerFunc {
      		return func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, s+" "+r.PathValue("id")) }
      	}
      	mux.Handle("GET /orders/{id}", say("show"))
      	mux.Handle("GET /orders/latest", say("latest"))
      	mux.Handle("DELETE /orders/{id}", say("cancel"))

      	for _, rq := range [][2]string{
      		{"GET", "/orders/latest"},
      		{"DELETE", "/orders/latest"},
      		{"PUT", "/orders/7"},
      		{"GET", "/orders/7/"},
      	} {
      		rec := httptest.NewRecorder()
      		mux.ServeHTTP(rec, httptest.NewRequest(rq[0], rq[1], nil))
      		fmt.Printf("%d %q %q\n", rec.Code, rec.Body.String(), rec.Header().Get("Allow"))
      	}
      }
    answer: "200 \"latest \" \"\"\n200 \"cancel latest\" \"\"\n405 \"Method Not Allowed\\n\" \"DELETE, GET, HEAD\"\n404 \"404 page not found\\n\" \"\""
    explanation: "GET /orders/latest : deux motifs correspondent, le littéral latest est plus précis que {id} ; ce motif n'a pas de joker, donc PathValue(\"id\") est vide. DELETE /orders/latest : GET /orders/latest ne prend que GET et HEAD ; seul DELETE /orders/{id} correspond, avec id = \"latest\". PUT /orders/7 : le chemin est connu, la méthode non, d'où 405 et la liste triée des méthodes. GET /orders/7/ : la barre finale ajoute un segment vide, aucun motif ne correspond. Vérifié avec Go 1.27."
    concept: gob-ch00-precedence
  - id: c2
    type: single
    prompt: "Quelle paire de motifs fait paniquer `HandleFunc` au démarrage ?"
    choices:
      - "\"GET /posts/{id}\" et \"GET /posts/latest\""
      - "\"/posts/{id}\" et \"/{resource}/latest\""
      - "\"/images/\" et \"/images/thumbnails/\""
      - "\"GET /posts/{id}\" et \"POST /posts/{id}\""
    answer: 1
    explanation: "Les deux correspondent à /posts/latest, mais aucun ne correspond à un sous-ensemble de l'autre : /{resource}/latest accepte /resource/latest, /posts/{id} accepte /posts/id. C'est un conflit, détecté à l'enregistrement. Go 1.27 l'explique : « /{resource}/latest and /posts/{id} both match some paths, like \"/posts/latest\". But neither is more specific than the other. » Les autres paires ont un gagnant, ou ne se recouvrent pas."
    concept: gob-ch00-precedence
  - id: c3
    type: single
    prompt: "Un routeur enregistre `GET /orders/{id}` et, plus tard, un collègue ajoute `/orders/` pour servir une page d'aide. Que reçoit maintenant `DELETE /orders/7` ?"
    choices:
      - "405 avec Allow: GET, HEAD"
      - "La page d'aide : /orders/ accepte toutes les méthodes et tout le sous-arbre"
      - "Une panique au démarrage : les motifs sont en conflit"
      - "404"
    answer: 1
    explanation: "Le 405 n'apparaît que si aucun motif n'accepte la méthode. /orders/ n'a pas de méthode et couvre /orders/7 : il répond à DELETE. Pour GET, GET /orders/{id} reste plus précis et gagne. Vérifié avec Go 1.27 : un attrape-tout sans méthode efface les 405 de son sous-arbre."
    concept: gob-ch00-405
  - id: c4
    type: single
    prompt: "Route `GET /docs/{path...}`. Le handler ouvre `filepath.Join(\"docs\", r.PathValue(\"path\"))`. Un client demande `/docs/%2e%2e/%2e%2e/etc/passwd`. Que vaut `PathValue(\"path\")` ?"
    choices:
      - "Rien : le ServeMux redirige vers un chemin nettoyé"
      - "\"%2e%2e/%2e%2e/etc/passwd\""
      - "\"../../etc/passwd\""
      - "Rien : 404"
    answer: 2
    explanation: "Le ServeMux nettoie les . et .. écrits en clair (redirection 307), mais garde les segments échappés, puis les décode pour router : la valeur vaut ../../etc/passwd. Vérifié avec Go 1.27. Pour ouvrir un fichier nommé par un joker, utilise os.OpenInRoot ou os.Root, qui refusent de sortir du répertoire."
    concept: gob-ch00-patterns
  - id: c5
    type: single
    prompt: "Un middleware compte les requêtes pour des métriques. Quelle étiquette choisir ?"
    choices:
      - "r.URL.Path, lu avant next.ServeHTTP"
      - "r.Pattern, lu avant next.ServeHTTP"
      - "r.Pattern, lu après next.ServeHTTP, avec une étiquette fixe quand il est vide"
      - "r.RequestURI"
    answer: 2
    explanation: "Le chemin crée une série par commande (cardinalité infinie). r.Pattern vaut GET /orders/{id} pour toutes, mais le ServeMux ne le remplit que pendant son ServeHTTP : avant, il est vide. Une requête sans route le laisse vide, d'où une étiquette comme unmatched."
    concept: gob-ch00-route-pattern
---

## Le DELETE qui affichait la commande

Avant Go 1.22, `http.ServeMux` ne connaissait ni les méthodes ni les paramètres. On écrivait :

```go
mux.HandleFunc("/orders/", func(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/orders/")
	showOrder(w, r, id)
})
```

Ce handler oublie de vérifier la méthode : `DELETE /orders/7` affiche la commande et répond 200. Le client croit l'avoir supprimée. L'article du blog Go qui présente le nouveau routeur part exactement de cet exemple : « Since the method check isn't strictly necessary to satisfy the request, it would be a natural mistake to omit it. »

Ce découpage à la main produit d'autres bugs : `/orders/7/` accepté comme `/orders/7`, aucun 405, un `if` par méthode. C'est pour cela que la plupart des projets utilisaient un routeur tiers. Depuis Go 1.22, `ServeMux` fait le travail, et Laravel Go suit ses règles.

## Les motifs

Un motif a trois parties, toutes facultatives : `[MÉTHODE ][HÔTE]/CHEMIN`.

```go
mux.HandleFunc("GET /orders/{id}", show)                  // GET (et HEAD), deux segments
mux.HandleFunc("DELETE /orders/{id}", cancel)
mux.HandleFunc("GET /orders/{id}/lines/{n}", line)
mux.HandleFunc("GET /docs/{path...}", docs)               // tout le reste du chemin
mux.HandleFunc("GET /{$}", home)                          // seulement "/"
mux.HandleFunc("/static/", static)                        // toutes méthodes, tout le sous-arbre
mux.HandleFunc("admin.comptoir.test/", admin)             // un hôte précis
```

Dans le handler, `r.PathValue("id")` renvoie le segment capturé, sous forme de chaîne. Un nom absent du motif renvoie `""`.

Les règles à retenir :

- **Méthode :** sans méthode, le motif accepte tout. `GET` accepte aussi `HEAD`. Les autres méthodes doivent être identiques.
- **Joker `{id}` :** un segment entier. `/b_{id}` est invalide, et l'enregistrement panique.
- **Joker `{path...}` :** tout le reste du chemin, barres comprises, donc forcément en dernier.
- **Barre finale :** `/static/` couvre tout le sous-arbre, comme un `{...}` anonyme.
- **`{$}` :** ancre la fin. `/` seul attrape toutes les requêtes ; `/{$}` ne prend que la racine.

## Qui gagne ?

`/orders/latest` et `/orders/{id}` correspondent tous deux à `GET /orders/latest`. Beaucoup de routeurs prennent le premier enregistré : déplacer une ligne change alors le comportement. Go a choisi une règle indépendante de l'ordre, que la documentation de `ServeMux` énonce : « If two or more patterns match a request, then the most specific pattern takes precedence. »

« Plus précis » a un sens exact. Chaque motif accepte un **ensemble** de requêtes. Un motif est plus précis qu'un autre si son ensemble est **strictement inclus** dans celui de l'autre. `/orders/latest` accepte un seul chemin, `/orders/{id}` tous les chemins à deux segments qui commencent par `orders` : le premier gagne. `GET /orders/{id}` est plus précis que `/orders/{id}`, qui accepte toutes les méthodes.

Pour comparer deux motifs, Go les parcourt segment par segment. Un littéral face à un joker rend le littéral plus précis. Mais si les littéraux sont tantôt d'un côté, tantôt de l'autre, aucun motif n'inclut l'autre : c'est un **conflit**. `HandleFunc` panique alors, au démarrage, avec une explication. Voici le message de Go 1.27 :

```text
panic: pattern "/{resource}/latest" (registered at /w/main.go:44) conflicts with pattern "/posts/{id}" (registered at /w/main.go:43):
/{resource}/latest and /posts/{id} both match some paths, like "/posts/latest".
But neither is more specific than the other.
/{resource}/latest matches "/resource/latest", but /posts/{id} doesn't.
/posts/{id} matches "/posts/id", but /{resource}/latest doesn't.
```

Une ambiguïté de routage devient une erreur au démarrage, pas un comportement surprenant en production. Enregistrer deux fois le même motif panique aussi.

::checkpoint{id="c1"}

::checkpoint{id="c2"}

## 404, 405 et redirections

Pour une requête, le `ServeMux` procède en trois temps :

1. **Nettoyer.** Un chemin avec `//`, `.` ou `..` est redirigé vers sa forme propre : `GET /orders//7` reçoit `307` vers `/orders/7`. Une racine de sous-arbre sans barre finale aussi : avec `/static/` enregistré, `/static` est redirigé vers `/static/`.
2. **Chercher les motifs dont le chemin (et l'hôte) correspond.** S'il n'y en a aucun : `404 page not found`.
3. **Garder ceux dont la méthode correspond.** S'il n'en reste aucun : `405 Method Not Allowed`, avec un en-tête `Allow` qui liste les méthodes possibles, triées (`Allow: DELETE, GET, HEAD`). Sinon, le plus précis gagne.

Dans nos essais, les redirections étaient des `307 Temporary Redirect`, qui gardent la méthode et le corps de la requête.

::visual{id="gob-ch00-route-precedence"}

Un piège découle de l'étape 3. Un motif **sans méthode** accepte toutes les méthodes. Si tu ajoutes `/orders/` à côté de `GET /orders/{id}`, `DELETE /orders/7` n'obtient plus de 405 : il tombe dans l'attrape-tout.

::checkpoint{id="c3"}

## Les jokers et les fichiers

Le nettoyage de l'étape 1 ne voit que les `.` et `..` écrits en clair. La documentation le précise : « Escaped path elements such as "%2e" for "." and "%2f" for "/" are preserved and aren't considered separators for request routing. » Ensuite, chaque segment est décodé pour le routage. Dans notre essai, `GET /docs/%2e%2e/%2e%2e/etc/passwd` atteignait `GET /docs/{path...}` avec `PathValue("path") == "../../etc/passwd"`.

Un `filepath.Join("docs", path)` sort donc du répertoire. Pour ouvrir un fichier nommé par un joker, utilise `os.OpenInRoot("docs", path)` (Go 1.24), qui refuse tout chemin sortant de `docs`, ou `http.FileServerFS` sur un `os.DirFS`.

::checkpoint{id="c4"}

## Savoir quelle route a répondu

Depuis Go 1.23, le `ServeMux` écrit le motif choisi dans **`r.Pattern`**. C'est la bonne étiquette pour les journaux, les métriques et les traces : `GET /orders/{id}` regroupe toutes les commandes, là où `r.URL.Path` créerait une série par identifiant.

Le champ est rempli **pendant** le `ServeHTTP` du `ServeMux`, sur la requête qu'il reçoit. Un middleware placé autour du routeur le lit donc après l'appel :

```go
func Count(next http.Handler, hits *Hits) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r)
		label := r.Pattern // "" avant l'appel ; "" aussi pour un 404
		if label == "" {
			label = "unmatched"
		}
		hits.Add(label)
	})
}
```

Une limite : `http.StripPrefix` passe une **copie** de la requête au handler suivant. Un middleware placé avant un `StripPrefix` voit le motif du routeur extérieur, pas celui du sous-routeur.

::checkpoint{id="c5"}

## Monter un sous-routeur

Pour regrouper les routes de l'API sous `/api`, deux options :

```go
// 1. Préfixer chaque motif (le plus simple, et r.Pattern reste complet)
mux.HandleFunc("GET /api/orders/{id}", show)

// 2. Monter un ServeMux à part
api := http.NewServeMux()
api.HandleFunc("GET /orders/{id}", show)
mux.Handle("/api/", http.StripPrefix("/api", api))
```

Avec la seconde, le sous-routeur voit `/orders/9`, ses 405 fonctionnent (`POST /api/orders/9` donne `Allow: GET, HEAD`), et chaque groupe peut recevoir ses propres middlewares. Le projet du module construit une fonction `Group` qui fait la première option proprement.

> **Si tu viens de Java/Groovy :** c'est le travail de `RequestMappingHandlerMapping` dans Spring MVC (`@GetMapping("/orders/{id}")`, `@PathVariable`), ou de `UrlMappings.groovy` dans Grails. Spring choisit aussi le motif le plus précis, mais par un score (moins de variables, moins de jokers, chemin plus long) : il refuse au démarrage deux mappings identiques, et ne détecte deux motifs à égalité qu'au moment de la requête (« Ambiguous handler methods mapped »). Le `ServeMux` raisonne sur les ensembles de requêtes et refuse au démarrage tout recouvrement sans gagnant. Spring répond aussi 405 avec `Allow`.

> **Dans Laravel Go :** le routeur reprend la règle de Go et l'explique en termes de segments : « When several routes match a path, Laravel chooses the most specific route, not the first one you registered. A fixed segment (create) is more specific than a parameter ({user}), and a parameter is more specific than a wildcard ({path...}). » Un conflit arrête l'application : « your application refuses to start, and Laravel names the file and line that registered each route. » Les handlers lisent les paramètres avec le même `r.PathValue`, et le framework ajoute ce que `ServeMux` n'a pas : `r.PathInt`, les paramètres optionnels (`/archive/{year?}/{month?}`), les contraintes (`Where("slug", routing.Matches(...))`), les groupes avec préfixe. La même page signale le piège des fichiers : « If you open a file that a wildcard names, open it with os.OpenInRoot ». Source : [Routing](https://laravel.com/go/docs/routing). Documentation 0.x consultée le 3 décembre 2026.

## Pièges fréquents

- **Oublier la méthode dans le motif** : la route accepte `DELETE`, `PUT`… et efface les 405 de ses voisines.
- **`/` comme page d'accueil** : il attrape tout ; écris `GET /{$}`.
- **Croire que l'ordre d'enregistrement compte** : seul le plus précis gagne.
- **`/orders/{id}` et `/orders/{id}/`** : deux chemins différents ; le second ne correspond pas au premier motif.
- **Ouvrir un fichier avec `filepath.Join` et un joker** : `%2e%2e` donne `..`.
- **Étiqueter les métriques avec `r.URL.Path`**, ou lire `r.Pattern` avant le routeur.

## À retenir

- `[MÉTHODE ][HÔTE]/CHEMIN`, `{id}`, `{reste...}`, `{$}`, `r.PathValue`.
- Le motif le plus précis gagne ; un recouvrement sans gagnant panique au démarrage.
- Chemin inconnu : 404. Méthode inconnue : 405 avec `Allow`. Chemin sale : 307.
- `r.Pattern`, lu après le routeur, nomme la route pour les métriques.

## Pour aller plus loin

- [Routing Enhancements for Go 1.22, sur le blog Go](https://go.dev/blog/routing-enhancements)
- [La documentation de http.ServeMux](https://pkg.go.dev/net/http#ServeMux)
- [os.OpenInRoot et os.Root](https://pkg.go.dev/os#OpenInRoot)

> **Source :** article « Routing Enhancements for Go 1.22 » du blog Go ; documentation de Go 1.27, `http.ServeMux` ; documentation 0.x de Laravel Go, page Routing.
