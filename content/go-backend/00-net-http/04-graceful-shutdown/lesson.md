---
id: gob-ch00-l04
title: "L'arrêt gracieux : déployer sans couper une requête"
source: { book: go-docs, chapter: 1, pages: "#Server.Shutdown", url: "https://pkg.go.dev/net/http#Server.Shutdown" }
duration_min: 40
concepts:
  - id: gob-ch00-shutdown
    label: "Server.Shutdown ferme les listeners, ferme les connexions inactives, puis attend que les connexions actives finissent leur requête ; il ne gère pas les connexions détournées (WebSocket), à prévenir avec RegisterOnShutdown"
  - id: gob-ch00-shutdown-wait
    label: "Serve et ListenAndServe rendent http.ErrServerClosed dès le début de Shutdown : ce n'est pas une erreur, et main doit attendre le retour de Shutdown, sinon les requêtes en cours sont coupées"
  - id: gob-ch00-shutdown-force
    label: "Si le contexte de Shutdown expire, il rend DeadlineExceeded sans rien fermer : il faut alors annuler les contextes des requêtes (BaseContext) et appeler Close, avant que la plateforme n'envoie SIGKILL"
  - id: gob-ch00-signals
    label: "signal.NotifyContext transforme SIGTERM et Ctrl+C en annulation de contexte ; le délai de grâce doit être plus court que celui de la plateforme (10 s pour docker stop, 30 s par défaut dans Kubernetes)"
glossary:
  - term: "arrêt gracieux"
    definition: "Arrêt d'un serveur qui refuse les nouvelles connexions mais laisse les requêtes en cours se terminer, dans un délai borné."
  - term: "SIGTERM"
    definition: "Signal Unix qui demande poliment à un processus de s'arrêter. Il peut être intercepté. SIGKILL, envoyé ensuite si le processus ne s'arrête pas, ne peut pas l'être."
  - term: "délai de grâce"
    definition: "Temps accordé aux requêtes en cours pour se terminer pendant l'arrêt."
  - term: "connexion détournée (hijacked)"
    definition: "Connexion que le handler a reprise au serveur HTTP avec Hijack, par exemple pour un WebSocket. Le serveur ne la suit plus."
