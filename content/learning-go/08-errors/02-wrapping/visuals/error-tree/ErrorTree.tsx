import { useState } from 'react'

export const id = 'go-ch08-error-tree'

type Node = { id: string; label: string; type: string; how: string; children: Node[] }

// Arbre construit par :
// row2 := fmt.Errorf("row 2: %w", ErrTimeout)          (ou %v)
// row5 := fmt.Errorf("row 5: %w", &SyntaxError{Line: 5})
// err  := fmt.Errorf("nightly: %w", &ImportError{File: "jobs.csv", Errs: []error{row2, row5}})
function buildTree(row2UsesV: boolean): Node {
  const timeout: Node = { id: 'timeout', label: 'timeout', type: '*errors.errorString (ErrTimeout)', how: 'feuille : pas de méthode Unwrap', children: [] }
  const row2: Node = row2UsesV
    ? { id: 'row2', label: 'row 2: timeout', type: '*errors.errorString', how: 'créée avec %v : le texte est copié, ErrTimeout n’est plus dans l’arbre', children: [] }
    : { id: 'row2', label: 'row 2: timeout', type: '*fmt.wrapError', how: 'Unwrap() error', children: [timeout] }
  const syntax: Node = { id: 'syntax', label: 'line 5: bad syntax', type: '*SyntaxError', how: 'feuille', children: [] }
  const row5: Node = { id: 'row5', label: 'row 5: line 5: bad syntax', type: '*fmt.wrapError', how: 'Unwrap() error', children: [syntax] }
  const imp: Node = { id: 'import', label: 'import jobs.csv: 2 errors', type: '*ImportError', how: 'Unwrap() []error : deux enfants', children: [row2, row5] }
  return { id: 'root', label: 'nightly: import jobs.csv: 2 errors', type: '*fmt.wrapError', how: 'Unwrap() error', children: [imp] }
}

type Query = { label: string; match: (n: Node) => boolean }

const QUERIES: Query[] = [
  { label: 'errors.Is(err, ErrTimeout)', match: (n) => n.id === 'timeout' },
  { label: 'errors.Is(err, ErrNotFound)', match: () => false },
  { label: 'errors.AsType[*SyntaxError](err)', match: (n) => n.type === '*SyntaxError' },
  { label: 'errors.AsType[*ImportError](err)', match: (n) => n.type === '*ImportError' },
]

// Parcours en profondeur, préfixe (le nœud, puis ses enfants dans l'ordre), arrêt au premier succès.
function walk(n: Node, q: Query, out: string[]): boolean {
  out.push(n.id)
  if (q.match(n)) return true
  for (const c of n.children) if (walk(c, q, out)) return true
  return false
}

export default function ErrorTree() {
  const [qi, setQi] = useState(0)
  const [useV, setUseV] = useState(false)
  const [step, setStep] = useState(0)
  const tree = buildTree(useV)
  const q = QUERIES[qi]!
  const order: string[] = []
  const found = walk(tree, q, order)
  const shown = Math.min(step, order.length)
  const current = shown > 0 ? order[shown - 1] : undefined
  const done = shown === order.length

  const reset = (fn: () => void) => {
    fn()
    setStep(0)
  }

  const render = (n: Node, depth: number) => {
    const idx = order.indexOf(n.id)
    const visited = idx >= 0 && idx < shown
    const isCurrent = n.id === current
    const isMatch = done && found && n.id === order[order.length - 1]
    const cls = isMatch ? 'border-accent bg-accent/20' : isCurrent ? 'border-accent' : visited ? 'border-line bg-ink/40' : 'border-line opacity-70'
    return (
      <li key={n.id} className="grid gap-1" style={{ marginLeft: depth * 16 }}>
        <div className={`grid gap-0.5 rounded-md border p-2 ${cls}`}>
          <code className="font-code text-xs">{n.label}</code>
          <span className="text-xs text-muted">
            {n.type} · {n.how}
            {visited ? ` · visité en ${idx + 1}ᵉ` : ''}
          </span>
        </div>
        {n.children.length > 0 ? <ul className="grid gap-1">{n.children.map((c) => render(c, depth + 1))}</ul> : null}
      </li>
    )
  }

  return (
    <div className="grid gap-4">
      <div className="flex flex-wrap gap-2">
        {QUERIES.map((x, i) => (
          <button key={x.label} type="button" onClick={() => reset(() => setQi(i))} className={`rounded-md border px-2 py-1 text-xs ${i === qi ? 'border-accent' : 'border-line'}`}>
            <code className="font-code">{x.label}</code>
          </button>
        ))}
      </div>
      <label className="flex items-center gap-2 text-xs">
        <input type="checkbox" checked={useV} onChange={(e) => reset(() => setUseV(e.target.checked))} />
        Créer « row 2 » avec <code className="font-code">%v</code> au lieu de <code className="font-code">%w</code>
      </label>
      <ul className="grid gap-1">{render(tree, 0)}</ul>
      <div className="flex items-center gap-2">
        <button type="button" className="rounded-md border border-line px-3 py-1 text-sm" onClick={() => setStep(Math.min(order.length, step + 1))} disabled={done}>
          Nœud suivant
        </button>
        <button type="button" className="rounded-md border border-line px-3 py-1 text-sm" onClick={() => setStep(order.length)} disabled={done}>
          Jusqu’au bout
        </button>
        <button type="button" className="rounded-md border border-line px-3 py-1 text-sm" onClick={() => setStep(0)} disabled={shown === 0}>
          Recommencer
        </button>
      </div>
      <p className="text-sm" role="status">
        {done
          ? found
            ? `${q.label} renvoie true après ${order.length} nœud(s) : le parcours s’arrête au premier qui correspond.`
            : `${q.label} renvoie false : les ${order.length} nœuds de l’arbre ont été visités sans correspondance.`
          : 'Le parcours examine un nœud, puis ses enfants dans l’ordre (en profondeur d’abord).'}
      </p>
    </div>
  )
}
