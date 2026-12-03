import { useState } from 'react'

export const id = 'go-ch07-gc-shapes'

type Inst = { call: string; typeArg: string; shape: string; fn: 'Max' | 'First'; note: string }

const INSTS: Inst[] = [
  { call: 'Max(1, 2)', typeArg: 'int', shape: 'go.shape.int', fn: 'Max', note: 'int est sa propre forme.' },
  { call: 'Max(MyInt(3), 4)', typeArg: 'MyInt', shape: 'go.shape.int', fn: 'Max', note: 'type MyInt int a la même représentation que int : il réutilise le même code.' },
  { call: 'Max(1.5, 2.5)', typeArg: 'float64', shape: 'go.shape.float64', fn: 'Max', note: 'Un float64 se compare avec d’autres instructions : forme distincte.' },
  { call: 'Max(Celsius(1), 2)', typeArg: 'Celsius', shape: 'go.shape.float64', fn: 'Max', note: 'type Celsius float64 partage la forme de float64.' },
  { call: 'Max("a", "b")', typeArg: 'string', shape: 'go.shape.string', fn: 'Max', note: 'Une chaîne (pointeur + longueur) a sa propre forme.' },
  { call: 'First([]*Job{…})', typeArg: '*Job', shape: 'go.shape.*uint8', fn: 'First', note: 'Tous les pointeurs ont la même forme, quel que soit le type pointé.' },
  { call: 'First([]*Machine{…})', typeArg: '*Machine', shape: 'go.shape.*uint8', fn: 'First', note: 'Même code que pour *Job : le type réel est retrouvé, si besoin, dans un dictionnaire passé en paramètre caché.' },
  { call: 'First([]int{7})', typeArg: 'int', shape: 'go.shape.int', fn: 'First', note: 'First[int] est une autre fonction que Max[int], mais de même forme d’argument.' },
]

export default function GcShapes() {
  const [chosen, setChosen] = useState<Set<number>>(new Set([0, 1, 5, 6]))
  const [focus, setFocus] = useState(1)

  const toggle = (i: number) => {
    const next = new Set(chosen)
    if (next.has(i)) next.delete(i)
    else next.add(i)
    setChosen(next)
    setFocus(i)
  }

  const symbols = Array.from(new Set(INSTS.filter((_, i) => chosen.has(i)).map((x) => `main.${x.fn}[${x.shape}]`))).sort()
  const f = INSTS[focus]!

  return (
    <div className="grid gap-4">
      <fieldset className="grid gap-2">
        <legend className="text-xs text-muted">Coche les appels présents dans le programme</legend>
        <div className="grid gap-1 sm:grid-cols-2">
          {INSTS.map((x, i) => (
            <label key={x.call} className={`flex items-center gap-2 rounded-md border p-2 text-xs ${i === focus ? 'border-accent' : 'border-line'}`}>
              <input type="checkbox" checked={chosen.has(i)} onChange={() => toggle(i)} />
              <code className="font-code">{x.call}</code>
              <span className="text-muted">T = {x.typeArg}</span>
            </label>
          ))}
        </div>
      </fieldset>
      <div className="grid gap-2 rounded-md border border-line bg-ink/40 p-4">
        <span className="text-xs text-muted">Fonctions générées dans le binaire (go tool nm), {symbols.length} pour {chosen.size} appels</span>
        <ul className="grid gap-1">
          {symbols.length === 0 ? <li className="text-xs text-muted">aucune</li> : null}
          {symbols.map((s) => (
            <li key={s}>
              <code className="font-code text-xs">{s}</code>
            </li>
          ))}
        </ul>
      </div>
      <p className="text-sm" role="status">
        <code className="font-code">{f.call}</code> → <code className="font-code">main.{f.fn}[{f.shape}]</code>. {f.note}
      </p>
    </div>
  )
}
