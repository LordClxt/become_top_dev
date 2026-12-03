import { useState } from 'react'

export const id = 'go-ch11-time-layout'

// Instant affiché : jeudi 3 décembre 2026, 14:05:09,123 à Paris (CET, +01:00).
const T = { y: 2026, mo: 12, d: 3, h: 14, mi: 5, s: 9, ms: 123, wd: 'Thursday', mon: 'December' }

const pad = (n: number, w = 2) => String(n).padStart(w, '0')

// Éléments reconnus, du plus long au plus court, comme dans le paquet time.
const TOKENS: [string, string, string][] = [
  ['January', T.mon, 'mois en toutes lettres'],
  ['Monday', T.wd, 'jour de la semaine'],
  ['-07:00', '+01:00', 'décalage avec deux-points'],
  ['Z07:00', '+01:00', 'décalage, ou Z en UTC'],
  ['-0700', '+0100', 'décalage'],
  ['2006', String(T.y), 'année'],
  ['.000', '.' + pad(T.ms, 3), 'millisecondes'],
  ['Jan', T.mon.slice(0, 3), 'mois abrégé'],
  ['Mon', T.wd.slice(0, 3), 'jour abrégé'],
  ['MST', 'CET', 'abréviation du fuseau'],
  ['-07', '+01', 'décalage en heures'],
  ['15', pad(T.h), 'heure sur 24 h'],
  ['01', pad(T.mo), 'mois sur 2 chiffres'],
  ['02', pad(T.d), 'jour sur 2 chiffres'],
  ['_2', ' ' + T.d, 'jour complété par une espace'],
  ['03', pad(T.h % 12 || 12), 'heure sur 12 h'],
  ['04', pad(T.mi), 'minutes'],
  ['05', pad(T.s), 'secondes'],
  ['06', pad(T.y % 100), 'année sur 2 chiffres'],
  ['PM', T.h >= 12 ? 'PM' : 'AM', 'AM/PM'],
  ['pm', T.h >= 12 ? 'pm' : 'am', 'am/pm'],
  ['1', String(T.mo), 'mois'],
  ['2', String(T.d), 'jour'],
  ['3', String(T.h % 12 || 12), 'heure sur 12 h'],
  ['4', String(T.mi), 'minutes'],
  ['5', String(T.s), 'secondes'],
]

type Part = { text: string; out: string; label: string | null }

function tokenize(layout: string): Part[] {
  const parts: Part[] = []
  let lit = ''
  let i = 0
  while (i < layout.length) {
    const hit = TOKENS.find(([tok]) => layout.startsWith(tok, i))
    if (hit) {
      if (lit) parts.push({ text: lit, out: lit, label: null })
      lit = ''
      parts.push({ text: hit[0], out: hit[1], label: hit[2] })
      i += hit[0].length
    } else {
      lit += layout[i]
      i++
    }
  }
  if (lit) parts.push({ text: lit, out: lit, label: null })
  return parts
}

const PRESETS = ['2006-01-02 15:04:05', '02/01/2006 15h04', '2006-02-01', 'Monday 2 January 2006, 3:04PM MST', '2006-01-02T15:04:05Z07:00', 'Le 2 du mois']

export default function TimeLayout() {
  const [layout, setLayout] = useState<string>(PRESETS[0] ?? '')
  const parts = tokenize(layout)
  return (
    <div className="grid gap-4">
      <p className="text-xs text-muted">
        Date de référence : <span className="font-code">Mon Jan 2 15:04:05 MST 2006</span>, soit 01/02 03:04:05PM
        &apos;06 -0700. Instant affiché : jeudi 3 décembre 2026, 14:05:09,123, à Paris.
      </p>
      <div className="flex flex-wrap gap-2 text-xs">
        {PRESETS.map((p) => (
          <button
            key={p}
            type="button"
            onClick={() => setLayout(p)}
            className={'rounded border px-2 py-1 font-code ' + (p === layout ? 'border-accent bg-accent/10' : 'border-line')}
          >
            {p}
          </button>
        ))}
      </div>
      <input
        className="rounded border border-line bg-ink p-2 font-code text-sm"
        value={layout}
        onChange={(e) => setLayout(e.target.value)}
        aria-label="format"
      />
      <div className="flex flex-wrap gap-1">
        {parts.map((p, i) => (
          <div
            key={i}
            className={'grid rounded border px-2 py-1 text-center text-xs ' + (p.label ? 'border-accent bg-accent/10' : 'border-line')}
          >
            <span className="font-code">{JSON.stringify(p.text).slice(1, -1).replace(/ /g, '␣')}</span>
            <span className="font-code text-pass">{p.out.replace(/ /g, '␣')}</span>
            <span className="text-muted">{p.label ?? 'tel quel'}</span>
          </div>
        ))}
      </div>
      <div className="rounded border border-line p-3 text-sm">
        <span className="text-muted">t.Format(&quot;{layout}&quot;) → </span>
        <span className="font-code text-pass">{parts.map((p) => p.out).join('')}</span>
      </div>
      <p className="text-xs text-muted">
        Tout ce qui n&apos;est pas reconnu est recopié tel quel : « Le » reste « Le », mais le « 2 » de « du mois » devient le
        jour. Et 2006-02-01 donne l&apos;année, le jour puis le mois, sans aucune erreur.
      </p>
    </div>
  )
}
