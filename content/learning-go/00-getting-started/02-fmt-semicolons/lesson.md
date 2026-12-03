---
id: go-ch00-l02
title: "go fmt et la règle des points-virgules"
source: { chapter: 1, pages: "29-30" }
duration_min: 15
concepts:
  - id: go-fmt-standard
    label: "Un format unique imposé par go fmt"
  - id: go-semicolon-insertion
    label: "La règle d'insertion des points-virgules"
  - id: go-fmt-ast
    label: "gofmt réécrit l'arbre syntaxique, pas le texte"
glossary:
  - term: "gofmt / go fmt"
    definition: "Outil qui réécrit le code au format standard de Go : tabulations, espaces, alignements."
  - term: "lexer"
    definition: "Première étape du compilateur : découpe le texte source en tokens (mots-clés, identifiants, littéraux, opérateurs)."
  - term: "token"
    definition: "Plus petite unité de sens du code : func, main, (, 42, \"texte\"…"
  - term: "./..."
    definition: "Motif qui désigne le package courant et tous ses sous-dossiers."
  - term: "AST (arbre syntaxique)"
    definition: "Représentation du programme sous forme d'arbre : un fichier contient des déclarations, une fonction contient des instructions, etc. C'est ce que lisent le compilateur et les outils."
visuals: [go-ch00-semicolon-insertion]
labs: [go-ch00-l02-lab-semicolons]
xp: 25
checkpoints:
- id: c1
  type: code-output
  prompt: Une addition coupée sur trois lignes. Qu'affiche ce programme ?
  code: "total := 1 +\n\t2 +\n\t3\nfmt.Println(total)\n"
  answer: '6'
  explanation: 'Les deux premières lignes se terminent par +, qui n''est pas dans la liste : le lexer n''insère pas de point-virgule et l''expression continue. La dernière se termine par le littéral 3 : là, l''instruction se ferme. Pour couper une expression longue, on termine donc la ligne par l''opérateur.'
  concept: go-semicolon-insertion
- id: c2
  type: single
  prompt: Lequel de ces fragments compile ?
  choices:
  - '`total := 1` puis, à la ligne suivante, `+ 2`'
  - '`ports := []int{8080, 8443` puis `}` à la ligne suivante'
  - '`ports := []int{8080,` puis `8443,` puis `}` sur trois lignes'
  - '`if ok` puis `{` à la ligne suivante'
  answer: 2
  explanation: 'Après 1, 8443 ou ok (un littéral ou un identifiant en fin de ligne), le lexer insère un point-virgule et coupe l''instruction. Dans le troisième fragment, chaque ligne se termine par une virgule : aucun point-virgule n''est inséré. Le premier compile d''ailleurs en deux instructions, dont + 2 seule, refusée.'
  concept: go-semicolon-insertion
- id: c3
  type: single
  prompt: Pourquoi `gofmt` ne peut-il pas reformater un fichier où l'accolade de `func main()` est à la ligne ?
  choices:
  - Parce que gofmt ne touche jamais aux accolades
  - 'Parce que gofmt travaille sur l''arbre syntaxique : un fichier que le parser refuse n''a pas d''arbre à réimprimer'
  - Parce que ce style est accepté par le compilateur
  - Parce qu'il faudrait l'option -s
  answer: 1
  explanation: 'gofmt = go/parser (texte → AST) puis go/printer (AST → texte). Avec un point-virgule inséré après func main(), le parser échoue : il n''y a rien à reformater.'
  concept: go-fmt-ast
---

## Pourquoi c'est important

Dans la plupart des langages, chaque équipe débat de son style : tabulations ou espaces, accolade sur la même ligne ou la suivante. Go a tranché pour tout le monde. Résultat : tout code Go se ressemble, les revues parlent du fond, et les outils peuvent réécrire du code sans casser la mise en forme.

## Un seul format : `go fmt`

```bash
go fmt ./...
```

La commande reformate tous les fichiers du module (`./...` = ce dossier et tous ses sous-dossiers). Elle impose notamment :

- des **tabulations** pour l'indentation ;
- l'alignement des commentaires et des champs de struct ;
- les espaces autour des opérateurs, selon la priorité.

Selon Russ Cox, qui a dirigé le développement de Go, le but premier était l'**outillage** : un format unique rend simple l'écriture d'outils qui lisent et génèrent du code. La fin des débats de style est un bonus.

> **Habitude pro.** Configure ton éditeur pour formater à la sauvegarde (gopls le fait). Si tu dois reformater un vieux projet, fais-le dans un commit séparé, sans aucun changement de logique : sinon les vraies modifications sont noyées dans le bruit.

## La règle d'insertion des points-virgules

Go a besoin d'un point-virgule à la fin de chaque instruction, comme C ou Java. Mais **on ne les écrit jamais** : le lexer les ajoute en fin de ligne. Il insère un `;` si le dernier token de la ligne est :

- un **identifiant** (`x`, `main`, `int`, `float64`…) ;
- un **littéral** : nombre, string, rune (`42`, `"ok"`, `'a'`) ;
- l'un des mots-clés `break`, `continue`, `fallthrough`, `return` ;
- l'un des tokens `++`, `--`, `)`, `]`, `}`.

