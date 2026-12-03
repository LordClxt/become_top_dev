## Hint 1
Il y a deux symptômes distincts dans `relaydev(go1.27.2)` : la **présentation** de la ligne, et la **valeur** de la version. Commence par le test qui ne construit pas de binaire.

## Hint 2
La présentation : relis la règle d'espacement de `fmt.Sprint` quand tous les arguments sont des strings. La valeur : `-X` a deux exigences sur sa cible (leçon 1, « Sous le capot ») et il ne signale rien quand l'une d'elles n'est pas remplie. Vérifie les deux, des deux côtés : dans le Makefile et dans le code.

## Hint 3
Trois corrections : `Sprintf("relay %s (%s)", …)` au lieu de `Sprint` ; `var Version` au lieu de `const Version` ; dans `LDFLAGS`, le chemin d'import complet du package qui contient la variable (le module s'appelle `lab`), pas `main`.
