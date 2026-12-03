import { useState } from 'react'

export const id = 'go-ch06-embedding-dispatch'

type Mode = 'java' | 'go' | 'fix'

type Step = { code: string; note: string }

const CODE: Record<Mode, string> = {
  java: [
    'class Base {',
    '  String format(String m) { return "[base] " + m; }',
    '  String notify(String m) { return this.format(m); }',
    '}',
    'class Slack extends Base {',
    '  @Override String format(String m) { return ":rocket: " + m; }',
    '}',
    '',
    'new Slack().notify("deploy done");',
  ].join('\n'),
  go: [
    'type Base struct{}',
    'func (Base) Format(m string) string   { return "[base] " + m }',
    'func (b Base) Notify(m string) string { return b.Format(m) }',
    '',
    'type Slack struct{ Base }',
    'func (Slack) Format(m string) string { return ":rocket: " + m }',
    '',
    'Slack{}.Notify("deploy done")',
  ].join('\n'),
  fix: [
    'type Base struct{ format func(string) string }',
    'func (b Base) Notify(m string) string {',
    '\tif b.format != nil {',
    '\t\treturn b.format(m)',
    '\t}',
    '\treturn "[base] " + m',
    '}',
    '',
    'type Slack struct{ Base }',
    'func NewSlack() Slack {',
    '\treturn Slack{Base{format: func(m string) string { return ":rocket: " + m }}}',
    '}',
    '',
    'NewSlack().Notify("deploy done")',
  ].join('\n'),
}

const STEPS: Record<Mode, Step[]> = {
  java: [
    { code: 'new Slack().notify(…)', note: 'Slack hérite de notify : la méthode appelée est celle de Base.' },
    { code: 'this', note: 'Dans notify, this désigne l’objet réel : un Slack.' },
    { code: 'this.format(m)', note: 'Appel virtuel : Java cherche format dans la classe réelle de this, Slack, au moment de l’exécution.' },
    { code: '":rocket: deploy done"', note: 'C’est la version redéfinie qui s’exécute : dispatch dynamique.' },
  ],
  go: [
    { code: 'Slack{}.Notify(…)', note: 'Notify est promue depuis Base : le compilateur réécrit l’appel en s.Base.Notify(…).' },
    { code: 'b Base', note: 'Le récepteur de Notify est le champ embarqué, un Base. Notify ne sait pas qu’il vit dans un Slack.' },
    { code: 'b.Format(m)', note: 'b est un Base : b.Format désigne Base.Format, choisi à la compilation. Slack.Format n’est jamais consulté.' },
    { code: '"[base] deploy done"', note: 'Pas de dispatch dynamique par l’embedding. Le Format de Slack ne sert que si on l’appelle sur un Slack.' },
  ],
  fix: [
    { code: 'NewSlack()', note: 'Le constructeur range dans la base la fonction de mise en forme propre à Slack.' },
    { code: 'b Base', note: 'Notify reçoit toujours un Base… mais ce Base contient maintenant un comportement fourni de l’extérieur.' },
    { code: 'b.format(m)', note: 'Notify appelle la fonction qu’on lui a donnée : le choix se fait à l’exécution, par la valeur du champ.' },
    { code: '":rocket: deploy done"', note: 'Le comportement varie parce qu’il est passé en paramètre (fonction ou interface), pas parce qu’un type en embarque un autre.' },
  ],
}

const LABELS: Record<Mode, string> = { java: 'Java : extends', go: 'Go : embedding', fix: 'Go : champ fonction' }

export default function EmbeddingDispatch() {
  const [mode, setMode] = useState<Mode>('go')
  const [step, setStep] = useState(0)
  const steps = STEPS[mode]
  const current = steps[step]!

  return (
    <div className="grid gap-4">
      <div className="flex flex-wrap gap-2" role="tablist" aria-label="Langage">
        {(Object.keys(LABELS) as Mode[]).map((m) => (
          <button
            key={m}
            type="button"
            role="tab"
            aria-selected={mode === m}
            onClick={() => {
              setMode(m)
              setStep(0)
            }}
            className={`rounded-md border px-3 py-1 text-xs ${mode === m ? 'border-accent bg-accent/10' : 'border-line'}`}
          >
            {LABELS[m]}
          </button>
        ))}
      </div>
      <pre className="overflow-x-auto rounded-md border border-line bg-ink/40 p-4 font-code text-xs leading-6 [tab-size:4]">{CODE[mode]}</pre>
      <ol className="grid gap-2 text-sm">
        {steps.map((s, i) => (
          <li key={i}>
            <button
              type="button"
              onClick={() => setStep(i)}
              aria-current={i === step ? 'step' : undefined}
              className={`w-full rounded-md border p-2 text-left ${i === step ? 'border-accent bg-accent/10' : 'border-line'} ${i > step ? 'opacity-50' : ''}`}
            >
              <span className="mr-2 text-xs text-muted">{i + 1}.</span>
              <code className="font-code text-xs">{s.code}</code>
            </button>
          </li>
        ))}
      </ol>
      <p className="text-sm" role="status">{current.note}</p>
      <div className="flex gap-2">
        <button type="button" className="rounded-md border border-line px-3 py-1 text-xs" disabled={step === 0} onClick={() => setStep(step - 1)}>
          Étape précédente
        </button>
        <button type="button" className="rounded-md border border-line px-3 py-1 text-xs" disabled={step === steps.length - 1} onClick={() => setStep(step + 1)}>
          Étape suivante
        </button>
      </div>
    </div>
  )
}