Sinon, la ligne continue sur la suivante. Essaie avec le visuel ci-dessous.

::visual{id="go-ch00-semicolon-insertion"}

::checkpoint{id="c1"}


### Pourquoi l'accolade reste sur la même ligne

```go
func main()
{
	fmt.Println("Bonjour")
}
```

La première ligne se termine par `)`, donc le lexer insère un point-virgule : le compilateur lit `func main();`, une déclaration sans corps. Il répond `syntax error: unexpected semicolon or newline before {`. `go fmt` ne peut pas réparer ça : le code n'est même pas analysable.

### Pourquoi la virgule finale est obligatoire

> **Au-delà du livre.** La même règle explique une autre habitude de Go :

```go
ports := []int{
	8080,
	8443, // virgule obligatoire
}
```

Sans la virgule après `8443`, la ligne finit par un littéral : un `;` est inséré au milieu de la liste, et la compilation échoue. Bonus : ajouter un élément ne modifie qu'une ligne dans le diff.

::checkpoint{id="c2"}


## Sous le capot : un booléen dans le lexer, un arbre dans gofmt

La règle des points-virgules n'est pas une heuristique floue. Dans le lexer du compilateur (`cmd/compile/internal/syntax/scanner.go`), c'est **un seul booléen**, `nlsemi`. Après chaque token, le lexer le met à vrai si le token fait partie de la liste vue plus haut (identifiant, littéral, `return`, `)`…), à faux sinon. Quand il rencontre un retour à la ligne, il regarde ce booléen : s'il est vrai, il produit un token `;`, sinon il ignore le retour à la ligne. Le package `go/scanner` de la bibliothèque standard, utilisé par les outils, fait exactement la même chose avec un champ `insertSemi`.

Conséquence : la décision se prend **avec un seul token de contexte**, le dernier de la ligne. Le lexer ne regarde jamais la ligne suivante. C'est pour ça que `func main()` suivi de `{` à la ligne ne peut pas « deviner » que tu voulais ouvrir le corps.

`gofmt` ne travaille pas non plus sur le texte. Il enchaîne trois étapes de la bibliothèque standard :

1. `go/parser` lit le fichier et construit son **AST**, l'arbre syntaxique (en passant par `go/scanner`) ;
2. l'arbre est éventuellement transformé (`gofmt -s` simplifie certaines écritures, `gofmt -r` applique une règle de réécriture) ;
3. `go/printer` réécrit l'arbre en texte, avec **une seule** façon possible d'afficher chaque nœud.

Trois choses en découlent :

- le résultat ne dépend que de l'arbre, jamais de ta mise en page d'origine : deux fichiers qui ont le même AST sortent identiques ;
- un fichier qui ne passe pas le parser ne peut pas être formaté, comme l'accolade à la ligne plus haut ;
- n'importe quel outil peut modifier l'arbre puis passer par `go/printer` : c'est ainsi que `goimports` ajoute les imports et que gopls renomme une fonction dans tout un projet, sans jamais casser la mise en forme.

> **Au-delà du livre.** Tu peux faire pareil dans tes propres outils : `go/format.Source(code)` renvoie le code formaté exactement comme gofmt. Les générateurs de code Go (`stringer`, `mockgen`…) l'appellent sur leur sortie.

::checkpoint{id="c3"}


> **Si tu viens de Java/Groovy.** Groovy rend déjà les `;` facultatifs, mais avec une analyse plus souple, qui regarde la ligne suivante. En Go, la règle est mécanique : seul le dernier token de la ligne compte. L'habitude Java de l'accolade à la ligne (style Allman) ne compile donc pas. Et pas de débat Checkstyle ou Spotless : `gofmt` n'a **aucune** option de style, tout le monde a le même.


## Pièges fréquents

- Mettre l'accolade ouvrante à la ligne : erreur de syntaxe, pas un problème de style.
- Couper une longue expression **après** un opérande : `total := a` puis `+ b` à la ligne suivante. Le `;` est inséré après `a`. Coupe **après l'opérateur** : `total := a +`.
- Oublier la virgule finale dans un littéral sur plusieurs lignes.
- Committer du code non formaté : la CI de la plupart des projets Go refuse ce qui n'est pas passé par `gofmt`.

## À retenir

- `go fmt ./...` impose le format standard : on ne discute plus de style.
- Le lexer insère un `;` après un identifiant, un littéral, `break`/`continue`/`fallthrough`/`return`, ou `++ -- ) ] }` en fin de ligne.
- D'où : accolade ouvrante sur la même ligne, virgule finale dans les listes sur plusieurs lignes, coupure après l'opérateur.
- Le lexer décide avec un seul booléen et le dernier token de la ligne. gofmt parse le code en AST puis le réimprime : un code qui ne parse pas ne se formate pas.

## Pour aller plus loin

- [Effective Go, Formatting](https://go.dev/doc/effective_go#formatting) et [Semicolons](https://go.dev/doc/effective_go#semicolons) : la règle racontée par l'équipe Go.
- [La spécification, section Semicolons](https://go.dev/ref/spec#Semicolons) : les deux règles exactes, en dix lignes.
