import { useState } from 'react'

export const id = 'go-ch14-struct-layout'

// Règles de gc sur une machine 64 bits (amd64, arm64) : un type de base est
// aligné sur sa taille, une structure sur le plus grand alignement de ses champs.
type Field = { name: string; type: string; size: number }

const TYPES: Record<string, number> = { bool: 1, uint8: 1, uint16: 2, uint32: 4, int64: 8, uint64: 8 }

const PRESETS: { label: string; fields: Field[] }[] = [
  {
    label: 'Frame (lab)',
    fields: [
      { name: 'Urgent', type: 'bool', size: 1 },
      { name: 'ID', type: 'uint64', size: 8 },
      { name: 'Retried', type: 'bool', size: 1 },
      { name: 'Size', type: 'uint32', size: 4 },
      { name: 'Kind', type: 'uint16', size: 2 },
      { name: 'Acked', type: 'bool', size: 1 },
      { name: 'Deadline', type: 'int64', size: 8 },
      { name: 'Shard', type: 'uint16', size: 2 },
    ],
  },
  {
    label: 'BoolIntBool (livre)',
    fields: [
      { name: 'b', type: 'bool', size: 1 },
      { name: 'i', type: 'int64', size: 8 },
      { name: 'b2', type: 'bool', size: 1 },
    ],
  },
  {
    label: 'Header (lab)',
    fields: [
      { name: 'Magic', type: 'uint16', size: 2 },
      { name: 'Version', type: 'uint8', size: 1 },
      { name: 'Flags', type: 'uint8', size: 1 },
      { name: 'Length', type: 'uint32', size: 4 },
      { name: 'ID', type: 'uint64', size: 8 },
    ],
  },
]

const HUES = [210, 30, 140, 280, 0, 180, 60, 320]

function layout(fields: Field[]) {
  let off = 0
  let maxAlign = 1
  const placed: { field: Field; offset: number; hue: number }[] = []
  fields.forEach((f, i) => {
    const align = TYPES[f.type] ?? f.size
    maxAlign = Math.max(maxAlign, align)
    off = Math.ceil(off / align) * align
    placed.push({ field: f, offset: off, hue: HUES[i % HUES.length] ?? 0 })
    off += f.size
  })
  const size = Math.ceil(off / maxAlign) * maxAlign
  return { placed, size, used: fields.reduce((s, f) => s + f.size, 0) }
}

export default function StructLayout() {
  const [presetIdx, setPresetIdx] = useState(0)
  const [fields, setFields] = useState<Field[]>(() => [...(PRESETS[0]?.fields ?? [])])

  const { placed, size, used } = layout(fields)
  const owner: (number | null)[] = Array.from({ length: size }, () => null)
  placed.forEach((p, i) => {
    for (let k = 0; k < p.field.size; k++) owner[p.offset + k] = i
  })

  const move = (i: number, d: number) => {
    const j = i + d
    if (j < 0 || j >= fields.length) return
    const next = [...fields]
    const [f] = next.splice(i, 1)
    if (f) next.splice(j, 0, f)
    setFields(next)
  }
  const sortByAlign = () => setFields([...fields].sort((a, b) => (TYPES[b.type] ?? b.size) - (TYPES[a.type] ?? a.size)))
  const choose = (i: number) => {
    setPresetIdx(i)
    setFields([...(PRESETS[i]?.fields ?? [])])
  }

  return (
    <div className="grid gap-4">
      <div className="flex flex-wrap gap-2 text-xs">
        {PRESETS.map((p, i) => (
          <button
            key={p.label}
            type="button"
            onClick={() => choose(i)}
            className={`rounded border px-2 py-1 ${i === presetIdx ? 'border-accent bg-accent/10' : 'border-line'}`}
          >
            {p.label}
          </button>
        ))}
        <button type="button" onClick={sortByAlign} className="rounded border border-line px-2 py-1">
          Trier par alignement décroissant
        </button>
      </div>
      <div className="grid gap-4 sm:grid-cols-[14rem_1fr]">
        <div className="grid content-start gap-1">
          {placed.map((p, i) => (
            <div key={p.field.name} className="flex items-center gap-2 rounded border border-line px-2 py-1 text-xs">
              <span className="inline-block h-3 w-3 rounded" style={{ background: `hsla(${p.hue}, 70%, 55%, 0.6)` }} />
              <span className="font-code flex-1">
                {p.field.name} {p.field.type}
              </span>
              <span className="font-code text-muted">@{p.offset}</span>
              <button type="button" onClick={() => move(i, -1)} className="rounded border border-line px-1" aria-label={`Monter ${p.field.name}`}>
                ↑
              </button>
              <button type="button" onClick={() => move(i, 1)} className="rounded border border-line px-1" aria-label={`Descendre ${p.field.name}`}>
                ↓
              </button>
            </div>
          ))}
        </div>
        <div className="grid content-start gap-1">
          {Array.from({ length: size / 8 }, (_, row) => (
            <div key={row} className="grid grid-cols-[3rem_repeat(8,1fr)] gap-1 text-xs">
              <span className="font-code text-muted">{row * 8}</span>
              {Array.from({ length: 8 }, (_, col) => {
                const idx = owner[row * 8 + col]
                const p = idx == null ? undefined : placed[idx]
                return (
                  <div
                    key={col}
                    className={`h-8 rounded border text-center leading-8 ${p ? 'border-line' : 'border-line text-muted'}`}
                    style={p ? { background: `hsla(${p.hue}, 70%, 55%, 0.35)` } : { backgroundImage: 'repeating-linear-gradient(45deg, transparent 0 4px, rgba(128,128,128,0.25) 4px 6px)' }}
                    title={p ? `${p.field.name} (${p.field.type})` : 'remplissage'}
                  >
                    {p ? p.field.name.slice(0, 3) : ''}
                  </div>
                )
              })}
            </div>
          ))}
        </div>
      </div>
      <div className="grid gap-2 sm:grid-cols-3">
        <div className="rounded border border-line p-2 text-xs">
          <div className="text-muted">unsafe.Sizeof</div>
          <div className="text-lg">{size} octets</div>
        </div>
        <div className="rounded border border-line p-2 text-xs">
          <div className="text-muted">Données utiles</div>
          <div className="text-lg">{used} octets</div>
        </div>
        <div className={`rounded border border-line p-2 text-xs ${size - used >= 8 ? 'text-fail' : 'text-pass'}`}>
          <div className="text-muted">Remplissage</div>
          <div className="text-lg">{size - used} octets</div>
        </div>
      </div>
      <p className="text-xs text-muted">
        Chaque champ commence à un multiple de son alignement (1 pour bool, 2 pour uint16, 4 pour uint32, 8 pour int64 et uint64), puis la
        taille est arrondie au multiple du plus grand alignement. Les cases hachurées sont du remplissage. Règles de gc sur amd64 et arm64,
        vérifiées avec unsafe.Sizeof et unsafe.Offsetof sous Go 1.27.
      </p>
    </div>
  )
}
