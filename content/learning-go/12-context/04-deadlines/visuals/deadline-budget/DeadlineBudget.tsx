import { useState } from 'react'

export const id = 'go-ch12-deadline-budget'

const SCALE = 5 // secondes affichées

function Bar({ label, end, color, note }: { label: string; end: number; color: string; note: string }) {
  return (
    <div className="grid gap-0.5 text-xs">
      <div className="flex justify-between">
        <span className="font-code">{label}</span>
        <span className="text-muted">{note}</span>
      </div>
      <div className="h-3 rounded border border-line">
        <div className={`h-full rounded ${color}`} style={{ width: `${Math.min(end / SCALE, 1) * 100}%` }} />
      </div>
    </div>
  )
}

function Slider(props: { label: string; value: number; min: number; max: number; onChange: (v: number) => void }) {
  return (
    <label className="grid gap-1 text-xs">
      <span className="text-muted">
        {props.label} : {props.value.toFixed(1)} s
      </span>
      <input
        type="range"
        min={props.min}
        max={props.max}
        step={0.1}
        value={props.value}
        onChange={(e) => props.onChange(Number(e.target.value))}
      />
    </label>
  )
}

export default function DeadlineBudget() {
  const [parent, setParent] = useState(2)
  const [asked, setAsked] = useState(3)
  const [keep, setKeep] = useState(0.5)
  const [now, setNow] = useState(0)

  // WithTimeout(parent, asked) : l'enfant ne vit pas plus longtemps que son parent.
  const plain = Math.min(parent, asked)
  // Reserve(parent, keep, asked) du lab : échéance du parent moins keep, ou maintenant plus asked.
  const noTime = parent <= keep
  const reserved = noTime ? 0 : Math.min(parent - keep, asked)
  const reservedByBudget = !noTime && reserved < parent

  const status = (end: number, ownCause: string | null) => {
    if (now < end) return 'Err = nil'
    return ownCause ? `Err = DeadlineExceeded, Cause = ${ownCause}` : 'Err = DeadlineExceeded'
  }

  return (
    <div className="grid gap-4">
      <div className="grid gap-3 sm:grid-cols-2">
        <Slider label="Délai de la requête (parent)" value={parent} min={0.5} max={5} onChange={setParent} />
        <Slider label="Délai demandé pour l'appel" value={asked} min={0.5} max={5} onChange={setAsked} />
        <Slider label="Réserve gardée par l'appelant (keep)" value={keep} min={0} max={2} onChange={setKeep} />
        <Slider label="Instant observé" value={now} min={0} max={5} onChange={setNow} />
      </div>

      <div className="relative grid gap-3">
        <Bar label="parent : WithTimeout(bg, parent)" end={parent} color="bg-accent/10" note={status(parent, null)} />
        <Bar
          label="appel : WithTimeout(parent, demandé)"
          end={plain}
          color="bg-accent/10"
          note={`${status(plain, null)}${asked > parent ? ' (borné par le parent)' : ''}`}
        />
        {noTime ? (
          <div className="text-xs text-fail">Reserve : ErrNoTime, il reste moins que la réserve. Aucun appel n'est lancé.</div>
        ) : (
          <Bar
            label="appel : Reserve(parent, keep, demandé)"
            end={reserved}
            color="bg-accent/10"
            note={status(reserved, reservedByBudget ? 'ErrBudget' : null)}
          />
        )}
        <div
          className="pointer-events-none absolute top-0 h-full border-l border-fail"
          style={{ left: `${Math.min(now / SCALE, 1) * 100}%` }}
        />
      </div>
      <p className="text-xs text-muted">
        À essayer : parent 2 s, appel 3 s. Le WithTimeout de l'appel expire à 2 s, avec son parent. Avec une réserve de
        0,5 s, l'appel s'arrête à 1,5 s et laisse à la requête le temps de répondre proprement.
      </p>
    </div>
  )
}