visuals: [gob-ch00-shutdown-timeline]
labs: [gob-ch00-l04-lab-graceful-run]
xp: 60
checkpoints:
  - id: c1
    type: code-output
    prompt: "Une requête de 600 ms est en cours quand l'arrêt commence. Dans quel ordre les lignes s'affichent-elles ?"
    code: |
      package main

      import (
      	"context"
      	"fmt"
      	"io"
      	"net"
      	"net/http"
      	"time"
      )

      func main() {
      	ln, _ := net.Listen("tcp", "127.0.0.1:0")
      	srv := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
      		time.Sleep(600 * time.Millisecond)
      		io.WriteString(w, "commande enregistrée")
      		fmt.Println("handler : fini")
      	})}
      	served := make(chan error, 1)
      	go func() { served <- srv.Serve(ln) }()

      	got := make(chan string, 1)
      	go func() {
      		resp, err := http.Get("http://" + ln.Addr().String())
      		if err != nil {
      			got <- "client : " + err.Error()
      			return
      		}
      		b, _ := io.ReadAll(resp.Body)
      		got <- "client : " + string(b)
      	}()
      	time.Sleep(100 * time.Millisecond)

      	shut := make(chan error, 1)
      	go func() { shut <- srv.Shutdown(context.Background()) }()
      	fmt.Println("Serve :", <-served)
      	fmt.Println("Shutdown :", <-shut)
      	fmt.Println(<-got)
      }
    answer: "Serve : http: Server closed\nhandler : fini\nShutdown : <nil>\nclient : commande enregistrée"
    explanation: "Serve rend http.ErrServerClosed dès l'appel à Shutdown, alors que la requête tourne encore. Shutdown, lui, attend la fin du handler, puis la fermeture de la connexion. Si main s'était arrêté après la première ligne, le client aurait reçu une erreur. Vérifié avec Go 1.27."
    concept: gob-ch00-shutdown-wait
  - id: c2
    type: single
    prompt: "Pendant un Shutdown, un client keep-alive a une connexion ouverte mais aucune requête en cours. Que lui arrive-t-il ?"
    choices:
      - "Elle reste ouverte jusqu'à son IdleTimeout"
      - "Elle est fermée tout de suite"
      - "Elle reçoit une réponse 503"
      - "Shutdown attend qu'elle envoie une requête"
    answer: 1
    explanation: "Shutdown ferme les listeners, puis les connexions inactives, puis attend les actives. Dans notre essai, la connexion inactive recevait EOF à t = 0. Le client Go rouvrira une connexion… vers le nouveau serveur."
    concept: gob-ch00-shutdown
  - id: c3
    type: single
    prompt: "`srv.Shutdown(ctx)` avec un délai de 5 s rend `context.DeadlineExceeded` : une requête tourne encore. Dans quel état est-elle ?"
    choices:
      - "Annulée : Shutdown a fermé sa connexion"
      - "Toujours en cours : Shutdown n'a rien fermé ni annulé ; il faut appeler Close, et annuler le contexte si le handler doit s'arrêter proprement"
      - "Terminée avec un 503"
      - "Mise en pause"
    answer: 1
    explanation: "Dans notre essai, avec un délai de 200 ms et une requête de 600 ms, Shutdown rendait DeadlineExceeded à 300 ms, et la requête se terminait quand même à 600 ms, contexte intact. C'est le processus qui, en sortant, la coupe. Pour décider toi-même : annule le contexte de base, puis Close."
    concept: gob-ch00-shutdown-force
  - id: c4
    type: multiple
    prompt: "Comptoir tourne dans Docker avec `CMD [\"/app/comptoir\"]` et un délai de grâce de 20 s. Lesquelles de ces affirmations sont vraies ?"
    choices:
      - "docker stop envoie SIGTERM, attend 10 s par défaut, puis envoie SIGKILL"
      - "Avec un délai de grâce de 20 s, une requête longue sera tuée par SIGKILL avant la fin du délai"
      - "Avec la forme shell CMD /app/comptoir, c'est /bin/sh qui reçoit SIGTERM, et il ne le transmet pas forcément"
      - "SIGKILL peut être intercepté par signal.NotifyContext"
    answer: [0, 1, 2]
    explanation: "Le délai de grâce de l'application doit être plus court que celui de la plateforme (docker stop -t, terminationGracePeriodSeconds dans Kubernetes). La forme exec de CMD (tableau JSON) fait de ton binaire le processus 1, qui reçoit le signal. SIGKILL ne s'intercepte pas."
    concept: gob-ch00-signals
---

## Le déploiement qui perdait des commandes

Comptoir se déploie dix fois par jour. À chaque fois, une poignée de clients reçoit une erreur réseau au moment de valider sa commande, et certaines commandes sont enregistrées en base sans que le client le sache : il réessaie, et paie deux fois.

Le `main` ressemblait à ceci :

```go
func main() {
	srv := &http.Server{Addr: ":8080", Handler: routes()}
	log.Fatal(srv.ListenAndServe())
}
```

Au déploiement, la plateforme envoie **SIGTERM** à l'ancien processus. Sans gestion du signal, Go applique le comportement par défaut : le processus s'arrête tout de suite, au milieu des requêtes. L'**arrêt gracieux** règle ce problème : refuser les nouvelles connexions, laisser finir celles en cours, puis sortir.

## Shutdown

`net/http` fournit l'arrêt gracieux depuis Go 1.8. La documentation de `Server.Shutdown` décrit son fonctionnement en trois étapes : « Shutdown works by first closing all open listeners, then closing all idle connections, and then waiting indefinitely for connections to return to idle and then shut down. »

1. **Fermer les listeners.** Un nouveau client reçoit « connection refused ». Derrière un répartiteur de charge, il est dirigé vers une autre instance.
2. **Fermer les connexions inactives.** Une connexion keep-alive qui attend sa prochaine requête est fermée tout de suite.
3. **Attendre les connexions actives.** Chacune finit sa requête, envoie sa réponse, puis est fermée au lieu de rester ouverte en keep-alive.

