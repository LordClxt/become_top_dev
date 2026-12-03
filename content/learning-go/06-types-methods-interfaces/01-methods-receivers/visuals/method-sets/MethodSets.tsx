import { useState } from 'react'

export const id = 'go-ch06-method-sets'

type Receiver = 'value' | 'pointer'
type Stored = 'Counter' | '*Counter'

const METHODS = [
  { name: 'Inc', signature: 'Inc()', mutates: true },
  { name: 'String', signature: 'String() string', mutates: false },
] as const

function receiverCode(signature: string, r: Receiver, mutates: boolean) {
  const recv = r === 'pointer' ? '(c *Counter)' : '(c Counter)'
  const body = mutates ? '{ c.n++ }' : '{ return fmt.Sprint(c.n) }'
  return `func ${recv} ${signature} ${body}`
}

export default function MethodSets() {
  const [receivers, setReceivers] = useState<Record<string, Receiver>>({ Inc: 'pointer', String: 'value' })
  const [stored, setStored] = useState<Stored>('Counter')

  const rows = METHODS.map((m) => {
    const r = receivers[m.name]!
    const inSet = stored === '*Counter' || r === 'value'
    let why: string
    if (stored === '*Counter') {
      why = r === 'pointer'
        ? 'L’interface contient une adresse : la méthode la reçoit telle quelle.'
        : 'L’interface contient une adresse : Go la déréférence pour copier la valeur, puis appelle la méthode.'
    } else {
      why = r === 'value'
        ? 'L’interface contient une copie de la valeur : la méthode reçoit une copie de cette copie.'
        : 'L’interface contient une copie sans adresse accessible : Go ne peut pas fabriquer le *Counter que la méthode attend.'
    }
    const copyWarning = inSet && m.mutates && r === 'value'
    return { ...m, r, inSet, why, copyWarning }
  })
  const compiles = rows.every((row) => row.inSet)

  const code = [
    'type Counter struct{ n int }',
    '',
    ...rows.map((row) => receiverCode(row.signature, row.r, row.mutates)),
    '',
    'var s interface {',
    '\tInc()',
    '\tString() string',
    '}',
    stored === 'Counter' ? 's = Counter{}' : 's = &Counter{}',
  ].join('\n')

  return (
    <div className="grid gap-4">
      <fieldset className="grid gap-2">
        <legend className="text-xs text-muted">1. Choisis le récepteur de chaque méthode</legend>
        {METHODS.map((m) => (
          <div key={m.name} className="flex flex-wrap items-center gap-2 text-sm">
            <span className="w-16 font-code">{m.name}</span>
            {(['value', 'pointer'] as const).map((r) => (
              <button
                key={r}
                type="button"
                aria-pressed={receivers[m.name] === r}
                onClick={() => setReceivers({ ...receivers, [m.name]: r })}
                className={`rounded-md border px-2 py-1 font-code text-xs ${receivers[m.name] === r ? 'border-accent bg-accent/10' : 'border-line'}`}
              >
                {r === 'value' ? '(c Counter)' : '(c *Counter)'}
              </button>
            ))}
          </div>
        ))}
      </fieldset>
      <fieldset className="flex flex-wrap items-center gap-2 text-sm">
        <legend className="mb-2 text-xs text-muted">2. Range une valeur dans l’interface</legend>
        {(['Counter', '*Counter'] as const).map((s) => (
          <button
            key={s}
            type="button"
            aria-pressed={stored === s}
            onClick={() => setStored(s)}
            className={`rounded-md border px-2 py-1 font-code text-xs ${stored === s ? 'border-accent bg-accent/10' : 'border-line'}`}
          >
            {s === 'Counter' ? 's = Counter{}' : 's = &Counter{}'}
          </button>
        ))}
      </fieldset>
      <pre className="overflow-x-auto rounded-md border border-line bg-ink/40 p-4 font-code text-xs leading-6 [tab-size:4]">{code}</pre>
      <div className="overflow-x-auto">
        <table className="w-full min-w-[28rem] border-collapse text-sm">
          <caption className="sr-only">Les méthodes de l’interface sont-elles dans l’ensemble de méthodes du type rangé ?</caption>
          <thead>
            <tr className="text-left text-xs text-muted">
              <th className="p-2 font-normal">méthode</th>
              <th className="p-2 font-normal">dans l’ensemble de {stored} ?</th>
              <th className="p-2 font-normal">pourquoi</th>
            </tr>
          </thead>
          <tbody>
            {rows.map((row) => (
              <tr key={row.name} className="border-t border-line">
                <td className="p-2 font-code">{row.name}</td>
                <td className={`p-2 font-semibold ${row.inSet ? 'text-pass' : 'text-fail'}`}>{row.inSet ? 'oui' : 'non'}</td>
                <td className="p-2 text-muted">
                  {row.why}
                  {row.copyWarning ? ' Attention : Inc modifie alors une copie, le compteur ne bouge jamais.' : ''}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
      <p className="text-sm" role="status">
        <strong className={compiles ? 'text-pass' : 'text-fail'}>{compiles ? 'Compile.' : 'Ne compile pas.'}</strong>{' '}
        {compiles
          ? 'Toutes les méthodes de l’interface sont dans l’ensemble de méthodes du type rangé.'
          : `Le compilateur refuse : « Counter does not implement interface{Inc(); String() string} (method ${rows.find((row) => !row.inSet)!.name} has pointer receiver) ».`}
      </p>
    </div>
  )
}
