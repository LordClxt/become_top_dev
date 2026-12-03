## Hint 1
Un décorateur est une struct qui garde l'interface enveloppée dans un champ, et dont la méthode `Read` ou `Write` appelle celle du champ en ajoutant son comportement. `WriteReport` : regarde où écrit `fmt.Println`.

## Hint 2
`CountingReader.Read` : appelle `c.r.Read(p)`, ajoute `n` au compteur **même quand err n'est pas nil** (un Reader peut renvoyer des octets et `io.EOF` dans le même appel), puis renvoie `n, err`. `UpperWriter.Write` : `bytes.ToUpper(p)` produit une nouvelle slice de même longueur. `PrefixWriter` a besoin d'un état : un booléen « je suis en début de ligne », vrai au départ.

## Hint 3
`PrefixWriter.Write` : parcours `p` octet par octet ; si tu es en début de ligne, écris d'abord le préfixe ; écris l'octet ; si c'est `'\n'`, repasse en début de ligne. Pour éviter un appel à `Write` par octet, accumule dans un `bytes.Buffer` local et écris-le une fois à la fin. Renvoie `len(p), nil` si l'écriture du dessous a réussi. Pour `WriteReport`, `fmt.Fprintf(w, "%s %s %v\n", …)`, et renvoie la première erreur d'écriture.
