import { useState } from 'react'

export const id = 'go-ch09-mvs'

// Versions publiées du module d dans cet exemple, de la plus ancienne à la plus récente.
const PUBLISHED = ['v1.1.0', 'v1.2.0', 'v1.2.3', 'v1.2.4', 'v1.3.0', 'v1.4.0-beta1']
const RELEASES = PUBLISHED.filter((v) => !v.includes('-'))
const DEPS = ['a', 'b', 'c'] as const
type Dep = (typeof DEPS)[number]

const rank = (v: string) => PUBLISHED.indexOf(v)

export default function MvsExplorer() {
  const [req, setReq] = useState<Record<Dep, string>>({ a: 'v1.1.0', b: 'v1.2.3', c: 'v1.2.0' })
  const [excluded, setExcluded] = useState<string[]>([])

  // MVS : la plus haute version demandée ; une exigence vers une version exclue est ignorée.
  const kept = DEPS.filter((d) => !excluded.includes(req[d]))
  const selected = kept.length === 0 ? null : kept.map((d) => req[d]).reduce((x, y) => (rank(y) > rank(x) ? y : x))
  const latest = [...RELEASES].reverse().find((v) => !excluded.includes(v)) ?? null

  const toggle = (v: string) => setExcluded((ex) => (ex.includes(v) ? ex.filter((x) => x !== v) : [...ex, v]))

  return (
    <div className="grid gap-4">
      <p className="text-xs text-muted">
        Ton module <span className="font-code">app</span> dépend de <span className="font-code">a</span>,{' '}
        <span className="font-code">b</span> et <span className="font-code">c</span>, qui dépendent tous de{' '}
        <span className="font-code">d</span>. Change ce que chaque <span className="font-code">go.mod</span> demande.
      </p>
      <div className="grid gap-3 sm:grid-cols-3">
        {DEPS.map((d) => (
          <label key={d} className="grid gap-1 rounded border border-line p-2 text-xs">
            <span className="font-code">{d}/go.mod : require d</span>
            <select
              className="rounded border border-line bg-ink p-1 font-code"
              value={req[d]}
              onChange={(e) => setReq({ ...req, [d]: e.target.value })}
            >
              {RELEASES.map((v) => (
                <option key={v} value={v}>
                  {v}
                </option>
              ))}
            </select>
            {excluded.includes(req[d]) && <span className="text-fail">exigence ignorée (version exclue)</span>}
          </label>
        ))}
      </div>
      <div className="grid gap-1 text-xs">
        <span>
          Versions publiées de <span className="font-code">d</span> (clique pour ajouter{' '}
          <span className="font-code">exclude</span> dans le go.mod de app) :
        </span>
        <div className="flex flex-wrap gap-2">
          {PUBLISHED.map((v) => {
            const isSel = v === selected
            const isEx = excluded.includes(v)
            return (
              <button
                key={v}
                type="button"
                onClick={() => toggle(v)}
                className={
                  'rounded border px-2 py-1 font-code ' +
                  (isSel ? 'border-accent bg-accent/10 ' : 'border-line ') +
                  (isEx ? 'text-fail line-through' : '')
                }
              >
                {v}
              </button>
            )
          })}
        </div>
      </div>
      <div className="grid gap-2 rounded border border-line p-3 text-sm">
        <div>
          <span className="text-muted">go list -m all → </span>
          {selected ? (
            <span className="font-code text-pass">d {selected}</span>
          ) : (
            <span className="text-fail">plus aucune exigence valide sur d</span>
          )}
        </div>
        <div className="text-xs text-muted">
          {selected
            ? `La plus haute des versions demandées${kept.length < DEPS.length ? ' encore valides' : ''}, pas la dernière publiée. Chaque module a demandé « au moins » sa version : ${selected} les satisfait tous.`
            : 'Toutes les exigences visent une version exclue : Go les ignore, sans passer à la version suivante. Si un package importe encore d, ajoute une autre version avec go get, comme le conseille le livre.'}
        </div>
        <div>
          <span className="text-muted">go get -u d → </span>
          <span className="font-code">{latest ? `d ${latest}` : '—'}</span>
          <span className="text-xs text-muted"> (dernière version finale : une pré-version comme v1.4.0-beta1 n'est jamais choisie seule)</span>
        </div>
      </div>
    </div>
  )
}
