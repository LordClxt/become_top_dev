import { useState } from 'react'

export const id = 'go-ch06-interface-nil'

type Case = {
  label: string
  code: string
  type: string | null
  value: string | null
  isNil: boolean
  printed: string
  why: string
}

const CASES: Case[] = [
  {
    label: 'rien',
    code: 'var err error',
    type: null,
    value: null,
    isNil: true,
    printed: '<nil>',
    why: 'Les deux cases sont vides : c’est la seule façon d’avoir une interface nil.',
  },
  {
    label: 'nil littéral',
    code: 'func validate() error {\n\treturn nil\n}\nerr := validate()',
    type: null,
    value: null,
    isNil: true,
    printed: '<nil>',
    why: 'Le mot nil, renvoyé tel quel comme error, laisse les deux cases vides.',
  },
  {
    label: 'pointeur nil typé',
    code: 'func validate() error {\n\tvar verr *ValidationError // nil\n\treturn verr\n}\nerr := validate()',
    type: '*ValidationError',
    value: 'nil',
    isNil: false,
    printed: '<nil>',
    why: 'La conversion en error remplit la case type avec *ValidationError. La valeur est nil, mais l’interface ne l’est pas : err != nil est vrai. fmt affiche pourtant <nil>, ce qui cache le problème.',
  },
  {
    label: 'vraie erreur',
    code: 'func validate() error {\n\treturn &ValidationError{Field: "id"}\n}\nerr := validate()',
    type: '*ValidationError',
    value: '0xc000010000 → {Field: "id"}',
    isNil: false,
    printed: 'id invalide',
    why: 'Type et valeur sont remplis : c’est une erreur, et err != nil le dit à juste titre.',
  },
]

function Cell({ title, content }: { title: string; content: string | null }) {
  return (
    <div className={`grid gap-1 rounded-md border p-3 ${content === null ? 'border-dashed border-line' : 'border-accent bg-accent/10'}`}>
      <span className="text-xs text-muted">{title}</span>
      <code className="font-code text-xs">{content ?? 'vide'}</code>
    </div>
  )
}

export default function InterfaceNil() {
  const [selected, setSelected] = useState(2)
  const c = CASES[selected]!

  return (
    <div className="grid gap-4">
      <div className="flex flex-wrap gap-2" role="radiogroup" aria-label="Ce qu’on range dans err">
        {CASES.map((k, i) => (
          <button
            key={k.label}
            type="button"
            role="radio"
            aria-checked={i === selected}
            onClick={() => setSelected(i)}
            className={`rounded-md border px-3 py-1 text-xs ${i === selected ? 'border-accent bg-accent/10' : 'border-line'}`}
          >
            {k.label}
          </button>
        ))}
      </div>
      <pre className="overflow-x-auto rounded-md border border-line bg-ink/40 p-4 font-code text-xs leading-6 [tab-size:4]">{c.code}</pre>
      <div className="grid gap-2">
        <span className="text-xs text-muted">La variable err (interface error, 16 octets)</span>
        <div className="grid grid-cols-2 gap-2">
          <Cell title="type dynamique (via l’itab)" content={c.type} />
          <Cell title="valeur" content={c.value} />
        </div>
      </div>
      <div className="grid gap-1 text-sm" role="status">
        <p>
          <code className="font-code">err == nil</code> :{' '}
          <strong className={c.isNil ? 'text-pass' : 'text-fail'}>{c.isNil ? 'true' : 'false'}</strong>
          {' · '}
          <code className="font-code">fmt.Println(err)</code> : <code className="font-code">{c.printed}</code>
        </p>
        <p className="text-muted">{c.why}</p>
      </div>
    </div>
  )
}
