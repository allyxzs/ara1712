# ARA 1712 — Strength Training Log

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="ARA 1712 logo">

**Sets, reps and progressive overload — plate by plate, on your own machine.**

ARA 1712 is a local, private strength-training log. Record sessions (exercise,
date, sets with weight, reps and optional RPE) and it computes training
volume, estimated one-rep max (Epley), progress from your first to your latest
session, a next-session load suggestion (add 2.5 kg, repeat, or deload 5%)
and exactly which plates to put on each side of the bar. The web UI is built
around a barbell plate stack: type a target weight and watch the plates load.

![print](assets/print.png)

## What it does

- Per-exercise report: sessions, sets, reps, volume (kg), max weight, best
  estimated 1RM, progress % between first and latest session.
- Progressive-overload advice from the latest session: all sets ≥ 5 reps at
  RPE ≤ 8.5 → add 2.5 kg; any set at RPE ≥ 9.5 → deload 5%; otherwise repeat.
- Plate calculator for 20/15/10 kg bars with standard plates
  (25/20/15/10/5/2.5/1.25 kg), heaviest innermost — and an honest error when a
  weight cannot be loaded exactly.
- Trilingual interface (English default, Português, Español) with the choice
  saved in `localStorage`. No account, no cloud, no telemetry: the server
  listens only on `127.0.0.1:17120` and uses only the Go standard library.

## Demo (deterministic, offline)

```text
$ ./bin/ara1712 demo
ARA 1712 — Strength Training Log (demo, 2026-12-18)
- Bench Press     e1RM   87.5 kg  progress  +4.2%  volume     3618 kg  next   77.5 kg (add-load) plates/side [25 2.5 1.25]
- Deadlift        e1RM  176.0 kg  progress +10.9%  volume     2970 kg  next  152.5 kg (deload) plates/side [25 25 15 1.25]
- Overhead Press  e1RM   58.3 kg  progress  +8.0%  volume     2415 kg  next   52.5 kg (add-load) plates/side [15 1.25]
- Squat           e1RM  128.3 kg  progress +10.0%  volume     4615 kg  next  110.0 kg (repeat) plates/side [25 20]
total volume 13618 kg · 33 sets · 165 reps · heaviest Deadlift 160.0 kg
```

![chart](assets/grafico.svg)

## Run it

```sh
./bin/ara1712 demo                                # deterministic demo
./bin/ara1712 analyze exemplo/sessions.json       # your own log (JSON)
./bin/ara1712 analyze exemplo/sessions.json --lang pt
./bin/ara1712 grafico assets/grafico.svg          # regenerate the chart
./bin/ara1712 serve                               # http://127.0.0.1:17120
./bin/ara1712 --version
```

Input format: `{"sessions":[{"date":"2026-12-18","exercise":"Squat","sets":[{"weightKg":100,"reps":5,"rpe":8}]}]}`
— see [`exemplo/sessions.json`](exemplo/sessions.json).

## API (local only)

| Endpoint | Description |
| --- | --- |
| `GET /api/health` | `{"ok":true,"agente":"ara1712","porta":17120}` |
| `GET /api/demo` | Demo summary as JSON |
| `POST /api/analyze` | Body `{"sessions":[...]}` → summary JSON |
| `POST /api/plates` | Body `{"targetKg":112.5,"barKg":20}` → plates per side |

## Tests

```sh
make check   # go vet + go test + chart diff + demo + example
```

Tests cover the Epley estimate, plate loading (including impossible weights),
demo totals and advice rules, input validation, the HTTP API, and that the
page ships complete EN/PT/ES dictionaries with identical keys and that the
three READMEs exist and link to each other.

## Privacy and honest limits

Everything runs locally; your log never leaves the machine. The estimated 1RM
(Epley formula) and next-load advice are simple training aids, **not medical
or coaching advice**: they do not know about pain, technique, sleep or injury
history. Listen to your body and consult a qualified professional for pain,
rehabilitation or serious programming. Demo data is fictional and fixed.

## License

MIT © 2026 allyxzs — see [LICENSE](LICENSE).
