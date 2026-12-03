# Les exercices du livre : un serveur qui donne l'heure

Le chapitre 13 de *Learning Go* se termine par trois exercices qui forment un seul petit service. Tu les réalises ici, avec une contrainte de plus : le service doit être **testable**, donc l'heure vient d'une fonction injectée, `s.Now`, et jamais de `time.Now` directement.

## 1. L'heure au format RFC 3339

`GET /time` répond l'heure de `s.Now()` au format RFC 3339, par exemple `2023-04-10T20:15:20+02:00`, avec `Content-Type: text/plain; charset=utf-8`. Garde le fuseau de l'heure reçue. Toute autre méthode reçoit `405`.

## 2. Un middleware qui journalise l'adresse IP

`LogIP(log)` renvoie un middleware qui écrit une ligne par requête, **avant** d'appeler le handler suivant, même si la route n'existe pas :

- message : `request`, au niveau Info ;
- attributs : `ip`, `method`, `path`.

`r.RemoteAddr` contient l'adresse **et le port** : `192.0.2.1:1234`, ou `[2001:db8::1]:5000` en IPv6. Garde seulement l'adresse. `Routes` applique ce middleware autour de tout le routeur.

## 3. Du JSON si le client le demande

Si l'en-tête `Accept` cite `application/json` (parmi d'autres types éventuels, avec ou sans paramètres comme `;q=0.9`, sans tenir compte de la casse), réponds avec `Content-Type: application/json` et ce corps :

```json
{
    "day_of_week": "Monday",
    "day_of_month": 10,
    "month": "April",
    "year": 2023,
    "hour": 20,
    "minute": 15,
    "second": 20
}
```

Sinon, réponds en texte, comme à l'étape 1.

## Évaluation

Les tests comptent pour la moitié de la note. Le reste porte sur la conception (horloge injectée, routeur, middleware générique, lecture correcte de l'en-tête `Accept`), la journalisation et la lisibilité.
