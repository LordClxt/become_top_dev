# Débogage : les en-têtes qui n'arrivent jamais

Le front de Comptoir signale quatre problèmes avec les handlers de commandes :

1. après `POST /orders`, le navigateur ne trouve pas l'en-tête `Location` et lit le JSON comme du texte ;
2. l'en-tête `Server-Timing`, censé afficher la durée dans les outils du navigateur, n'apparaît jamais ;
3. un JSON invalide renvoie **deux** messages d'erreur collés, et le journal du serveur affiche `http: superfluous response.WriteHeader call` ;
4. `GET /orders?id=42` (commande inconnue) répond **200**, et les commandes trouvées sont mises en cache malgré `Cache-Control: no-store`.

Pourtant, le test du dépôt, `recorder_test.go`, passe. Commence par comprendre pourquoi il ment, puis corrige `orders.go`.

Les tests cachés lancent un vrai serveur et lisent la réponse comme un client. Les réponses attendues : `201` avec `Location: /orders/<id>`, `Content-Type: application/json` et `Server-Timing: app;dur=<millisecondes avec 3 décimales>` ; `400 invalid JSON` seul ; `404 order not found`.

Bonus : corrige aussi `recorder_test.go` pour qu'il échoue sur le code d'origine.
