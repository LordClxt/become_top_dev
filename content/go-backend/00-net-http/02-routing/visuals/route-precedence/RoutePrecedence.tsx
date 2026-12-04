import { useState } from 'react'

export const id = 'gob-ch00-route-precedence'

// Réponses relevées avec Go 1.27 (http.ServeMux + httptest) pour ces motifs et ces requêtes.
const PATTERNS = [
  'GET /orders/{id}',
  'GET /orders/latest',
  'POST /orders',
  'GET /orders/{id}/files/{rest...}',
  'GET /{$}',
  '/static/',
  'PUT /items/{id}',
  'DELETE /items/{id}',
] as const

type Pattern = (typeof PATTERNS)[number]

type Case = {
  req: string
  path: Pattern[] // motifs dont le chemin correspond
  method: Pattern[] // parmi eux, ceux dont la méthode correspond aussi
  winner: Pattern | null
  response: string
  why: string
}

const FIRST: Case = {
  req: 'GET /orders/latest',
  path: ['GET /orders/{id}', 'GET /orders/latest'],
  method: ['GET /orders/{id}', 'GET /orders/latest'],
  winner: 'GET /orders/latest',
  response: '200 — latest',
  why: "Les deux motifs correspondent. /orders/latest ne correspond qu'à un chemin, /orders/{id} à tous ceux de deux segments : le premier est plus précis et gagne, quel que soit l'ordre d'enregistrement.",
}

const CASES: Case[] = [
  FIRST,
  {
    req: 'GET /orders/7',
    path: ['GET /orders/{id}'],
    method: ['GET /orders/{id}'],
    winner: 'GET /orders/{id}',
    response: '200 — show, PathValue("id") = "7"',
    why: 'Un seul motif correspond. Le joker {id} prend un segment entier.',
  },
  {
    req: 'HEAD /orders/7',
    path: ['GET /orders/{id}'],
    method: ['GET /orders/{id}'],
    winner: 'GET /orders/{id}',
    response: '200 — show (sans corps)',
    why: 'Un motif GET correspond aussi à HEAD. Toutes les autres méthodes doivent être égales.',
  },
  {
    req: 'DELETE /orders/7',
    path: ['GET /orders/{id}'],
    method: [],
    winner: null,
    response: '405 Method Not Allowed — Allow: GET, HEAD',
    why: "Le chemin correspond à un motif, mais pas la méthode : le ServeMux répond 405 et liste les méthodes possibles dans Allow.",
  },
  {
    req: 'GET /orders/7/',
    path: [],
    method: [],
    winner: null,
    response: '404 page not found',
    why: "La barre finale ajoute un segment vide : {id} ne correspond qu'à /orders/7. Aucun motif, donc 404.",
  },
  {
    req: 'GET /orders',
    path: ['POST /orders'],
    method: [],
    winner: null,
    response: '405 Method Not Allowed — Allow: POST',
    why: 'Seul POST /orders a ce chemin. GET /orders/{id} exige un second segment.',
  },
  {
    req: 'GET /orders/7/files/a/b.pdf',
    path: ['GET /orders/{id}/files/{rest...}'],
    method: ['GET /orders/{id}/files/{rest...}'],
    winner: 'GET /orders/{id}/files/{rest...}',
    response: '200 — id = "7", rest = "a/b.pdf"',
    why: 'Un joker terminé par ... prend tout le reste du chemin, barres comprises.',
  },
  {
    req: 'GET /',
    path: ['GET /{$}'],
    method: ['GET /{$}'],
    winner: 'GET /{$}',
    response: '200 — home',
    why: '{$} ancre la fin : ce motif ne correspond qu’au chemin /.',
  },
  {
    req: 'GET /nope',
    path: [],
    method: [],
    winner: null,
    response: '404 page not found',
    why: 'Sans {$}, le motif / aurait tout attrapé. Avec {$}, seul / correspond.',
  },
  {
    req: 'GET /static',
    path: [],
    method: [],
    winner: null,
    response: '307 Temporary Redirect — Location: /static/',
    why: "/static/ est un sous-arbre. Une requête pour sa racine sans la barre finale est redirigée vers /static/.",
  },
  {
    req: 'POST /static/x',
    path: ['/static/'],
    method: ['/static/'],
    winner: '/static/',
    response: '200 — static',
    why: 'Un motif sans méthode correspond à toutes les méthodes. Un motif terminé par / prend tout le sous-arbre.',
  },
  {
    req: 'GET /items/3',
    path: ['PUT /items/{id}', 'DELETE /items/{id}'],
    method: [],
    winner: null,
    response: '405 Method Not Allowed — Allow: DELETE, PUT',
    why: 'Deux motifs ont ce chemin, aucun pour GET. Allow les liste par ordre alphabétique.',
  },
  {
    req: 'GET /orders//7',
    path: [],
    method: [],
    winner: null,
    response: '307 Temporary Redirect — Location: /orders/7',
    why: 'Le ServeMux nettoie le chemin (barres doublées, . et ..) avant de router, par une redirection.',
  },
]

export default function RoutePrecedence() {
  const [idx, setIdx] = useState(0)
  const c = CASES[idx] ?? FIRST

  return (
    <div className="grid gap-4">
      <div className="flex flex-wrap gap-1">
        {CASES.map((k, i) => (
          <button
            key={k.req}
            type="button"
            onClick={() => setIdx(i)}
            className={`rounded border px-2 py-1 font-code text-xs ${i === idx ? 'border-accent bg-accent/10' : 'border-line'}`}
          >
            {k.req}
          </button>
        ))}
      </div>
      <table className="w-full text-xs">
        <thead>
          <tr className="text-muted">
            <th className="p-1 text-left">Motif enregistré</th>
            <th className="p-1">Chemin</th>
            <th className="p-1">Méthode</th>
          </tr>
        </thead>
        <tbody>
          {PATTERNS.map((p) => {
            const pathOk = c.path.includes(p)
            const methodOk = c.method.includes(p)
            const win = c.winner === p
            return (
              <tr key={p} className={`border-t border-line ${win ? 'bg-accent/10' : ''}`}>
                <td className="p-1 font-code">
                  {p}
                  {win && <span className="ml-2 text-pass">← gagne</span>}
                </td>
                <td className={`p-1 text-center ${pathOk ? 'text-pass' : 'text-muted'}`}>{pathOk ? '✓' : '—'}</td>
                <td className={`p-1 text-center ${methodOk ? 'text-pass' : pathOk ? 'text-fail' : 'text-muted'}`}>
                  {pathOk ? (methodOk ? '✓' : '✗') : '—'}
                </td>
              </tr>
            )
          })}
        </tbody>
      </table>
      <div className={`rounded border border-line p-2 font-code text-xs ${c.winner ? 'text-pass' : 'text-fail'}`}>{c.response}</div>
      <p className="text-xs text-muted">{c.why}</p>
      <p className="text-xs text-muted">
        Étapes : nettoyer le chemin (sinon redirection), garder les motifs dont le chemin correspond, puis ceux dont la méthode
        correspond. Aucun au départ : 404. Des chemins mais aucune méthode : 405 avec Allow. Plusieurs : le plus précis gagne.
        Réponses relevées avec Go 1.27.
      </p>
    </div>
  )
}
