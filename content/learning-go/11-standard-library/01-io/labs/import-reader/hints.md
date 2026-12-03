## Hint 1
Dans `CountingReader.Read`, ajoute `n` à `N` **avant** de regarder l'erreur, puis renvoie les deux tels quels. C'est la règle de `io.Reader` : on traite les `n` octets, puis l'erreur.

## Hint 2
`bufio.NewReader(r)` a une méthode `Peek(2)` qui regarde sans consommer. Continue ensuite à lire **depuis le `bufio.Reader`**, pas depuis `r` : les octets regardés sont dans son tampon. `gzip.NewReader(br)` renvoie un `*gzip.Reader`, qui est un `io.ReadCloser` ; pour le texte, `io.NopCloser(br)` ajoute une méthode `Close` qui ne fait rien.

## Hint 3
Pour savoir si la source dépasse `max`, lis au plus `max+1` octets avec `&io.LimitedReader{R: r, N: max + 1}`. Après la lecture, son champ `N` dit combien il restait à lire : s'il vaut 0, la source a fourni plus de `max` octets. `bufio.Scanner` lit ligne par ligne ; n'oublie pas `sc.Err()` à la fin. Pour `Archive`, regarde `io.MultiWriter` et `io.Copy`.
