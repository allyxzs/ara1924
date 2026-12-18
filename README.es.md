<p align="center"><img src="assets/demo.gif" alt="ARA 1924 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1924 logo" width="120"></p>

# ARA 1924 — Wine Pairing Notebook

**Qué botella para este plato — puntuada, con temperatura de servicio y notas de decantación.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1924/actions/workflows/ci.yml/badge.svg)

## Qué hace

ARA 1924 es un cuaderno local de maridaje: describe el plato (proteína, grasa, acidez, picante, dulzor) y tus vinos candidatos (estilo, cuerpo, acidez, tanino, dulzor, alcohol) y puntúa cada maridaje con reglas clásicas — el tanino ama la grasa y la proteína, la acidez corta la untuosidad, el dulzor del vino debe acompañar el plato, el picante castiga el alcohol — y ordena las botellas con temperatura de servicio, copa y decantación.

- Tarjetas-copa de maridaje, mejor combinación levantada
- Reglas clásicas de maridaje explícitas y puntuadas 0–100
- Temperatura de servicio, copa y decantación por botella
- Nota de consumo responsable integrada en la interfaz
- Interfaz trilingüe EN (predeterminado) / PT / ES con preferencia guardada
- CLI + API JSON local, demo determinista sin conexión, gráfico SVG del propio código

## Interfaz

![ARA 1924](assets/print.png)

## Gráfico generado por el propio código

![chart](assets/grafico.svg)

## Ejecutar localmente

Sin dependencias externas. Solo biblioteca estándar. (Go)

```bash
./bin/ara1924 demo
./bin/ara1924 pair exemplo/vinhos.json
./bin/ara1924 grafico assets/grafico.svg
./bin/ara1924 serve   # http://127.0.0.1:19240
make check
```

## Demo determinista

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

## Entrada de ejemplo

[`exemplo/vinhos.json`](exemplo/vinhos.json) — datos ficticios y fijos (fecha de referencia 2026-12-18), totalmente sin conexión.

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1924","porta":19240}` — comprobación de salud |
| GET | `/api/demo` | resumen de la demo determinista |
| POST | `/api/pair` | análisis principal (cuerpo JSON) |

## Pruebas

```bash
make check
```

## Privacidad

Local y privado: el servidor escucha solo en `127.0.0.1:19240`, sin red externa, sin CDN, sin telemetría. Tus datos nunca salen de tu máquina.

## Límites honestos

Límites honestos: las puntuaciones codifican reglas clásicas — tu paladar es el juez final, y una gran botella vence a una puntuación perfecta. Nota sobre alcohol: el vino contiene alcohol; bebe con responsabilidad, respeta la edad legal, nunca conduzcas tras beber y evita el alcohol por completo en el embarazo o si choca con medicación o condiciones de salud. Este cuaderno no da consejos de salud.

## Licencia

MIT — Copyright (c) 2026 allyxzs. Ver [LICENSE](LICENSE).
