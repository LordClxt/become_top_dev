import { useState } from 'react'

export const id = 'go-ch09-import-rules'

// Arbre du module github.com/acme/relay (chemins relatifs au module).
const PKGS = [
  '(racine)',
  'cmd/relay',
  'internal/config',
  'jobs',
  'jobs/internal/codec',
  'jobs/store',
  'web',
  'web/internal/session',
]

const MODULE = 'github.com/acme/relay'

const full = (p: string) => (p === '(racine)' ? MODULE : `${MODULE}/${p}`)

// Un package dont le chemin contient /internal/ (ou se termine par /internal) ne peut être importé
// que par le code situé sous le parent du répertoire internal.
function allowedRoot(target: string): string | null {
  const parts = full(target).split('/')
  const i = parts.lastIndexOf('internal')
  if (i < 0) return null
  return parts.slice(0, i).join('/')
}

function check(importer: string, target: string): { ok: boolean; msg: string } {
  if (importer === target) return { ok: false, msg: 'Un package ne s’importe pas lui-même.' }
  const root = allowedRoot(target)
  if (root === null) return { ok: true, msg: `${full(target)} n’est pas sous un répertoire internal : tout le monde peut l’importer, y compris d’autres modules.` }
  const imp = full(importer)
  const ok = imp === root || imp.startsWith(root + '/')
  return ok
    ? { ok: true, msg: `Autorisé : ${imp} est sous ${root}, le parent du répertoire internal.` }
    : { ok: false, msg: `use of internal package ${full(target)} not allowed : seul le code sous ${root} peut l’importer.` }
}

export default function ImportRules() {
  const [importer, setImporter] = useState('cmd/relay')
  const [target, setTarget] = useState('jobs/internal/codec')
  const res = check(importer, target)
  const root = allowedRoot(target)

  return (
    <div className="grid gap-4">
      <div className="grid gap-3 sm:grid-cols-2">
        <label className="grid gap-1 text-xs">
          <span className="text-muted">Le package qui importe</span>
          <select className="rounded-md border border-line bg-ink p-2 font-code" value={importer} onChange={(e) => setImporter(e.target.value)}>
            {PKGS.map((p) => (
              <option key={p} value={p}>
                {p}
              </option>
            ))}
          </select>
        </label>
        <label className="grid gap-1 text-xs">
          <span className="text-muted">Le package importé</span>
          <select className="rounded-md border border-line bg-ink p-2 font-code" value={target} onChange={(e) => setTarget(e.target.value)}>
            {PKGS.filter((p) => p !== '(racine)').map((p) => (
              <option key={p} value={p}>
                {p}
              </option>
            ))}
          </select>
        </label>
      </div>
      <ul className="grid gap-1 rounded-md border border-line p-3">
        {PKGS.map((p) => {
          const inZone = root !== null && (full(p) === root || full(p).startsWith(root + '/'))
          const depth = p === '(racine)' ? 0 : p.split('/').length
          const mark = p === importer ? '→ importe' : p === target ? '← importé' : ''
          return (
            <li key={p} style={{ marginLeft: depth * 14 }} className={`flex items-center gap-2 rounded px-2 py-0.5 text-xs ${inZone ? 'bg-accent/15' : ''}`}>
              <code className="font-code">{p}</code>
              {mark ? <span className="text-muted">{mark}</span> : null}
            </li>
          )
        })}
      </ul>
      <p className="text-xs text-muted">{root !== null ? `Zone surlignée : le code autorisé à importer ${target}.` : 'Le package importé n’est pas interne : aucune restriction.'}</p>
      <p className={`text-sm ${res.ok ? '' : 'text-fail'}`} role="status">
        {res.ok ? '✓ ' : '✗ '}
        {res.msg}
      </p>
    </div>
  )
}
