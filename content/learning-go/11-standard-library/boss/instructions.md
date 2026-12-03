# Boss : réécrire le routeur de net/http

Pour comprendre un outil, rien ne vaut de le refaire. Tu écris `Router`, un routeur qui se comporte **exactement** comme `http.ServeMux` pour les motifs sans nom d'hôte. Les derniers tests enregistrent des centaines de jeux de motifs tirés au hasard dans ton routeur et dans `http.ServeMux`, envoient les mêmes requêtes aux deux, et comparent statut, en-têtes `Allow` et `Location`, et corps.

Pas d'indice : la documentation de `net/http` (sections *Patterns*, *Precedence* et *Trailing-slash redirection*) est ta seule alliée.

## Les motifs : `Handle(pattern, h) error`

Un motif s'écrit `[MÉTHODE ]CHEMIN`.

- La méthode est facultative. Si elle est présente, elle est faite de lettres majuscules et suivie d'un ou plusieurs espaces ou tabulations.
- Le chemin commence par `/`. Ses segments sont :
  - un littéral, comme `jobs` ;
  - un joker `{nom}`, qui correspond à un segment non vide ;
  - un joker `{nom...}`, seulement à la fin, qui correspond à tout le reste du chemin ;
  - `{$}`, seulement à la fin, après un `/` : le chemin doit s'arrêter là.
- Un chemin qui finit par `/` désigne tout le **sous-arbre** : `/jobs/` correspond à `/jobs/`, `/jobs/7`, `/jobs/7/logs`.
- Un nom de joker est un identifiant Go : lettres, chiffres et `_`, sans chiffre au début. Deux jokers d'un même motif ne portent jamais le même nom.

Un motif mal écrit renvoie une erreur qui enveloppe `ErrInvalidPattern`.

## Les conflits

Le motif P1 est **plus spécifique** que P2 s'il correspond à une partie stricte des requêtes de P2. `GET /jobs/{id}` est plus spécifique que `/jobs/{id}` ; `/jobs/latest` est plus spécifique que `/jobs/{id}`. Un motif `GET` correspond aussi aux requêtes `HEAD`.

Si un nouveau motif correspond à certaines requêtes d'un motif déjà enregistré, sans que l'un des deux soit plus spécifique (ou s'ils correspondent exactement aux mêmes requêtes), `Handle` renvoie une erreur qui enveloppe `ErrConflict`, cite les deux motifs, et n'enregistre rien. `ServeMux` panique dans ce cas ; toi, tu renvoies l'erreur.

## Servir une requête : `ServeHTTP`

1. Le chemin est découpé en segments. Chaque segment est décodé (`%2F` devient `/`) avant d'être comparé ou rangé dans un joker.
2. Parmi les motifs qui correspondent à la méthode et au chemin, **le plus spécifique** gagne. Avant d'appeler son handler, enregistre les valeurs des jokers avec `req.SetPathValue` et le motif choisi dans `req.Pattern`.
3. **Redirection** : si le chemin ne finit pas par `/`, et si aucun motif n'y correspond exactement mais que le même chemin suivi de `/` correspond exactement à un motif, réponds `307 Temporary Redirect` vers ce chemin, en gardant la chaîne de requête. Un joker `{nom...}` ou un sous-arbre « correspond exactement » seulement s'il ne contient rien.
4. Si un motif correspond au chemin (ou au chemin suivi de `/`), mais à une autre méthode : `405 Method Not Allowed`, avec un en-tête `Allow` qui liste ces méthodes, triées et séparées par `, ` (`GET` ajoute `HEAD`).
5. Sinon : `404 page not found`.

Utilise `http.Redirect`, `http.Error` et `http.NotFound` pour que les corps soient identiques à ceux de `ServeMux`.

Les chemins des tests sont déjà nettoyés : pas de `//`, ni de `..`.
