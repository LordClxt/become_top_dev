import { useState } from 'react'

export const id = 'go-ch13-coverage-vs-mutants'

type Result = { value: number; err: string }
type Impl = (a: number, b: number, op: string) => Result

// DoMath corrigé (le livre, chapitre 15), découpé en blocs d'instructions comme le fait go test -cover.
const LINES: { text: string; block: number | null }[] = [
  { text: 'func DoMath(num1, num2 int, op string) (int, error) {', block: null },
  { text: '\tswitch op {', block: 0 },
  { text: '\tcase "+":', block: null },
  { text: '\t\treturn num1 + num2, nil', block: 1 },
  { text: '\tcase "-":', block: null },
  { text: '\t\treturn num1 - num2, nil', block: 2 },
  { text: '\tcase "*":', block: null },
  { text: '\t\treturn num1 * num2, nil', block: 3 },
  { text: '\tcase "/":', block: null },
  { text: '\t\tif num2 == 0 {', block: 4 },
  { text: '\t\t\treturn 0, errors.New("division by zero")', block: 5 },
  { text: '\t\t}', block: null },
  { text: '\t\treturn num1 / num2, nil', block: 6 },
  { text: '\tdefault:', block: null },
  { text: '\t\treturn 0, fmt.Errorf("unknown operator %s", op)', block: 7 },
  { text: '\t}', block: null },
  { text: '}', block: null },
]
const BLOCKS = 8

function run(a: number, b: number, op: string, hit: Set<number>, mutant: string): Result {
  hit.add(0)
  switch (op) {
    case '+':
      hit.add(1)
      return { value: mutant === 'plus-times' ? a * b : a + b, err: '' }
    case '-':
      hit.add(2)
      return { value: mutant === 'minus-swap' ? b - a : a - b, err: '' }
    case '*':
      hit.add(3)
      return { value: mutant === 'times-plus' ? a + b : a * b, err: '' }
    case '/':
      hit.add(4)
      if (b === 0 && mutant !== 'no-zero-check') {
        hit.add(5)
        return { value: 0, err: 'division by zero' }
      }
      hit.add(6)
      if (b === 0) return { value: 0, err: 'panic: integer divide by zero' }
      return { value: mutant === 'div-mod' ? a % b : Math.trunc(a / b), err: '' }
    default:
      hit.add(7)
      return { value: 0, err: mutant === 'bad-msg' ? 'bad operator' : `unknown operator ${op}` }
  }
}
const impl =
  (mutant: string): Impl =>
  (a, b, op) =>
    run(a, b, op, new Set(), mutant)

const MUTANTS: { id: string; label: string }[] = [
  { id: 'times-plus', label: '* devient + (le bug du livre)' },
  { id: 'plus-times', label: '+ devient *' },
  { id: 'minus-swap', label: 'num1 - num2 devient num2 - num1' },
  { id: 'div-mod', label: '/ devient %' },
  { id: 'no-zero-check', label: 'le test num2 == 0 disparaît' },
  { id: 'bad-msg', label: "le message d'opérateur inconnu change" },
]

const CASES: { name: string; a: number; b: number; op: string; book: boolean }[] = [
  { name: 'addition 2 + 2', a: 2, b: 2, op: '+', book: true },
  { name: 'subtraction 2 - 2', a: 2, b: 2, op: '-', book: true },
  { name: 'multiplication 2 * 2', a: 2, b: 2, op: '*', book: true },
  { name: 'division 2 / 2', a: 2, b: 2, op: '/', book: true },
  { name: 'bad_division 2 / 0', a: 2, b: 0, op: '/', book: true },
  { name: 'bad_op 2 ? 2', a: 2, b: 2, op: '?', book: true },
  { name: 'another_mult 2 * 3', a: 2, b: 3, op: '*', book: false },
  { name: 'addition 3 + 4', a: 3, b: 4, op: '+', book: false },
  { name: 'subtraction 5 - 3', a: 5, b: 3, op: '-', book: false },
  { name: 'division 7 / 2', a: 7, b: 2, op: '/', book: false },
]

export default function CoverageVsMutants() {
  const [on, setOn] = useState<boolean[]>(CASES.map((c) => c.book))
  const selected = CASES.filter((_, i) => on[i] ?? false)

  const hit = new Set<number>()
  for (const c of selected) run(c.a, c.b, c.op, hit, '')
  const coverage = Math.round((hit.size / BLOCKS) * 1000) / 10

  const correct = impl('')
  const status = MUTANTS.map((m) => {
    const mutated = impl(m.id)
    const killer = selected.find((c) => {
      const want = correct(c.a, c.b, c.op)
      const got = mutated(c.a, c.b, c.op)
      return want.value !== got.value || want.err !== got.err
    })
    return { ...m, killer: killer ? killer.name : null }
  })
  const killed = status.filter((s) => s.killer !== null).length

  const toggle = (i: number) => {
    const next = on.slice()
    next.splice(i, 1, !(on[i] ?? false))
    setOn(next)
  }

  return (
    <div className="grid gap-4">
      <div className="grid gap-4 md:grid-cols-2">
        <div className="grid content-start gap-1">
          <div className="text-xs text-muted">Cas de la table (cochés : ceux du livre)</div>
          {CASES.map((c, i) => (
            <label key={c.name} className="flex items-center gap-2 text-xs">
              <input type="checkbox" checked={on[i] ?? false} onChange={() => toggle(i)} />
              <span className="font-code">{c.name}</span>
            </label>
          ))}
        </div>
        <pre className="overflow-x-auto rounded border border-line p-2 text-xs leading-5">
          {LINES.map((l, i) => {
            const cls =
              l.block === null ? 'text-muted' : hit.has(l.block) ? 'text-pass' : 'text-fail'
            return (
              <div key={i} className={`font-code ${cls}`}>
                {l.text.replace(/\t/g, '  ')}
              </div>
            )
          })}
        </pre>
      </div>
      <div className="grid gap-2 sm:grid-cols-2">
        <div className="rounded border border-line p-2">
          <div className="text-xs text-muted">Couverture (go test -cover)</div>
          <div className={`text-lg ${coverage === 100 ? 'text-pass' : 'text-fail'}`}>{coverage} %</div>
        </div>
        <div className="rounded border border-line p-2">
          <div className="text-xs text-muted">Mutants éliminés</div>
          <div className={`text-lg ${killed === MUTANTS.length ? 'text-pass' : 'text-fail'}`}>
            {killed} / {MUTANTS.length}
          </div>
        </div>
      </div>
      <ul className="grid gap-1 text-xs">
        {status.map((s) => (
          <li key={s.id} className="flex flex-wrap justify-between gap-2">
            <span className="font-code">{s.label}</span>
            {s.killer ? (
              <span className="text-pass">éliminé par « {s.killer} »</span>
            ) : (
              <span className="text-fail">survit : aucun cas ne voit la différence</span>
            )}
          </li>
        ))}
      </ul>
      <p className="text-xs text-muted">
        Vert : bloc exécuté par au moins un cas. Un mutant est éliminé quand un cas coché obtient une valeur ou une erreur
        différente de celle du code correct.
      </p>
    </div>
  )
}
