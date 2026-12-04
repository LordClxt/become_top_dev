import { useState } from 'react'

export const id = 'go-ch14-settable'

// Résultats relevés avec Go 1.27 en exécutant SetInt(20) sur chaque expression.
type Row = {
  expr: string
  kind: string
  target: 'copie' | 'x' | 's.N' | 's.n' | 'rien'
  canAddr: boolean
  canSet: boolean
  result: string
  ok: boolean
  why: string
}

const FIRST: Row = {
  expr: 'reflect.ValueOf(x)',
  kind: 'int',
  target: 'copie',
  canAddr: false,
  canSet: false,
  result: 'panic: reflect: reflect.Value.SetInt using unaddressable value',
  ok: false,
  why: "ValueOf reçoit une copie de x, rangée dans un any. Modifier la copie ne changerait pas x : reflect refuse.",
}

const ROWS: Row[] = [
  FIRST,
  {
    expr: 'reflect.ValueOf(&x)',
    kind: 'ptr',
    target: 'copie',
    canAddr: false,
    canSet: false,
    result: 'panic: reflect: reflect.Value.SetInt using unaddressable value',
    ok: false,
    why: "La valeur est le pointeur lui-même (une copie de l'adresse), pas l'entier pointé. Il manque Elem().",
  },
  {
    expr: 'reflect.ValueOf(&x).Elem()',
    kind: 'int',
    target: 'x',
    canAddr: true,
    canSet: true,
    result: 'x vaut maintenant 20',
    ok: true,
    why: "Elem() suit le pointeur : la valeur désigne la variable x elle-même, à son adresse.",
  },
  {
    expr: 'reflect.ValueOf(s).Field(0)',
    kind: 'int',
    target: 'copie',
    canAddr: false,
    canSet: false,
    result: 'panic: reflect: reflect.Value.SetInt using unaddressable value',
    ok: false,
    why: "La structure a été copiée : son champ N l'est aussi.",
  },
  {
    expr: 'reflect.ValueOf(&s).Elem().Field(0)',
    kind: 'int',
    target: 's.N',
    canAddr: true,
    canSet: true,
    result: 's vaut maintenant {N:20 n:0}',
    ok: true,
    why: "Pointeur, Elem(), puis le champ exporté N : adressable et modifiable.",
  },
  {
    expr: 'reflect.ValueOf(&s).Elem().Field(1)',
    kind: 'int',
    target: 's.n',
    canAddr: true,
    canSet: false,
    result: 'panic: reflect: reflect.Value.SetInt using value obtained using unexported field',
    ok: false,
    why: "Le champ n est adressable, mais non exporté : reflect respecte la visibilité des paquets.",
  },
  {
    expr: 'reflect.ValueOf(nil)',
    kind: 'invalid',
    target: 'rien',
    canAddr: false,
    canSet: false,
    result: 'panic: reflect: call of reflect.Value.SetInt on zero Value',
    ok: false,
    why: "Une interface nil ne contient ni type ni valeur : la Value est la valeur zéro, IsValid() renvoie false.",
  },
]

function Flag({ label, on }: { label: string; on: boolean }) {
  return (
    <div className={`rounded border border-line p-2 text-xs ${on ? 'text-pass' : 'text-fail'}`}>
      <div className="text-muted">{label}</div>
      <div className="font-code text-base">{on ? 'true' : 'false'}</div>
    </div>
  )
}

function Box({ name, value, active }: { name: string; value: string; active: boolean }) {
  return (
    <div className={`rounded border p-2 text-xs ${active ? 'border-accent bg-accent/10' : 'border-line'}`}>
      <div className="text-muted">{name}</div>
      <div className="font-code">{value}</div>
    </div>
  )
}

export default function ReflectSettable() {
  const [idx, setIdx] = useState(0)
  const row = ROWS[idx] ?? FIRST
  const after = (name: Row['target']) => (row.ok && row.target === name ? '20' : name === 'x' ? '10' : '0')

  return (
    <div className="grid gap-4">
      <div className="font-code text-xs text-muted">x := 10 ; var s struct {'{'} N int ; n int {'}'}</div>
      <div className="grid gap-1">
        {ROWS.map((r, i) => (
          <button
            key={r.expr}
            type="button"
            onClick={() => setIdx(i)}
            className={`rounded border px-2 py-1 text-left font-code text-xs ${i === idx ? 'border-accent bg-accent/10' : 'border-line'}`}
          >
            {r.expr}.SetInt(20)
          </button>
        ))}
      </div>
      <div className="grid gap-2 sm:grid-cols-4">
        <Box name="la valeur désigne" value={row.target === 'copie' ? 'une copie' : row.target === 'rien' ? 'rien (zero Value)' : row.target} active />
        <div className="rounded border border-line p-2 text-xs">
          <div className="text-muted">Kind()</div>
          <div className="font-code text-base">{row.kind}</div>
        </div>
        <Flag label="CanAddr()" on={row.canAddr} />
        <Flag label="CanSet()" on={row.canSet} />
      </div>
      <div className="grid gap-2 sm:grid-cols-4">
        <Box name="copie dans le any" value={row.target === 'copie' ? 'touchée ? non' : '—'} active={row.target === 'copie'} />
        <Box name="x" value={after('x')} active={row.target === 'x'} />
        <Box name="s.N" value={after('s.N')} active={row.target === 's.N'} />
        <Box name="s.n (non exporté)" value="0" active={row.target === 's.n'} />
      </div>
      <div className={`rounded border border-line p-2 font-code text-xs ${row.ok ? 'text-pass' : 'text-fail'}`}>{row.result}</div>
      <p className="text-xs text-muted">{row.why}</p>
      <p className="text-xs text-muted">
        Règle : CanSet() est vrai seulement pour une valeur adressable (atteinte par un pointeur et Elem(), ou par un champ d'une telle
        valeur) qui ne passe par aucun champ non exporté. Messages relevés avec Go 1.27.
      </p>
    </div>
  )
}
