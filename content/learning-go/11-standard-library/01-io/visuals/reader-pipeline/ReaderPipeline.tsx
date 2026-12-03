import { useState } from 'react'

export const id = 'go-ch11-reader-pipeline'

const A = 'job-1\njob-2\n'
const B = 'job-3\n'

type Call = { n: number; err: string; data: string }

// Simule les appels Read successifs, comme le font strings.Reader, io.MultiReader et io.LimitReader.
function simulate(multi: boolean, limit: number | null, size: number): Call[] {
  const parts = multi ? [A, B] : [A]
  let part = 0
  let pos = 0
  let left = limit ?? Infinity
  const calls: Call[] = []
  for (let guard = 0; guard < 60; guard++) {
    if (left <= 0) {
      calls.push({ n: 0, err: 'io.EOF', data: '' })
      break
    }
    // MultiReader passe au lecteur suivant quand le courant est épuisé.
    while (part < parts.length && pos >= (parts[part] ?? '').length) {
      part++
      pos = 0
    }
    if (part >= parts.length) {
      calls.push({ n: 0, err: 'io.EOF', data: '' })
      break
    }
    const max = Math.min(size, left)
    const chunk = (parts[part] ?? '').slice(pos, pos + max)
    pos += chunk.length
    left -= chunk.length
    calls.push({ n: chunk.length, err: 'nil', data: chunk })
  }
  return calls
}

const show = (s: string) => JSON.stringify(s).slice(1, -1)

export default function ReaderPipeline() {
  const [multi, setMulti] = useState(false)
  const [limited, setLimited] = useState(false)
  const [limit, setLimit] = useState(9)
  const [tee, setTee] = useState(false)
  const [size, setSize] = useState(4)

  const calls = simulate(multi, limited ? limit : null, size)
  const out = calls.map((c) => c.data).join('')

  const chain = ['strings.NewReader(a)']
  let expr = multi ? 'io.MultiReader(a, b)' : 'a'
  if (multi) chain.push('io.MultiReader(…, strings.NewReader(b))')
  if (limited) {
    expr = `io.LimitReader(${expr}, ${limit})`
    chain.push(`io.LimitReader(…, ${limit})`)
  }
  if (tee) {
    expr = `io.TeeReader(${expr}, &log)`
    chain.push('io.TeeReader(…, &log)')
  }

  return (
    <div className="grid gap-4">
      <div className="grid gap-2 text-xs sm:grid-cols-2">
        <label className="flex items-center gap-2">
          <input type="checkbox" checked={multi} onChange={(e) => setMulti(e.target.checked)} />
          <span>
            ajouter une seconde source <span className="font-code">b = "{show(B)}"</span>
          </span>
        </label>
        <label className="flex items-center gap-2">
          <input type="checkbox" checked={tee} onChange={(e) => setTee(e.target.checked)} />
          <span>copier tout ce qui passe dans un journal (TeeReader)</span>
        </label>
        <label className="flex items-center gap-2">
          <input type="checkbox" checked={limited} onChange={(e) => setLimited(e.target.checked)} />
          <span>limiter à</span>
          <input
            type="range"
            min={1}
            max={20}
            value={limit}
            disabled={!limited}
            onChange={(e) => setLimit(Number(e.target.value))}
          />
          <span className="font-code">{limit} octets</span>
        </label>
        <label className="flex items-center gap-2">
          <span>tampon de Read :</span>
          <input type="range" min={1} max={16} value={size} onChange={(e) => setSize(Number(e.target.value))} />
          <span className="font-code">make([]byte, {size})</span>
        </label>
      </div>

      <div className="flex flex-wrap items-center gap-1 text-xs">
        {chain.map((c, i) => (
          <span key={c} className="flex items-center gap-1">
            {i > 0 && <span className="text-muted">→</span>}
            <span className="rounded border border-line px-2 py-1 font-code">{c}</span>
          </span>
        ))}
        <span className="text-muted">→</span>
        <span className="rounded border border-accent bg-accent/10 px-2 py-1 font-code">ta boucle Read</span>
      </div>
      <p className="font-code text-xs text-muted">
        a = "{show(A)}" ; r := {expr}
      </p>

      <table className="w-full text-left text-xs">
        <thead>
          <tr className="text-muted">
            <th className="py-1">appel</th>
            <th>n</th>
            <th>err</th>
            <th>octets reçus dans buf[:n]</th>
          </tr>
        </thead>
        <tbody>
          {calls.map((c, i) => (
            <tr key={i} className="border-t border-line">
              <td className="py-1 font-code">{i + 1}</td>
              <td className="font-code">{c.n}</td>
              <td className={'font-code ' + (c.err === 'nil' ? '' : 'text-fail')}>{c.err}</td>
              <td className="font-code">"{show(c.data)}"</td>
            </tr>
          ))}
        </tbody>
      </table>

      <div className="grid gap-1 rounded border border-line p-3 text-xs">
        <div>
          <span className="text-muted">Total lu : </span>
          <span className="font-code text-pass">"{show(out)}"</span>
          <span className="text-muted"> ({out.length} octets, {calls.length} appels)</span>
        </div>
        {tee && (
          <div>
            <span className="text-muted">log.String() : </span>
            <span className="font-code">"{show(out)}"</span>
            <span className="text-muted"> : TeeReader écrit exactement ce qui est lu, au fil des appels.</span>
          </div>
        )}
        <div className="text-muted">
          Un petit tampon multiplie les appels sans changer le résultat. MultiReader ne mélange jamais deux sources dans un
          même appel. Ici, comme strings.Reader, chaque lecteur signale la fin par un dernier appel (0, io.EOF) ; d'autres
          lecteurs renvoient les derniers octets et io.EOF ensemble.
        </div>
      </div>
    </div>
  )
}
