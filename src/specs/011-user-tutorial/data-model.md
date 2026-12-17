# Data Model: Interactive User Tutorial (TASK-93)

## Types (`src/client/features/tutorial/tutorial-state.ts`)

### `TutorialStatus`
- `"unseen"` — No valid record stored for this learner yet.
- `"completed"` — Learner finished the walkthrough (`Finish` on the last step).
- `"dismissed"` — Learner skipped or closed the walkthrough early (`Skip`, `Close`, `Escape`, backdrop click).

### `TutorialStep`
| Field | Type | Description |
| --- | --- | --- |
| `id` | `string` | Stable step identifier (`"map"`, `"sectors"`, `"nexus"`, `"words"`, `"birdie-hero"`) |
| `eyebrow` | `string` | Short uppercase category label |
| `title` | `string` | Step heading |
| `summary` | `string` | Concise 1–2 sentence explanation |
| `tips` | `readonly string[]` | 2–3 concrete actionable bullet tips |
| `visual` | `{ kind: "icon"; name: PixelIconName } \| { kind: "portrait"; who: CharacterId }` | Pixel-art visual badge reusing `PixelCanvas` |
| `ctaLabel` | `string` | Label for the optional quick-jump button |
| `route` | `string` | Target learner route for quick-jump |

## Persistence Contract
- **Storage Key**: `littlebird.tutorial.v1.<userId>`
- **Stored Value**: `"completed"` or `"dismissed"`
- **Fallback**: Any missing, unknown, or unreadable value resolves to `"unseen"`.
