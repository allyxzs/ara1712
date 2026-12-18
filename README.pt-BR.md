# ARA 1712 — Registro de Treino de Força

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="logo do ARA 1712">

**Séries, repetições e sobrecarga progressiva — anilha por anilha, na sua máquina.**

O ARA 1712 é um registro de treino de força local e privado. Registre sessões
(exercício, data, séries com peso, repetições e RPE opcional) e ele calcula o
volume de treino, o 1RM estimado (Epley), o progresso da primeira à última
sessão, uma sugestão de carga para a próxima sessão (aumentar 2,5 kg, repetir
ou reduzir 5%) e exatamente quais anilhas colocar de cada lado da barra. A
interface web gira em torno da pilha de anilhas da barra: digite um peso alvo
e veja as anilhas sendo montadas.

![print](assets/print.png)

## O que ele faz

- Relatório por exercício: sessões, séries, repetições, volume (kg), peso
  máximo, melhor 1RM estimado e progresso % entre a primeira e a última sessão.
- Recomendação de sobrecarga progressiva a partir da última sessão: todas as
  séries ≥ 5 repetições com RPE ≤ 8,5 → +2,5 kg; alguma série com RPE ≥ 9,5 →
  reduzir 5%; caso contrário, repetir.
- Calculadora de anilhas para barras de 20/15/10 kg com anilhas padrão
  (25/20/15/10/5/2,5/1,25 kg), a mais pesada por dentro — e erro honesto
  quando um peso não pode ser montado exatamente.
- Interface trilíngue (inglês padrão, português, espanhol) com a escolha salva
  em `localStorage`. Sem conta, sem nuvem, sem telemetria: o servidor escuta só
  em `127.0.0.1:17120` e usa apenas a biblioteca padrão do Go.

## Demo (determinística, offline)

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

## Como rodar

```sh
./bin/ara1712 demo                                # demo determinística
./bin/ara1712 analyze exemplo/sessions.json       # seu registro (JSON)
./bin/ara1712 analyze exemplo/sessions.json --lang pt
./bin/ara1712 grafico assets/grafico.svg          # regenera o gráfico
./bin/ara1712 serve                               # http://127.0.0.1:17120
./bin/ara1712 --version
```

Formato de entrada: `{"sessions":[{"date":"2026-12-18","exercise":"Squat","sets":[{"weightKg":100,"reps":5,"rpe":8}]}]}`
— veja [`exemplo/sessions.json`](exemplo/sessions.json).

## API (só local)

| Endpoint | Descrição |
| --- | --- |
| `GET /api/health` | `{"ok":true,"agente":"ara1712","porta":17120}` |
| `GET /api/demo` | Resumo da demo em JSON |
| `POST /api/analyze` | Corpo `{"sessions":[...]}` → resumo em JSON |
| `POST /api/plates` | Corpo `{"targetKg":112.5,"barKg":20}` → anilhas por lado |

## Testes

```sh
make check   # go vet + go test + diff do gráfico + demo + exemplo
```

Os testes cobrem a estimativa de Epley, a montagem de anilhas (incluindo
pesos impossíveis), os totais e regras de recomendação da demo, a validação
de entrada, a API HTTP, e que a página traz dicionários EN/PT/ES completos
com chaves idênticas e que os três READMEs existem e se linkam.

## Privacidade e limites honestos

Tudo roda localmente; seu registro nunca sai da máquina. O 1RM estimado
(fórmula de Epley) e a sugestão de próxima carga são ajudas simples de treino,
**não orientação médica ou de treinador**: não conhecem dor, técnica, sono ou
histórico de lesões. Ouça seu corpo e consulte um profissional qualificado em
caso de dor, reabilitação ou programação séria. Os dados da demo são fictícios
e fixos.

## Licença

MIT © 2026 allyxzs — veja [LICENSE](LICENSE).
