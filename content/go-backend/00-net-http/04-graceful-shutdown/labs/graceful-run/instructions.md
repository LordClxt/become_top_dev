# Arrêter Comptoir sans couper une commande

À chaque déploiement, la plateforme envoie `SIGTERM` à l'ancien processus. Le `main` de Comptoir annule alors un contexte (avec `signal.NotifyContext`) et appelle `Run`. Aujourd'hui, `Run` a trois défauts :

1. il renvoie `http: Server closed` lors d'un arrêt parfaitement normal, et `main` le journalise comme une erreur fatale ;
2. il rend la main **dès le début** de l'arrêt : `main` se termine, et les commandes en cours sont coupées net ;
3. si une requête dépasse le délai de grâce, rien ne se passe : le processus attend, puis la plateforme le tue.

Réécris `Run(ctx, srv, ln, grace)` :

- sers `srv` sur `ln` ; si `Serve` échoue tout seul (listener fermé…), renvoie son erreur aussitôt ;
- à l'annulation de `ctx`, lance `srv.Shutdown` avec un délai de `grace`, et **attends qu'il se termine** ;
- arrêt propre : renvoie `nil` ;
- délai dépassé : annule le contexte de toutes les requêtes restantes avec la cause `ErrShutdown`, ferme les connexions (`srv.Close`), puis renvoie une erreur qui enveloppe `context.DeadlineExceeded`.

Pour annuler les contextes de requête, donne au serveur un contexte de base à toi : le champ `srv.BaseContext`.
