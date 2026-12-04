import { useState } from 'react'

export const id = 'gob-ch01-onion'

// Simulation des règles de Go : un middleware exécute son code « avant » puis appelle next ;
// son code « après » ne s'exécute que si next retourne normalement (sans defer, une panique
// le saute) ; un middleware qui ne rappelle pas next court-circuite la suite.
type Layer = 'Logger' | 'Recover' | 'Auth'

const ORDERS: { label: string; layers: Layer[] }[] = [
  { label: 'Logger, Recover, Auth', layers: ['Logger', 'Recover', 'Auth'] },
  { label: 'Recover, Logger, Auth', layers: ['Recover', 'Logger', 'Auth'] },
  { label: 'Logger, Auth (sans Recover)', layers: ['Logger', 'Auth'] },
]

type Ev = { depth: number; text: string; tone: '' | 'ok' | 'bad' | 'muted' }

class Panic {}

function simulate(layers: Layer[], token: boolean, panics: boolean) {
  const evs: Ev[] = []
  let status = 0
  let logged: string | null = null

  const run = (i: number): void => {
    const layer = layers[i]
    if (layer === undefined) {
      evs.push({ depth: i, text: 'handler', tone: '' })
      if (panics) {
        evs.push({ depth: i, text: 'panic("nil map")', tone: 'bad' })
        throw new Panic()
      }
      status = 200
      evs.push({ depth: i, text: 'écrit 200 et le corps', tone: 'ok' })
      return
    }
    evs.push({ depth: i, text: `→ ${layer}`, tone: '' })
    if (layer === 'Auth') {
      if (!token) {
        status = 401
        evs.push({ depth: i, text: 'Auth répond 401 et ne rappelle pas next : la suite ne s’exécute pas', tone: 'bad' })
        return
      }
      run(i + 1)
      evs.push({ depth: i, text: '← Auth', tone: 'muted' })
      return
    }
    if (layer === 'Recover') {
      try {
        run(i + 1)
        evs.push({ depth: i, text: '← Recover (rien à rattraper)', tone: 'muted' })
      } catch (e) {
        if (!(e instanceof Panic)) throw e
        status = 500
        evs.push({ depth: i, text: '← Recover rattrape la panique et répond 500', tone: 'ok' })
      }
      return
    }
    // Logger
    run(i + 1)
    logged = `status=${status}`
    evs.push({ depth: i, text: `← Logger écrit « ${logged} »`, tone: 'ok' })
  }

  let escaped = false
  try {
    run(0)
  } catch (e) {
    if (!(e instanceof Panic)) throw e
    escaped = true
  }
  return { evs, status, logged, escaped }
}

export default function MiddlewareOnion() {
  const [order, setOrder] = useState(0)
  const [token, setToken] = useState(true)
  const [panics, setPanics] = useState(false)
  const layers = ORDERS[order]?.layers ?? ['Logger', 'Recover', 'Auth']
  const res = simulate(layers, token, panics)

  const btn = (on: boolean) => `rounded border px-2 py-1 text-xs ${on ? 'border-accent bg-accent/10' : 'border-line'}`

  return (
    <div className="grid gap-4">
      <div className="grid gap-2">
        <div className="flex flex-wrap items-center gap-1 text-xs">
          <span className="text-muted">Chain(handler, …) :</span>
          {ORDERS.map((o, i) => (
            <button key={o.label} type="button" className={btn(i === order)} onClick={() => setOrder(i)}>
              {o.label}
            </button>
          ))}
        </div>
        <div className="flex flex-wrap gap-1">
          <button type="button" className={btn(token)} onClick={() => setToken(!token)}>
            jeton {token ? 'valide' : 'absent'}
          </button>
          <button type="button" className={btn(panics)} onClick={() => setPanics(!panics)}>
            le handler {panics ? 'panique' : 'réussit'}
          </button>
        </div>
      </div>

      <div className="grid gap-1 rounded border border-line p-2 font-code text-xs">
        {res.evs.map((e, i) => (
          <div
            key={i}
            style={{ paddingLeft: `${e.depth * 1.25}rem` }}
            className={e.tone === 'ok' ? 'text-pass' : e.tone === 'bad' ? 'text-fail' : e.tone === 'muted' ? 'text-muted' : ''}
          >
            {e.text}
          </div>
        ))}
        {res.escaped && (
          <div className="text-fail">la panique sort de la chaîne : le serveur coupe la connexion, sans 500</div>
        )}
      </div>

      <div className="grid gap-2 sm:grid-cols-2">
        <div className="rounded border border-accent bg-accent/10 p-2 text-xs">
          <div className="text-muted">Le client reçoit</div>
          <div className="font-code">{res.escaped ? 'une erreur réseau (EOF)' : `HTTP ${res.status}`}</div>
        </div>
        <div className="rounded border border-line p-2 text-xs">
          <div className="text-muted">Ligne de journal</div>
          <div className={`font-code ${res.logged ? '' : 'text-fail'}`}>{res.logged ?? 'aucune : le code après next a été sauté'}</div>
        </div>
      </div>
      <p className="text-xs text-muted">
        Le premier middleware listé est le plus à l'extérieur : il voit la requête en premier et la réponse en dernier. Une panique
        remonte la pile et saute le code « après next » de chaque couche, sauf celle qui la rattrape avec defer et recover.
      </p>
    </div>
  )
}
