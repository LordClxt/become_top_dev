import { useState } from 'react'

export const id = 'go-ch07-type-sets'

const TYPES = [
  { name: 'int', decl: 'prédéclaré' },
  { name: 'MyInt', decl: 'type MyInt int' },
  { name: 'Score', decl: 'type Score int + méthode String()' },
  { name: 'float64', decl: 'prédéclaré' },
  { name: 'string', decl: 'prédéclaré' },
  { name: '[]int', decl: 'slice' },
  { name: '*Job', decl: 'pointeur' },
] as const

type TypeName = (typeof TYPES)[number]['name']
type Verdict = { ok: boolean; why: string }

type Constraint = {
  label: string
  code: string
  operators: string
  check: (t: TypeName) => Verdict
}

const yes = (why: string): Verdict => ({ ok: true, why })
const no = (why: string): Verdict => ({ ok: false, why })
const intLike = (t: TypeName) => t === 'int' || t === 'MyInt' || t === 'Score'

const CONSTRAINTS: Constraint[] = [
  {
    label: 'any',
    code: '[T any]',
    operators: 'aucun : on peut seulement stocker, copier, passer et renvoyer un T',
    check: () => yes('any accepte tous les types.'),
  },
  {
    label: 'comparable',
    code: '[T comparable]',
    operators: '== et !=',
    check: (t) => (t === '[]int' ? no('Une slice n’est pas comparable avec ==.') : yes('Ce type est comparable avec ==.')),
  },
  {
    label: 'int | int64',
    code: 'interface{ int | int64 }',
    operators: '+ - * / % < <= > >= == != (communs à int et int64)',
    check: (t) =>
      t === 'int'
        ? yes('int figure tel quel dans la liste.')
        : t === 'MyInt' || t === 'Score'
          ? no(`Sans ~, seul le type int exact est accepté : « ${t} does not satisfy … (possibly missing ~ for int …) ».`)
          : no('Ce type ne figure pas dans la liste.'),
  },
  {
    label: '~int | ~int64',
    code: 'interface{ ~int | ~int64 }',
    operators: '+ - * / % < <= > >= == !=',
    check: (t) =>
      intLike(t)
        ? yes(t === 'int' ? 'int a lui-même int comme type sous-jacent.' : `${t} a int comme type sous-jacent : ~int l’accepte.`)
        : no('Son type sous-jacent n’est ni int ni int64.'),
  },
  {
    label: 'cmp.Ordered',
    code: 'cmp.Ordered  // ~int | … | ~float64 | ~string',
    operators: '< <= > >= == != et + (défini pour les nombres et les chaînes) ; pas - ni %, que les chaînes n’ont pas',
    check: (t) =>
      intLike(t) || t === 'float64' || t === 'string'
        ? yes('Son type sous-jacent figure dans cmp.Ordered.')
        : no('Ni nombre ni chaîne : pas d’ordre avec <.'),
  },
  {
    label: 'fmt.Stringer',
    code: '[T fmt.Stringer]',
    operators: 'aucun opérateur ; seulement la méthode String()',
    check: (t) => (t === 'Score' ? yes('Score a une méthode String() string.') : no('Ce type n’a pas de méthode String() string.')),
  },
  {
    label: '~int + String()',
    code: 'interface{ ~int; String() string }',
    operators: 'les opérateurs des entiers, et la méthode String()',
    check: (t) =>
      t === 'Score'
        ? yes('Type sous-jacent int ET méthode String() : les deux conditions sont remplies.')
        : intLike(t)
          ? no(`${t} a bien int comme type sous-jacent, mais pas de méthode String().`)
          : no('Ni le bon type sous-jacent, ni la méthode.'),
  },
]

export default function TypeSets() {
  const [selected, setSelected] = useState(3)
  const [focus, setFocus] = useState<TypeName>('MyInt')
  const c = CONSTRAINTS[selected]!
  const verdict = c.check(focus)

  return (
    <div className="grid gap-4">
      <div className="flex flex-wrap gap-2" role="radiogroup" aria-label="Contrainte">
        {CONSTRAINTS.map((k, i) => (
          <button
            key={k.label}
            type="button"
            role="radio"
            aria-checked={i === selected}
            onClick={() => setSelected(i)}
            className={`rounded-md border px-2 py-1 font-code text-xs ${i === selected ? 'border-accent bg-accent/10' : 'border-line'}`}
          >
            {k.label}
          </button>
        ))}
      </div>
      <pre className="overflow-x-auto rounded-md border border-line bg-ink/40 p-3 font-code text-xs">{c.code}</pre>
      <div className="overflow-x-auto">
        <table className="w-full min-w-[26rem] border-collapse text-sm">
          <caption className="sr-only">Types qui satisfont la contrainte choisie</caption>
          <thead>
            <tr className="text-left text-xs text-muted">
              <th className="p-2 font-normal">type</th>
              <th className="p-2 font-normal">déclaration</th>
              <th className="p-2 font-normal">dans l’ensemble ?</th>
            </tr>
          </thead>
          <tbody>
            {TYPES.map((t) => {
              const v = c.check(t.name)
              return (
                <tr key={t.name} className={`border-t border-line ${t.name === focus ? 'bg-accent/10' : ''}`}>
                  <td className="p-0">
                    <button type="button" onClick={() => setFocus(t.name)} aria-pressed={t.name === focus} className="w-full p-2 text-left font-code text-xs">
                      {t.name}
                    </button>
                  </td>
                  <td className="p-2 text-xs text-muted">{t.decl}</td>
                  <td className={`p-2 font-semibold ${v.ok ? 'text-pass' : 'text-fail'}`}>{v.ok ? 'oui' : 'non'}</td>
                </tr>
              )
            })}
          </tbody>
        </table>
      </div>
      <div className="grid gap-1 text-sm" role="status">
        <p>
          <code className="font-code">{focus}</code> : <strong className={verdict.ok ? 'text-pass' : 'text-fail'}>{verdict.ok ? 'accepté' : 'refusé'}</strong>. {verdict.why}
        </p>
        <p className="text-muted">Opérateurs permis sur un T ainsi contraint : {c.operators}.</p>
      </div>
    </div>
  )
}
