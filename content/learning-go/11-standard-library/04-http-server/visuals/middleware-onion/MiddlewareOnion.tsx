import { useState } from 'react'

export const id = 'go-ch11-middleware-onion'

type Name = 'RequestID' | 'AccessLog' | 'Auth' | 'Recover'
type Res = { status: number | null; body: string }
type Step = { depth: number; text: string; kind: 'in' | 'out' | 'stop' | 'panic' | 'log' }

const ALL: Name[] = ['RequestID', 'AccessLog', 'Auth', 'Recover']

class Panic {
  constructor(public value: string) {}
}

// Simule Chain(handler, order...) : le premier middleware est le plus extérieur.
function run(order: Name[], token: boolean, panics: boolean) {
  const steps: Step[] = []
  const res: Res = { status: null, body: '' }
  let id = ''
  const write = (status: number, body: string) => {
    if (res.status === null) res.status = status
    res.body += body
  }
  const call = (i: number): void => {
    const depth = i
    if (i === order.length) {
      steps.push({ depth, text: 'handler', kind: 'in' })
      if (panics) {
        steps.push({ depth, text: 'panic: assignment to entry in nil map', kind: 'panic' })
        throw new Panic('assignment to entry in nil map')
      }
      write(200, '{"id":"j1"}')
      return
    }
    const name = order[i]
    steps.push({ depth, text: `${name} : avant`, kind: 'in' })
    switch (name) {
      case 'RequestID':
        id = 'r-42'
        call(i + 1)
        break
      case 'Auth':
        if (!token) {
          write(401, 'unauthorized')
          steps.push({ depth, text: 'Auth : 401, pas d’appel à next', kind: 'stop' })
          return
        }
        call(i + 1)
        break
      case 'AccessLog':
        call(i + 1) // une panique traverse sans exécuter la suite
        steps.push({
          depth,
          text: `AccessLog : journal status=${res.status ?? 200}${id ? ' request_id=' + id : ' request_id=""'}`,
          kind: 'log',
        })
        break
      case 'Recover':
        try {
          call(i + 1)
        } catch (e) {
          if (!(e instanceof Panic)) throw e
          steps.push({ depth, text: `Recover : rattrape « ${e.value} », répond 500`, kind: 'stop' })
          write(500, '{"error":"internal error"}')
        }
        break
    }
    steps.push({ depth, text: `${name} : après`, kind: 'out' })
  }
  let crashed = false
  try {
    call(0)
  } catch {
    crashed = true
  }
  return { steps, res, crashed }
}

export default function MiddlewareOnion() {
  const [order, setOrder] = useState<Name[]>(ALL)
  const [token, setToken] = useState(true)
  const [panics, setPanics] = useState(false)
  const [enabled, setEnabled] = useState<Record<Name, boolean>>({ RequestID: true, AccessLog: true, Auth: true, Recover: true })

  const active = order.filter((n) => enabled[n])
  const { steps, res, crashed } = run(active, token, panics)

  const move = (i: number, d: number) => {
    const j = i + d
    if (j < 0 || j >= order.length) return
    const next = [...order]
    next.splice(j, 0, ...next.splice(i, 1))
    setOrder(next)
  }

  const color = (k: Step['kind']) =>
    k === 'panic' ? 'text-fail' : k === 'stop' ? 'text-accent' : k === 'log' ? 'text-pass' : ''

  return (
    <div className="grid gap-4">
      <div className="grid gap-3 sm:grid-cols-2">
        <div className="grid gap-1">
          <span className="text-xs text-muted">Chain(handler, …) : du plus extérieur au plus intérieur</span>
          {order.map((n, i) => (
            <div key={n} className="flex items-center gap-2 rounded border border-line px-2 py-1 text-xs">
              <input
                type="checkbox"
                checked={enabled[n]}
                onChange={(e) => setEnabled({ ...enabled, [n]: e.target.checked })}
                aria-label={`activer ${n}`}
              />
              <span className="flex-1 font-code">{n}</span>
              <button type="button" className="rounded border border-line px-1" onClick={() => move(i, -1)}>
                ↑
              </button>
              <button type="button" className="rounded border border-line px-1" onClick={() => move(i, 1)}>
                ↓
              </button>
            </div>
          ))}
        </div>
        <div className="grid content-start gap-2 text-xs">
          <label className="flex items-center gap-2">
            <input type="checkbox" checked={token} onChange={(e) => setToken(e.target.checked)} />
            la requête a un jeton valide
          </label>
          <label className="flex items-center gap-2">
            <input type="checkbox" checked={panics} onChange={(e) => setPanics(e.target.checked)} />
            le handler panique
          </label>
        </div>
      </div>

      <ol className="grid gap-0.5 rounded border border-line p-3 font-code text-xs">
        {steps.map((s, i) => (
          <li key={i} className={color(s.kind)} style={{ paddingLeft: `${s.depth * 1.25}rem` }}>
            {s.kind === 'out' ? '↩ ' : s.kind === 'in' ? '→ ' : '• '}
            {s.text}
          </li>
        ))}
      </ol>

      <div className="rounded border border-line p-3 text-sm">
        {crashed ? (
          <span className="text-fail">
            Personne n’a rattrapé la panique : le serveur net/http journalise « http: panic serving … » et ferme la
            connexion. Le client ne reçoit aucune réponse.
          </span>
        ) : (
          <span>
            Réponse : <span className="font-code text-pass">{res.status ?? 200}</span>{' '}
            <span className="font-code">{res.body || '(corps vide)'}</span>
          </span>
        )}
      </div>
      <p className="text-xs text-muted">
        À essayer : mets Recover en premier et fais paniquer le handler. AccessLog ne journalise plus rien, car la
        panique le traverse avant d’être rattrapée. Mets Auth avant AccessLog : les requêtes refusées disparaissent du
        journal.
      </p>
    </div>
  )
}