« Indefinitely » est le mot important : sans échéance dans son contexte, `Shutdown` attend aussi longtemps qu'une requête dure. Avec une échéance, il rend `ctx.Err()` quand elle passe.

::visual{id="gob-ch00-shutdown-timeline"}

::checkpoint{id="c2"}

## Le piège : ErrServerClosed

La même documentation prévient : « When Shutdown is called, Serve, ServeTLS, ListenAndServe, and ListenAndServeTLS immediately return ErrServerClosed. Make sure the program doesn't exit and waits instead for Shutdown to return. »

Deux bugs découlent de cette phrase. Le premier : traiter `http.ErrServerClosed` comme une erreur, avec `log.Fatal` qui sort aussitôt. Le second, plus sournois : un `main` qui lance `Shutdown` dans une goroutine et se termine quand `ListenAndServe` rend la main.

```go
go func() {
	<-ctx.Done()
	srv.Shutdown(context.Background())
}()
if err := srv.ListenAndServe(); err != http.ErrServerClosed {
	log.Fatal(err)
}
// main se termine ici… pendant que Shutdown attend encore les requêtes
```

::checkpoint{id="c1"}

## Recevoir le signal

`signal.NotifyContext` (Go 1.16) transforme un signal en annulation de contexte :

```go
func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	srv := &http.Server{Addr: ":8080", Handler: routes(), ReadHeaderTimeout: 5 * time.Second}
	served := make(chan error, 1)
	go func() { served <- srv.ListenAndServe() }()

	select {
	case err := <-served:
		log.Fatal(err) // le port est pris, par exemple
	case <-ctx.Done():
	}
	stop() // un second Ctrl+C arrête le processus tout de suite

	sctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	if err := srv.Shutdown(sctx); err != nil {
		log.Printf("arrêt forcé : %v", err)
		srv.Close()
	}
}
```

Trois détails comptent :

- **Le contexte de `Shutdown` part de `context.Background()`**, pas de `ctx` : celui-ci est déjà annulé, et `Shutdown` rendrait la main tout de suite.
- **`stop()` après le premier signal** rend aux signaux leur comportement par défaut : un second Ctrl+C tue le processus, pratique quand un arrêt bloque.
- **`main` attend le retour de `Shutdown`**, pas celui de `ListenAndServe`.

## Quand le délai est dépassé

Une requête d'export de trois minutes ne finira pas dans les 20 secondes. `Shutdown` rend alors `context.DeadlineExceeded`, et c'est tout : il ne ferme rien et n'annule aucun contexte. Dans notre essai, la requête continuait après le retour de `Shutdown`, avec un contexte intact.

::checkpoint{id="c3"}

Pour reprendre la main proprement :

1. donner au serveur un **contexte de base** à toi, avec `srv.BaseContext`. Chaque `r.Context()` en dérive ;
2. à l'échéance, **annuler ce contexte** : les handlers qui l'écoutent (requêtes SQL, appels HTTP) s'arrêtent et peuvent journaliser une cause précise avec `context.WithCancelCause` ;
3. appeler **`srv.Close()`**, qui ferme toutes les connexions.

Le lab de cette leçon écrit cette fonction `Run`.

## Ce que Shutdown ne voit pas

**Les connexions détournées.** Un WebSocket reprend sa connexion avec `Hijack` : le serveur ne la suit plus, et `Shutdown` ne l'attend pas. `srv.RegisterOnShutdown(f)` enregistre une fonction appelée au début de l'arrêt, pour prévenir ces connexions.

**Le travail en arrière-plan.** Une goroutine lancée par un handler, un consommateur de file ou une tâche planifiée ne sont pas des connexions. Il faut les arrêter toi-même, après le serveur et avant de fermer la base de données. L'ordre complet : arrêter d'accepter, finir les requêtes, arrêter les workers, vider les journaux et les traces, fermer la base.

**Le répartiteur de charge.** Entre le SIGTERM et le moment où le répartiteur cesse d'envoyer du trafic, quelques requêtes peuvent encore arriver. Dans Kubernetes, beaucoup d'équipes font échouer la sonde de disponibilité (readiness) puis attendent quelques secondes avant `Shutdown`.

