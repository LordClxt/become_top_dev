import { useState } from 'react'

export const id = 'go-ch07-yield-flow'

type Who = 'count' | 'filter' | 'body'
type Step = { who: Who; code: string; out?: string; note: string }

// Trace réelle du programme de la leçon (Go 1.27) :
// for v := range Filter(Count(10), pair) { fmt.Println("reçu", v); if v == 4 { break } }
const STEPS: Step[] = [
  { who: 'body', code: 'for v := range Filter(Count(10), pair)', note: 'La boucle appelle la fonction renvoyée par Filter, en lui passant un yield fabriqué par le compilateur à partir du corps de la boucle.' },
  { who: 'filter', code: 'for v := range seq', note: 'Filter parcourt à son tour Count(10) : il lui passe son propre yield.' },
  { who: 'count', code: 'yield(1)', out: 'produit 1', note: 'Count produit 1 et appelle le yield de Filter.' },
  { who: 'filter', code: 'keep(1) == false', note: '1 est impair : Filter ne transmet rien et rend la main à Count (son yield renvoie true).' },
  { who: 'count', code: 'yield(2)', out: 'produit 2', note: 'Count produit 2.' },
  { who: 'filter', code: 'yield(2)', note: '2 est pair : Filter appelle le yield de la boucle. On entre dans le corps de la boucle.' },
  { who: 'body', code: 'fmt.Println("reçu", v)', out: 'reçu 2', note: 'Le corps s’exécute, puis se termine normalement : yield(2) renvoie true à Filter, qui renvoie true à Count.' },
  { who: 'count', code: 'yield(3)', out: 'produit 3', note: '3 est impair : filtré.' },
  { who: 'count', code: 'yield(4)', out: 'produit 4', note: 'Count produit 4, Filter le transmet.' },
  { who: 'body', code: 'fmt.Println("reçu", v); break', out: 'reçu 4', note: 'break : le yield de la boucle renvoie false à Filter.' },
  { who: 'filter', code: 'if !yield(v) { return }', note: 'Filter voit false et s’arrête. Sa boucle range sur Count fait donc renvoyer false au yield de Count.' },
  { who: 'count', code: 'if !yield(i) { ... return }', out: 'arrêt demandé', note: 'Count voit false, affiche « arrêt demandé » et rend la main. 5 à 10 ne seront jamais produits : la chaîne est paresseuse.' },
  { who: 'body', code: '// après la boucle', note: 'Les deux fonctions sont terminées, le programme continue après la boucle. S’il avait ignoré false, Count aurait provoqué une panique.' },
]

const LANES: { who: Who; label: string }[] = [
  { who: 'count', label: 'Count(10) : produit' },
  { who: 'filter', label: 'Filter : transmet les pairs' },
  { who: 'body', label: 'Corps de la boucle' },
]

export default function YieldFlow() {
  const [i, setI] = useState(0)
  const s = STEPS[i]!
  const output = STEPS.slice(0, i + 1).flatMap((x) => (x.out ? [x.out] : []))

  return (
    <div className="grid gap-4">
      <div className="grid gap-2 sm:grid-cols-3">
        {LANES.map((l) => (
          <div key={l.who} className={`grid gap-1 rounded-md border p-3 ${s.who === l.who ? 'border-accent bg-accent/10' : 'border-line'}`}>
            <span className="text-xs text-muted">{l.label}</span>
            <code className="font-code text-xs">{s.who === l.who ? s.code : '…en attente'}</code>
          </div>
        ))}
      </div>
      <div className="flex items-center gap-2">
        <button type="button" className="rounded-md border border-line px-3 py-1 text-sm" onClick={() => setI(Math.max(0, i - 1))} disabled={i === 0}>
          Précédent
        </button>
        <button type="button" className="rounded-md border border-line px-3 py-1 text-sm" onClick={() => setI(Math.min(STEPS.length - 1, i + 1))} disabled={i === STEPS.length - 1}>
          Suivant
        </button>
        <span className="text-xs text-muted">
          Étape {i + 1} / {STEPS.length}
        </span>
      </div>
      <p className="text-sm" role="status">{s.note}</p>
      <div className="grid gap-1 rounded-md border border-line bg-ink/40 p-3">
        <span className="text-xs text-muted">Sortie du programme</span>
        <pre className="font-code text-xs">{output.join('\n') || ' '}</pre>
      </div>
    </div>
  )
}
