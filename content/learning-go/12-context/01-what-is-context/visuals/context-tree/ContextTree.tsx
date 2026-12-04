import { useState } from 'react'

export const id = 'go-ch12-context-tree'

type Kind = 'background' | 'value' | 'cancel' | 'timeout' | 'without'
type Node = {
  id: string
  parent: string | null
  kind: Kind
  label: string
  key?: string
  val?: string
  timeout?: number // secondes après le début
}

const NODES: Node[] = [
  { id: 'bg', parent: null, kind: 'background', label: 'context.Background()' },
  { id: 'req', parent: 'bg', kind: 'value', label: 'WithValue(requestID, "r-42")', key: 'requestID', val: '"r-42"' },
  { id: 'h', parent: 'req', kind: 'timeout', label: 'WithTimeout(2s) : le handler', timeout: 2 },
  { id: 'fan', parent: 'h', kind: 'cancel', label: 'WithCancel : les appels parallèles' },
  { id: 'a', parent: 'fan', kind: 'value', label: 'WithValue(user, "ana") : appel A', key: 'user', val: '"ana"' },
  { id: 'b', parent: 'fan', kind: 'timeout', label: 'WithTimeout(3s) : appel B', timeout: 3 },
  { id: 'bgjob', parent: 'h', kind: 'without', label: 'WithoutCancel : envoi du webhook' },
]

const byId = (id: string) => NODES.find((n) => n.id === id) as Node

function chain(id: string): Node[] {
  const out: Node[] = []
  let n: Node | undefined = byId(id)
  while (n) {
    out.push(n)
    n = n.parent ? byId(n.parent) : undefined
  }
  return out
}

// Échéance effective : la plus proche sur le chemin, jusqu'au premier WithoutCancel.
function deadline(id: string): number | null {
  let best: number | null = null
  for (const n of chain(id)) {
    if (n.kind === 'without') break
    if (n.timeout !== undefined) best = best === null ? n.timeout : Math.min(best, n.timeout)
  }
  return best
}

function err(id: string, t: number, cancelled: Set<string>): string {
  for (const n of chain(id)) {
    if (n.kind === 'without') return 'nil'
    if (cancelled.has(n.id)) return 'context.Canceled'
    if (n.timeout !== undefined && t >= n.timeout) return 'context.DeadlineExceeded'
  }
  return 'nil'
}

function lookup(id: string, key: string): { value: string; steps: string[] } {
  const steps: string[] = []
  for (const n of chain(id)) {
    steps.push(n.label)
    if (n.key === key) return { value: n.val ?? '', steps }
  }
  return { value: 'nil', steps }
}

const depth = (id: string) => chain(id).length - 1

export default function ContextTree() {
  const [t, setT] = useState(0)
  const [cancelled, setCancelled] = useState<Set<string>>(new Set())
  const [selected, setSelected] = useState('b')

  const toggle = (id: string) => {
    const next = new Set(cancelled)
    if (next.has(id)) next.delete(id)
    else next.add(id)
    setCancelled(next)
  }
  const dl = deadline(selected)
  const req = lookup(selected, 'requestID')
  const user = lookup(selected, 'user')

  return (
    <div className="grid gap-4">
      <label className="grid gap-1 text-xs">
        <span className="text-muted">Temps écoulé depuis l’arrivée de la requête : {t.toFixed(1)} s</span>
        <input type="range" min={0} max={4} step={0.5} value={t} onChange={(e) => setT(Number(e.target.value))} />
      </label>

      <ul className="grid gap-1 text-xs">
        {NODES.map((n) => {
          const e = err(n.id, t, cancelled)
          const dead = e !== 'nil'
          return (
            <li
              key={n.id}
              className={`flex items-center gap-2 rounded border px-2 py-1 ${n.id === selected ? 'border-accent bg-accent/10' : 'border-line'}`}
              style={{ marginLeft: `${depth(n.id) * 1.25}rem` }}
            >
              <button type="button" className="flex-1 text-left font-code" onClick={() => setSelected(n.id)}>
                {n.label}
              </button>
              <span className={dead ? 'text-fail' : 'text-pass'}>{dead ? 'terminé' : 'actif'}</span>
              {n.kind === 'cancel' || n.kind === 'timeout' ? (
                <button type="button" className="rounded border border-line px-1" onClick={() => toggle(n.id)}>
                  {cancelled.has(n.id) ? 'annulé ✓' : 'cancel()'}
                </button>
              ) : null}
            </li>
          )
        })}
      </ul>

      <div className="grid gap-1 rounded border border-line p-3 font-code text-xs">
        <div className="text-muted">Depuis « {byId(selected).label} » :</div>
        <div>
          ctx.Err() = <span className={err(selected, t, cancelled) === 'nil' ? 'text-pass' : 'text-fail'}>{err(selected, t, cancelled)}</span>
        </div>
        <div>ctx.Deadline() = {dl === null ? 'aucune (ok = false)' : `début + ${dl} s (ok = true)`}</div>
        <div>
          ctx.Value(requestID) = {req.value} <span className="text-muted">après {req.steps.length} maillon(s)</span>
        </div>
        <div>
          ctx.Value(user) = {user.value} <span className="text-muted">après {user.steps.length} maillon(s)</span>
        </div>
      </div>
      <p className="text-xs text-muted">
        À essayer : sélectionne l’appel B et avance à 2 s. Son délai de 3 s ne compte pas, car le handler expire avant.
        Annule « les appels parallèles » : A et B s’arrêtent, le handler continue. Le webhook, sous WithoutCancel, garde
        requestID mais ne s’arrête jamais avec la requête.
      </p>
    </div>
  )
}
