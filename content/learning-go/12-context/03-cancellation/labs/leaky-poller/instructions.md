# Débogage : le poller qui ne s'arrête jamais (ou trop tôt)

Le poller de Relay interroge régulièrement une source de jobs prêts et publie leurs identifiants sur un canal. Depuis sa mise en production :

- en test, il ne publie parfois **rien du tout** ;
- après chaque arrêt, le nombre de goroutines du serveur **augmente** ;
- le consommateur `Drain` ne s'arrête pas pendant l'arrêt du service ;
- `Fetch` devrait signaler un arrêt normal avec `ErrStopped`, mais renvoie une erreur brute que la supervision prend pour une panne.

`poller.go` contient **quatre bugs**, tous liés au contexte. Les tests en isolent un chacun. Corrige-les sans changer les signatures.

Pour chaque bug, avant de corriger, écris en une phrase pourquoi le code se comporte ainsi : c'est le vrai but de l'exercice.
