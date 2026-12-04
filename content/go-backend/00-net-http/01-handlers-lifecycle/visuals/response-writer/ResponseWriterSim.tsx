import { useState } from 'react'

export const id = 'gob-ch00-response-writer'

// Comportement relevé avec Go 1.27 (net/http, HTTP/1.1) : en-têtes figés au premier WriteHeader
// ou Write, 200 implicite, Content-Type deviné sur le corps, corps refusé pour 204,
// « superfluous response.WriteHeader call » au second WriteHeader.
type Call =
  | { op: 'set'; key: string; value: string }
  | { op: 'status'; code: number }
  | { op: 'write'; body: string }

const CALLS: { label: string; call: Call }[] = [
  { label: 'w.Header().Set("Content-Type", "application/json")', call: { op: 'set', key: 'Content-Type', value: 'application/json' } },
  { label: 'w.Header().Set("Location", "/orders/7")', call: { op: 'set', key: 'Location', value: '/orders/7' } },
  { label: 'w.WriteHeader(201)', call: { op: 'status', code: 201 } },
  { label: 'w.WriteHeader(500)', call: { op: 'status', code: 500 } },
  { label: 'w.WriteHeader(204)', call: { op: 'status', code: 204 } },
  { label: 'w.Write([]byte(`{"id":7}`))', call: { op: 'write', body: '{"id":7}' } },
  { label: 'w.Write([]byte("<p>ok</p>"))', call: { op: 'write', body: '<p>ok</p>' } },
]

const REASON: Record<number, string> = { 200: 'OK', 201: 'Created', 204: 'No Content', 500: 'Internal Server Error' }

type Step = { label: string; note: string; ok: boolean }
type Result = {
  steps: Step[]
  status: number
  headers: [string, string][]
  body: string
  logs: string[]
}

function sniff(body: string): string {
  return body.trimStart().startsWith('<') ? 'text/html; charset=utf-8' : 'text/plain; charset=utf-8'
}

function simulate(calls: { label: string; call: Call }[]): Result {
  const live = new Map<string, string>()
  let sent: Map<string, string> | null = null
  let status = 0
  let body = ''
  const logs: string[] = []
  const steps: Step[] = []

  const freeze = (code: number) => {
    status = code
    sent = new Map(live)
  }

  for (const { label, call } of calls) {
    if (call.op === 'set') {
      live.set(call.key, call.value)
      steps.push(
        sent
          ? { label, note: "modifie la table en mémoire, mais les en-têtes sont déjà figés : le client ne le verra pas", ok: false }
          : { label, note: 'en-tête noté, il partira avec le statut', ok: true },
      )
    } else if (call.op === 'status') {
      if (sent) {
        logs.push('http: superfluous response.WriteHeader call from main.handler (main.go:NN)')
        steps.push({ label, note: `ignoré : le statut ${status} est déjà choisi (ligne dans le journal)`, ok: false })
      } else {
        freeze(call.code)
        steps.push({ label, note: `statut ${call.code} choisi, en-têtes figés`, ok: true })
      }
    } else {
      let implicit = false
      if (!sent) {
        freeze(200)
        implicit = true
      }
      const frozen: Map<string, string> = sent ?? new Map<string, string>()
      if (status === 204) {
        steps.push({ label, note: 'refusé : un 204 n’a pas de corps (Write renvoie http.ErrBodyNotAllowed)', ok: false })
        continue
      }
      if (body === '' && !frozen.has('Content-Type')) frozen.set('Content-Type', sniff(call.body))
      body += call.body
      steps.push({
        label,
        note: implicit ? 'pas de WriteHeader avant : 200 implicite, en-têtes figés, corps écrit' : 'corps écrit',
        ok: true,
      })
    }
  }

  if (!sent) freeze(200)
  const final: Map<string, string> = sent ?? new Map<string, string>()
  if (status !== 204) final.set('Content-Length', String(new TextEncoder().encode(body).length))
  return { steps, status, headers: [...final.entries()], body, logs }
}

export default function ResponseWriterSim() {
  const [seq, setSeq] = useState<{ label: string; call: Call }[]>([])
  const res = simulate(seq)

  return (
    <div className="grid gap-4">
      <div className="grid gap-1">
        <div className="text-xs text-muted">Compose le handler (8 appels au plus) :</div>
        {CALLS.map((c) => (
          <button
            key={c.label}
            type="button"
            disabled={seq.length >= 8}
            onClick={() => setSeq([...seq, c])}
            className="rounded border border-line px-2 py-1 text-left font-code text-xs hover:border-accent"
          >
            + {c.label}
          </button>
        ))}
        <button type="button" onClick={() => setSeq([])} className="mt-1 rounded border border-line px-2 py-1 text-xs text-muted">
          Réinitialiser
        </button>
      </div>

      <div className="rounded border border-line p-2 font-code text-xs">
        <div className="text-muted">{'func handler(w http.ResponseWriter, r *http.Request) {'}</div>
        {res.steps.length === 0 && <div className="pl-4 text-muted">{'// rien'}</div>}
        {res.steps.map((s, i) => (
          <div key={i} className="pl-4">
            <span>{s.label}</span>
            <span className={`ml-2 ${s.ok ? 'text-pass' : 'text-fail'}`}>{`// ${s.note}`}</span>
          </div>
        ))}
        <div className="text-muted">{'}'}</div>
      </div>

      <div className="grid gap-2 sm:grid-cols-2">
        <div className="rounded border border-accent bg-accent/10 p-2 font-code text-xs">
          <div className="mb-1 text-muted">Ce que le client reçoit</div>
          <div>
            HTTP/1.1 {res.status} {REASON[res.status] ?? ''}
          </div>
          {res.headers.map(([k, v]) => (
            <div key={k}>
              {k}: {v}
            </div>
          ))}
          <div className="mt-1">{res.body === '' ? <span className="text-muted">(corps vide)</span> : res.body}</div>
        </div>
        <div className="rounded border border-line p-2 font-code text-xs">
          <div className="mb-1 text-muted">Journal du serveur</div>
          {res.logs.length === 0 ? <span className="text-muted">(rien)</span> : res.logs.map((l, i) => <div key={i} className="text-fail">{l}</div>)}
        </div>
      </div>
      <p className="text-xs text-muted">
        Règle : en-têtes, puis statut, puis corps. Le premier WriteHeader ou le premier Write fige le statut et les en-têtes ; le
        reste est ignoré sans erreur. Les en-têtes Date et la casse exacte sont omis. Comportement relevé avec Go 1.27.
      </p>
    </div>
  )
}
