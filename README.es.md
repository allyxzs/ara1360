# ARA 1360 — Curador de Cocina Regional

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="ARA 1360 logo">

> Un puesto de mercado de platos regionales, curado con contexto.

Selecciona y contextualiza colecciones de cocina regional: agrupa platos por región, mide la diversidad, señala vacíos y elige una selección de exposición: la pieza más rara de cada región.

## Qué hace

- Núcleo real y comprobable — nada de marcador
- Interfaz web trilingüe (EN/PT/ES) con selector y preferencia guardada; inglés al abrir
- API JSON local y CLI con demo determinista sin conexión
- Gráfico SVG determinista generado por el propio programa

## Demo (salida real)

```text
ARA 1360 Regional Culinary Curator — demo (fixed fictional data, reference 2026-12-17)
Collection: 8 dishes · 5 regions · diversity 96.9/100
Exhibition selection (rarest per region):
- Pequi rice (Central-West, 1980s) — from Goiás harvest diaries; preserved as oral recipe; rarity 4/5
- Tacacá (North, 1970s) — from Belém market notebooks; preserved as oral recipe; rarity 5/5
- Acarajé (Northeast, 1960s) — from Salvador street vendors; preserved as ritual practice; rarity 4/5
- Barreado (South, 1960s) — from Paraná coast clay-pot notes; preserved as clay-pot technique; rarity 5/5
- Moqueca capixaba (Southeast, 1970s) — from Vitória fishing families; preserved as clay-pot technique; rarity 4/5
Regional gaps: none
```

![print](assets/print.png)

![grafico](assets/grafico.svg)

## Cómo ejecutar

```sh
make check
./bin/ara1360 demo
./bin/ara1360 curate exemplo/acervo.json
./bin/ara1360 serve   # http://127.0.0.1:13600
```

Luego abre la dirección local impresa por `serve`. Comandos: `demo`, `curate <archivo.json>`, `grafico`, `serve`, `--version`.

## API

- `GET /api/health` → `{"ok":true,"agente":"ara1360","porta":13600}`
- `GET /api/demo`
- `POST /api/curate` with the same JSON shape as `exemplo/acervo.json`

## Pruebas

```sh
make check
```

## Privacidad

Funciona solo en `127.0.0.1`, solo biblioteca estándar, cero dependencias, sin red externa, sin CDN, sin telemetría. Tus datos nunca salen de tu máquina.

## Límites honestos

Las puntuaciones y resúmenes son heurísticas simples sobre los datos que aportas; no sustituyen a un profesional, un organismo oficial ni fuentes primarias. Los datos de la demo son ficticios y fijos.

## Licencia

MIT © 2026 allyxzs
