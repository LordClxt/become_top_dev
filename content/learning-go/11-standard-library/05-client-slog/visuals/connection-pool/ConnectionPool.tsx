import { useState } from 'react'

export const id = 'go-ch11-connection-pool'

type Action = 'read-close' | 'close' | 'nothing'
type Size = 'small' | 'medium' | 'big'

const SIZES: Record<Size, { label: string; bytes: number }> = {
  small: { label: '2 Ko', bytes: 2_000 },
  medium: { label: '100 Ko', bytes: 100_000 },
  big: { label: '1 Mo', bytes: 1 << 20 },
}

const ACTIONS: Record<Action, string> = {
  'read-close': 'json.NewDecoder(res.Body).Decode(&s) puis defer res.Body.Close()',
  close: 'defer res.Body.Close() sans lire le corps',
  nothing: 'ni lecture complète, ni Close',
}

// Limite lue par Close dans net/http/transport.go (Go 1.27) : maxPostCloseReadBytes = 256 << 10.
const DRAIN_LIMIT = 256 << 10
const REQUESTS = 10

type Conn = { id: number; state: 'idle' | 'busy' | 'closed'; uses: number[] }

function simulate(action: Action, bytes: number) {
  const conns: Conn[] = []
  const events: string[] = []
  for (let r = 1; r <= REQUESTS; r++) {
    let conn = conns.find((c) => c.state === 'idle')
    if (conn) {
      events.push(`requête ${r} : réutilise la connexion ${conn.id}`)
    } else {
      conn = { id: conns.length + 1, state: 'idle', uses: [] }
      conns.push(conn)
      events.push(`requête ${r} : ouvre la connexion ${conn.id}`)
    }
    conn.uses.push(r)
    if (action === 'read-close') {
      conn.state = 'idle'
    } else if (action === 'close') {
      if (bytes <= DRAIN_LIMIT) {
        conn.state = 'idle'
      } else {
        conn.state = 'closed'
        events.push(`  Close : plus de 256 Kio restants, la connexion ${conn.id} est fermée`)
      }
    } else {
      conn.state = 'busy'
    }
  }
  return { conns, events }
}

export default function ConnectionPool() {
  const [action, setAction] = useState<Action>('read-close')
  const [size, setSize] = useState<Size>('small')
  const { conns, events } = simulate(action, SIZES[size].bytes)
  const busy = conns.filter((c) => c.state === 'busy').length

  const color = (s: Conn['state']) =>
    s === 'idle' ? 'border-accent bg-accent/10' : s === 'busy' ? 'border-fail text-fail' : 'border-line text-muted'

  return (
    <div className="grid gap-4">
      <div className="grid gap-3 sm:grid-cols-2">
        <fieldset className="grid gap-1 text-xs">
          <legend className="mb-1 text-muted">Après chaque client.Do, le code fait :</legend>
          {(Object.keys(ACTIONS) as Action[]).map((a) => (
            <label key={a} className="flex items-start gap-2">
              <input type="radio" name="action" checked={action === a} onChange={() => setAction(a)} />
              <span className="font-code">{ACTIONS[a]}</span>
            </label>
          ))}
        </fieldset>
        <fieldset className="grid content-start gap-1 text-xs">
          <legend className="mb-1 text-muted">Taille du corps de chaque réponse :</legend>
          {(Object.keys(SIZES) as Size[]).map((s) => (
            <label key={s} className="flex items-center gap-2">
              <input type="radio" name="size" checked={size === s} onChange={() => setSize(s)} />
              {SIZES[s].label}
            </label>
          ))}
        </fieldset>
      </div>

      <div className="flex flex-wrap gap-2">
        {conns.map((c) => (
          <div key={c.id} className={`rounded border px-2 py-1 text-xs ${color(c.state)}`}>
            <div className="font-code">conn {c.id}</div>
            <div>{c.state === 'idle' ? 'libre, dans le pool' : c.state === 'busy' ? 'bloquée' : 'fermée'}</div>
            <div className="text-muted">requêtes {c.uses.join(', ')}</div>
          </div>
        ))}
      </div>

      <div className="rounded border border-line p-3 text-sm">
        {REQUESTS} requêtes, <span className="font-code">{conns.length}</span> connexion{conns.length > 1 ? 's' : ''}{' '}
        ouverte{conns.length > 1 ? 's' : ''}.{' '}
        {busy > 0 ? (
          <span className="text-fail">
            {busy} connexions restent bloquées, avec {busy * 2} goroutines côté client, jusqu’à la fin du programme.
          </span>
        ) : conns.length === 1 ? (
          <span className="text-pass">Une seule connexion, réutilisée à chaque fois.</span>
        ) : (
          <span>Aucune fuite, mais une nouvelle connexion TCP à chaque requête : plus lent.</span>
        )}
      </div>

      <details className="text-xs">
        <summary className="cursor-pointer text-muted">Déroulé</summary>
        <ol className="mt-1 grid gap-0.5 font-code">
          {events.map((e, i) => (
            <li key={i}>{e}</li>
          ))}
        </ol>
      </details>
      <p className="text-xs text-muted">
        Modèle simplifié de mesures faites avec Go 1.27. En réalité, avec des corps de 1 Mio fermés sans lecture, 20
        requêtes ont ouvert 18 connexions, pas 20 : le modèle ne reproduit pas ce détail. La limite de 256 Kio
        lue par Close vient de net/http/transport.go.
      </p>
    </div>
  )
}
