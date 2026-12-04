import { useState } from 'react'

export const id = 'go-ch13-bench-ramp'

// Reproduit la règle de testing.B (Go 1.27) : prévoir n à partir du tour précédent,
// avec 20 % de marge, au plus 100 fois le tour précédent, au moins un de plus.
function ramp(nsPerOp: number, setupMs: number, goalMs: number): { n: number; ms: number }[] {
  const goal = goalMs * 1e6
  const rounds: { n: number; ms: number }[] = []
  let n = 1
  for (let guard = 0; guard < 20; guard++) {
    const ns = n * nsPerOp
    rounds.push({ n, ms: (ns + setupMs * 1e6) / 1e6 })
    if (ns >= goal || n >= 1e9) break
    let next = Math.floor((goal * n) / Math.max(ns, 1))
    next += Math.floor(next / 5)
    next = Math.min(next, 100 * n)
    next = Math.max(next, n + 1)
    next = Math.min(next, 1e9)
    n = next
  }
  return rounds
}

const COSTS = [10, 100, 1000, 10_000, 100_000, 1_000_000, 10_000_000]

function fmtNs(ns: number) {
  if (ns >= 1e6) return `${ns / 1e6} ms`
  if (ns >= 1e3) return `${ns / 1e3} µs`
  return `${ns} ns`
}

export default function BenchRamp() {
  const [costIdx, setCostIdx] = useState(2)
  const [goalMs, setGoalMs] = useState(1000)
  const [setupMs, setSetupMs] = useState(0)
  const [loop, setLoop] = useState(false)

  const cost = COSTS[costIdx] ?? 1000
  const rounds = ramp(cost, loop ? 0 : setupMs, goalMs)
  const last = rounds[rounds.length - 1] ?? { n: 1, ms: 0 }
  const calls = loop ? 1 : rounds.length
  const total = loop ? last.ms + setupMs + rounds.slice(0, -1).reduce((s, r) => s + r.ms, 0) : rounds.reduce((s, r) => s + r.ms, 0)
  const maxN = Math.max(...rounds.map((r) => r.n))

  return (
    <div className="grid gap-4">
      <div className="grid gap-3 sm:grid-cols-3">
        <label className="grid gap-1 text-xs">
          <span className="text-muted">Coût d'une opération : {fmtNs(cost)}</span>
          <input type="range" min={0} max={COSTS.length - 1} value={costIdx} onChange={(e) => setCostIdx(Number(e.target.value))} />
        </label>
        <label className="grid gap-1 text-xs">
          <span className="text-muted">-benchtime : {goalMs} ms</span>
          <input type="range" min={100} max={3000} step={100} value={goalMs} onChange={(e) => setGoalMs(Number(e.target.value))} />
        </label>
        <label className="grid gap-1 text-xs">
          <span className="text-muted">Préparation avant la boucle : {setupMs} ms</span>
          <input type="range" min={0} max={500} step={50} value={setupMs} onChange={(e) => setSetupMs(Number(e.target.value))} />
        </label>
      </div>
      <label className="flex items-center gap-2 text-xs">
        <input type="checkbox" checked={loop} onChange={(e) => setLoop(e.target.checked)} />
        <span>
          Écrire <span className="font-code">for b.Loop()</span> au lieu de <span className="font-code">for i := 0; i &lt; b.N; i++</span>
        </span>
      </label>
      <div className="grid gap-1">
        {rounds.map((r, i) => (
          <div key={i} className="grid grid-cols-[7rem_1fr_6rem] items-center gap-2 text-xs">
            <span className="font-code">{loop ? `tour ${i + 1}` : `appel ${i + 1}`}</span>
            <div className="h-3 rounded border border-line">
              <div className="h-full rounded bg-accent/10 border-r border-accent" style={{ width: `${Math.max((Math.log10(r.n + 1) / Math.log10(maxN + 1)) * 100, 2)}%` }} />
            </div>
            <span className="font-code text-right">b.N = {r.n.toLocaleString('fr-FR')}</span>
          </div>
        ))}
      </div>
      <div className="grid gap-2 sm:grid-cols-3">
        <div className="rounded border border-line p-2 text-xs">
          <div className="text-muted">Appels de ta fonction Benchmark</div>
          <div className="text-lg">{calls}</div>
        </div>
        <div className="rounded border border-line p-2 text-xs">
          <div className="text-muted">Ligne affichée</div>
          <div className="font-code">
            {last.n.toLocaleString('fr-FR')} {fmtNs(cost)}/op
          </div>
        </div>
        <div className={`rounded border border-line p-2 text-xs ${total > goalMs * 2 ? 'text-fail' : ''}`}>
          <div className="text-muted">Durée totale, préparations comprises</div>
          <div className="text-lg">{Math.round(total)} ms</div>
        </div>
      </div>
      <p className="text-xs text-muted">
        Avec la boucle sur b.N, go test rappelle ta fonction à chaque tour : la préparation placée avant la boucle est refaite à chaque
        fois. Avec b.Loop, la fonction n'est appelée qu'une fois et la boucle elle-même enchaîne les tours. L'échelle des barres est
        logarithmique. Simulation de la règle de testing.B, sans le bruit d'une vraie machine.
      </p>
    </div>
  )
}
