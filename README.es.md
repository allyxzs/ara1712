# ARA 1712 — Registro de Entrenamiento de Fuerza

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="logo de ARA 1712">

**Series, repeticiones y sobrecarga progresiva — disco a disco, en tu máquina.**

ARA 1712 es un registro de entrenamiento de fuerza local y privado. Registra
sesiones (ejercicio, fecha, series con peso, repeticiones y RPE opcional) y
calcula el volumen de entrenamiento, el 1RM estimado (Epley), el progreso de
la primera a la última sesión, una sugerencia de carga para la próxima sesión
(subir 2,5 kg, repetir o descargar 5%) y exactamente qué discos poner a cada
lado de la barra. La interfaz web gira en torno a la pila de discos de la
barra: escribe un peso objetivo y mira cómo se cargan los discos.

![print](assets/print.png)

## Qué hace

- Informe por ejercicio: sesiones, series, repeticiones, volumen (kg), peso
  máximo, mejor 1RM estimado y progreso % entre la primera y la última sesión.
- Recomendación de sobrecarga progresiva desde la última sesión: todas las
  series ≥ 5 repeticiones con RPE ≤ 8,5 → +2,5 kg; alguna serie con RPE ≥ 9,5
  → descargar 5%; en caso contrario, repetir.
- Calculadora de discos para barras de 20/15/10 kg con discos estándar
  (25/20/15/10/5/2,5/1,25 kg), el más pesado por dentro — y un error honesto
  cuando un peso no puede cargarse exactamente.
- Interfaz trilingüe (inglés por defecto, portugués, español) con la elección
  guardada en `localStorage`. Sin cuenta, sin nube, sin telemetría: el servidor
  escucha solo en `127.0.0.1:17120` y usa únicamente la biblioteca estándar de Go.

## Demo (determinista, sin conexión)

```text
$ ./bin/ara1712 demo
ARA 1712 — Strength Training Log (demo, 2026-12-18)
- Bench Press     e1RM   87.5 kg  progress  +4.2%  volume     3618 kg  next   77.5 kg (add-load) plates/side [25 2.5 1.25]
- Deadlift        e1RM  176.0 kg  progress +10.9%  volume     2970 kg  next  152.5 kg (deload) plates/side [25 25 15 1.25]
- Overhead Press  e1RM   58.3 kg  progress  +8.0%  volume     2415 kg  next   52.5 kg (add-load) plates/side [15 1.25]
- Squat           e1RM  128.3 kg  progress +10.0%  volume     4615 kg  next  110.0 kg (repeat) plates/side [25 20]
total volume 13618 kg · 33 sets · 165 reps · heaviest Deadlift 160.0 kg
```

![gráfico](assets/grafico.svg)

## Cómo ejecutarlo

```sh
./bin/ara1712 demo                                # demo determinista
./bin/ara1712 analyze exemplo/sessions.json       # tu registro (JSON)
./bin/ara1712 analyze exemplo/sessions.json --lang es
./bin/ara1712 grafico assets/grafico.svg          # regenera el gráfico
./bin/ara1712 serve                               # http://127.0.0.1:17120
./bin/ara1712 --version
```

Formato de entrada: `{"sessions":[{"date":"2026-12-18","exercise":"Squat","sets":[{"weightKg":100,"reps":5,"rpe":8}]}]}`
— mira [`exemplo/sessions.json`](exemplo/sessions.json).

## API (solo local)

| Endpoint | Descripción |
| --- | --- |
| `GET /api/health` | `{"ok":true,"agente":"ara1712","porta":17120}` |
| `GET /api/demo` | Resumen de la demo en JSON |
| `POST /api/analyze` | Cuerpo `{"sessions":[...]}` → resumen en JSON |
| `POST /api/plates` | Cuerpo `{"targetKg":112.5,"barKg":20}` → discos por lado |

## Pruebas

```sh
make check   # go vet + go test + diff del gráfico + demo + ejemplo
```

Las pruebas cubren la estimación de Epley, la carga de discos (incluidos pesos
imposibles), los totales y reglas de recomendación de la demo, la validación
de entrada, la API HTTP, y que la página incluye diccionarios EN/PT/ES
completos con claves idénticas y que los tres READMEs existen y se enlazan.

## Privacidad y límites honestos

Todo funciona localmente; tu registro nunca sale de la máquina. El 1RM
estimado (fórmula de Epley) y la sugerencia de próxima carga son ayudas
simples de entrenamiento, **no consejo médico ni de entrenador**: no conocen
dolor, técnica, sueño ni historial de lesiones. Escucha tu cuerpo y consulta a
un profesional cualificado ante dolor, rehabilitación o programación seria.
Los datos de la demo son ficticios y fijos.

## Licencia

MIT © 2026 allyxzs — mira [LICENSE](LICENSE).
