<p align="center"><img src="assets/demo.gif" alt="ARA 1924 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1924 logo" width="120"></p>

# ARA 1924 — Wine Pairing Notebook

**Qual garrafa para este prato — pontuada, com temperatura de serviço e notas de decantação.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1924/actions/workflows/ci.yml/badge.svg)

## O que faz

O ARA 1924 é um caderno local de harmonização: descreva o prato (proteína, gordura, acidez, picância, doçura) e os vinhos candidatos (estilo, corpo, acidez, tanino, doçura, álcool) e ele pontua cada harmonização com regras clássicas — tanino ama gordura e proteína, acidez corta a untuosidade, a doçura do vinho precisa acompanhar o prato, picância pune álcool — e ordena as garrafas com temperatura de serviço, taça e decantação.

- Cartões-taça de harmonização, melhor combinação erguida
- Regras clássicas de harmonização explícitas e pontuadas 0–100
- Temperatura de serviço, taça e decantação por garrafa
- Nota de consumo responsável embutida na interface
- Interface trilíngue EN (padrão) / PT / ES com preferência salva
- CLI + API JSON local, demo determinística offline, gráfico SVG do próprio código

## Interface

![ARA 1924](assets/print.png)

## Gráfico gerado pelo próprio código

![chart](assets/grafico.svg)

## Rodar localmente

Sem dependências externas. Só biblioteca padrão. (Go)

```bash
./bin/ara1924 demo
./bin/ara1924 pair exemplo/vinhos.json
./bin/ara1924 grafico assets/grafico.svg
./bin/ara1924 serve   # http://127.0.0.1:19240
make check
```

## Demo determinística

```text
ARA 1924 — Wine Pairing Notebook (demo, 2026-12-18)
dish: Grilled ribeye
1. Cabernet Sauvignon     red         89/100 · serve 16-18 C · large red glass · decant 60 min
     - red with beef is a classic base
     - tannin cuts the fat
2. Pinot Noir             red         74/100 · serve 16-18 C · large red glass
     - red with beef is a classic base
3. Sparkling Brut         sparkling   44/100 · serve 6-8 C · flute glass
     - sparkling with beef is a classic base
4. Dry Rosé               rose        44/100 · serve 9-11 C · white-wine glass
     - rose with beef is a classic base
5. Sauvignon Blanc        white       38/100 · serve 8-10 C · white-wine glass
     - white with beef is a classic base
note: wine contains alcohol — drink responsibly, never drink and drive.
```

## Entrada de exemplo

[`exemplo/vinhos.json`](exemplo/vinhos.json) — dados fictícios e fixos (data de referência 2026-12-18), totalmente offline.

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1924","porta":19240}` — verificação de saúde |
| GET | `/api/demo` | resumo da demo determinística |
| POST | `/api/pair` | análise principal (corpo JSON) |

## Testes

```bash
make check
```

## Privacidade

Local e privado: o servidor escuta só em `127.0.0.1:19240`, sem rede externa, sem CDN, sem telemetria. Seus dados nunca saem da sua máquina.

## Limites honestos

Limites honestos: as pontuações codificam regras clássicas de bolso — seu paladar é o juiz final, e uma grande garrafa vence uma pontuação perfeita. Nota sobre álcool: vinho contém álcool; beba com responsabilidade, respeite a idade legal, nunca dirija após beber e evite álcool totalmente na gravidez ou se conflitar com medicação ou condições de saúde. Este caderno não dá conselho de saúde.

## Licença

MIT — Copyright (c) 2026 allyxzs. Veja [LICENSE](LICENSE).
