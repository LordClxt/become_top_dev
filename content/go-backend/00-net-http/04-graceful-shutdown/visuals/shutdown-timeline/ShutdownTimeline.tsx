import { useState } from 'react'

export const id = 'gob-ch00-shutdown-timeline'

// Comportement relevé avec Go 1.27 : Serve rend ErrServerClosed dès l'appel à Shutdown ; les
// connexions inactives sont fermées aussitôt ; une connexion active finit sa requête puis est
// fermée ; une nouvelle connexion est refusée ; à l'échéance, Shutdown rend
// context.DeadlineExceeded sans fermer les connexions actives (d'où Close dans Run).
type Grace = 1 | 5
type Step = { t: number; label: string }

const STEPS: Step[] = [
  { t: -1, label: 'avant SIGTERM' },
  { t: 0, label: 't = 0 : SIGTERM, Shutdown(ctx)' },
  { t: 0.1, label: 't = 0,1 s' },
  { t: 0.3, label: 't = 0,3 s' },
  { t: 1, label: 't = 1 s' },
  { t: 3, label: 't = 3 s' },
]

type Conn = { name: string; desc: string; state: (t: number, grace: Grace) => { text: string; tone: 'ok' | 'bad' | 'muted' | 'run' } }

const CONNS: Conn[] = [
  {
    name: 'A',
    desc: 'keep-alive inactive',
    state: (t) => (t < 0 ? { text: 'inactive, attend une requête', tone: 'muted' } : { text: 'fermée aussitôt (inactive)', tone: 'muted' }),
  },
  {
    name: 'B',
    desc: 'requête de 0,3 s',
    state: (t) =>
      t < 0.3 ? { text: 'requête en cours', tone: 'run' } : { text: 'réponse 200 envoyée, puis connexion fermée', tone: 'ok' },
  },
  {
    name: 'C',
    desc: 'requête de 3 s (export)',
    state: (t, grace) => {
      if (grace === 1 && t >= 1) return { text: 'délai dépassé : contexte annulé, connexion fermée par Close', tone: 'bad' }
      if (t >= 3) return { text: 'réponse 200 envoyée, puis connexion fermée', tone: 'ok' }
      return { text: 'requête en cours', tone: 'run' }
    },
  },
  {
    name: 'D',
    desc: 'nouveau client à 0,1 s',
    state: (t) =>
      t < 0.1 ? { text: '—', tone: 'muted' } : { text: 'connexion refusée : le listener est fermé', tone: 'bad' },
  },
]

const TONE: Record<string, string> = { ok: 'text-pass', bad: 'text-fail', muted: 'text-muted', run: '' }

export default function ShutdownTimeline() {
  const [step, setStep] = useState(0)
  const [grace, setGrace] = useState<Grace>(5)
  const cur = STEPS[step] ?? STEPS[0] ?? { t: -1, label: '' }
  const t = cur.t

  const serve = t < 0 ? 'Serve(ln) : en cours' : 'Serve(ln) a rendu http.ErrServerClosed (dès t = 0)'
  let shutdown = 'Shutdown : pas encore appelé'
  if (t >= 0) {
    if (grace === 1) shutdown = t >= 1 ? 'Shutdown a rendu context.DeadlineExceeded (t = 1 s)' : 'Shutdown attend les connexions actives…'
    else shutdown = t >= 3 ? 'Shutdown a rendu nil (t ≈ 3 s, toutes les connexions sont fermées)' : 'Shutdown attend les connexions actives…'
  }

  return (
    <div className="grid gap-4">
      <div className="flex flex-wrap items-center gap-2 text-xs">
        <span className="text-muted">Délai de grâce :</span>
        {([5, 1] as Grace[]).map((g) => (
          <button
            key={g}
            type="button"
            onClick={() => setGrace(g)}
            className={`rounded border px-2 py-1 ${g === grace ? 'border-accent bg-accent/10' : 'border-line'}`}
          >
            {g} s
          </button>
        ))}
      </div>
      <div className="flex flex-wrap gap-1">
        {STEPS.map((s, i) => (
          <button
            key={s.label}
            type="button"
            onClick={() => setStep(i)}
            className={`rounded border px-2 py-1 text-xs ${i === step ? 'border-accent bg-accent/10' : 'border-line'}`}
          >
            {s.label}
          </button>
        ))}
      </div>
      <div className="grid gap-2">
        {CONNS.map((c) => {
          const s = c.state(t, grace)
          return (
            <div key={c.name} className="grid grid-cols-[2rem_10rem_1fr] items-center gap-2 rounded border border-line p-2 text-xs">
              <span className="font-code text-base">{c.name}</span>
              <span className="text-muted">{c.desc}</span>
              <span className={TONE[s.tone] ?? ''}>{s.text}</span>
            </div>
          )
        })}
      </div>
      <div className="grid gap-1 rounded border border-line p-2 font-code text-xs">
        <div>{serve}</div>
        <div>{shutdown}</div>
      </div>
      <p className="text-xs text-muted">
        Si main se termine quand Serve rend la main, B et C sont coupées à t = 0. C'est le retour de Shutdown qu'il faut attendre.
        Quand le délai est dépassé, Shutdown rend la main sans rien fermer : à toi d'annuler les contextes et d'appeler Close.
        Comportement relevé avec Go 1.27.
      </p>
    </div>
  )
}
