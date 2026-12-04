# Tester les notifications sans réseau ni base

Quand un job se termine, Relay prévient ses abonnés par un webhook HTTP. Deux parties, toutes deux **correctes**, que tu ne modifies pas :

- `webhook.go` : `WebhookClient.Send` envoie un événement JSON en POST, et classe la réponse (2xx : succès ; 4xx : `ErrRejected` ; 5xx ou erreur réseau : `ErrUnavailable`) ;
- `service.go` : `Service.NotifyDone` lit les abonnés dans un `Store`, envoie un événement à chacun avec un `Sender`, puis marque le job comme notifié. Ses règles sont écrites au-dessus de la fonction.

Écris, dans `notify_test.go`, les tests qui éliminent les **16 mutants** du correcteur, sans base de données ni service externe.

## Ce que tu dois faire

1. **Le service, avec des stubs.** `StoreStub` est fourni : ses méthodes appellent des champs de type fonction, que chaque test remplit à sa façon. Écris `SenderStub` sur le même modèle. Avec eux, vérifie dans un test de table :
   - le nombre d'abonnés prévenus et l'erreur renvoyée ;
   - les événements envoyés (job, statut `done`, abonné) ;
   - si `MarkNotified` a été appelé ou non, selon que le webhook refuse (on continue) ou est indisponible (on s'arrête sans marquer) ;
   - les erreurs du stockage, à la lecture comme au marquage.
2. **Le client, avec `httptest.NewServer`.** Démarre un serveur de test dont le handler vérifie la méthode, le chemin, les en-têtes et le corps JSON reçus, puis répond le statut voulu. Passe `srv.URL` et `srv.Client()` au client. Couvre les statuts 200, 400, 500 et leurs voisins.
3. **Une panne réseau** : un serveur fermé (`srv.Close()` avant l'appel) doit donner `ErrUnavailable`.

## Un piège à éviter

Pour vérifier le corps JSON reçu par le serveur, ne le décode pas dans le type `Event` : si quelqu'un renomme une balise JSON, le client et ton test changeront ensemble, et rien n'échouera. Décode le **JSON brut**, dans une `map[string]string`, et vérifie les noms de champs attendus par le destinataire.