## Le délai de la plateforme

Ton délai de grâce doit être **plus court** que celui de la plateforme, sinon SIGKILL arrive d'abord. `docker stop` attend 10 secondes par défaut (option `-t`) ; Kubernetes, 30 secondes (`terminationGracePeriodSeconds`).

Dans Docker, écris `CMD` sous **forme exec** : `CMD ["/app/comptoir"]`. Avec la forme shell, `CMD /app/comptoir`, ton binaire peut tourner sous `/bin/sh -c`, et c'est le shell, processus 1, qui reçoit SIGTERM sans forcément le transmettre.

::checkpoint{id="c4"}

> **Si tu viens de Java/Groovy :** Spring Boot active l'arrêt gracieux par défaut depuis la version 3.4 (`server.shutdown=graceful`, délai `spring.lifecycle.timeout-per-shutdown-phase`, 30 s par défaut). Tomcat cesse d'accepter, laisse finir les requêtes, puis le contexte Spring détruit les beans dans l'ordre inverse de leurs dépendances. En Go, rien n'est automatique : c'est ton `main` qui reçoit le signal, appelle `Shutdown`, puis arrête les workers et ferme la base, dans l'ordre que tu écris.

> **Dans Laravel Go :** le framework fait cet arrêt pour toi, avec les mêmes étapes : « When your process manager stops the old server with SIGTERM (or when you press Ctrl+C), Laravel stops accepting new connections and gives the requests in progress time to finish. The server waits up to 20 seconds. » Le délai se règle avec `SERVER_SHUTDOWN_TIMEOUT`, que la documentation conseille de fixer « a little below the time your process manager waits before it kills the process, so the server exits on its own first ». À l'échéance, il fait ce que ton `Run` fera dans le lab : « If a request is still running when the limit runs out, Laravel cancels the request's context and answers with a 503. » Il ferme aussi les flux d'événements tout de suite, pour que les navigateurs se reconnectent au nouveau serveur, et arrête ses tâches planifiées. Source : [Deployment](https://laravel.com/go/docs/deployment), section Stopping gracefully. Documentation 0.x consultée le 3 décembre 2026.

## Pièges fréquents

- **`log.Fatal(srv.ListenAndServe())`** : `ErrServerClosed` devient une sortie en erreur, sans attendre les requêtes.
- **Sortir de `main` quand `Serve` rend la main**, au lieu d'attendre `Shutdown`.
- **Passer à `Shutdown` le contexte déjà annulé par le signal.**
- **Pas d'échéance du tout** : `Shutdown` attend la plus longue requête, puis SIGKILL tranche.
- **Un délai de grâce plus long que celui de la plateforme.**
- **`CMD` en forme shell dans le Dockerfile.**
- **Oublier les workers et les WebSockets**, que `Shutdown` ne voit pas.

## À retenir

- `Shutdown` : fermer les listeners, fermer les connexions inactives, attendre les actives.
- `ErrServerClosed` n'est pas une erreur ; c'est le retour de `Shutdown` qu'on attend.
- `signal.NotifyContext` pour SIGTERM, `context.Background()` pour le délai de `Shutdown`.
- À l'échéance : annuler le contexte de base, puis `Close`.
- Un délai plus court que celui de la plateforme, et un binaire en processus 1.

## Pour aller plus loin

- [Server.Shutdown](https://pkg.go.dev/net/http#Server.Shutdown) et [Server.RegisterOnShutdown](https://pkg.go.dev/net/http#Server.RegisterOnShutdown)
- [signal.NotifyContext](https://pkg.go.dev/os/signal#NotifyContext)
- [docker container stop](https://docs.docker.com/reference/cli/docker/container/stop/)
- [Kubernetes : la fin de vie d'un pod](https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle/#pod-termination)

> **Source :** documentation de Go 1.27, paquets `net/http` (`Server.Shutdown`, `Server.Close`, `Server.BaseContext`) et `os/signal` ; documentation 0.x de Laravel Go, page Deployment.
