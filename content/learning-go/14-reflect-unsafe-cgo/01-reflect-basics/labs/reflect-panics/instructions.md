# Débogage : la page d'administration qui panique

La page d'administration de Relay affiche l'état des workers avec quatre petites aides écrites par réflexion, dans `inspect.go`. Elles ont marché pendant la démo, avec une structure passée par valeur. Depuis la mise en production :

- la page plante dès qu'on lui passe un `*Worker` ;
- une vérification « cette valeur est-elle vide ? » plante sur un simple compteur ;
- le bouton « Réinitialiser » plante sur le premier worker ;
- et, plus grave, la clé d'API d'un client apparaît en clair dans les journaux, alors que son champ est marqué `secret:"true"`.

Les tests de ce lab attrapent les paniques et les transforment en échecs lisibles : lis le message de chacune, il dit exactement quelle règle de `reflect` a été violée.

## Ce que tu dois faire, dans `inspect.go`

Corrige les **quatre bugs**, un par fonction, sans changer les signatures :

- `Fields` doit accepter une structure **ou un pointeur** vers une structure, et renvoyer `nil` pour tout le reste, pointeur nil compris ;
- `IsNil` ne doit appeler `IsNil` de `reflect` que sur les kinds qui peuvent être nil ;
- `Reset` ne doit toucher qu'aux champs qu'il a le droit de modifier ;
- `Redact` doit masquer tout champ de **texte**, quel que soit le nom de son type.

Aucune correction ne demande plus de trois lignes.
