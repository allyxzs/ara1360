# ARA 1360 — Curador de Culinária Regional

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="ARA 1360 logo">

> Uma vitrine de mercado de pratos regionais, curada com contexto.

Seleciona e contextualiza acervos de culinária regional: agrupa pratos por região, mede a diversidade do acervo, aponta lacunas e escolhe uma seleção de exposição — a peça mais rara de cada região.

## O que faz

- Núcleo real e testável — nada de placeholder
- Interface web trilíngue (EN/PT/ES) com seletor e preferência salva; inglês ao abrir
- API JSON local e CLI com demo determinística offline
- Gráfico SVG determinístico gerado pelo próprio programa

## Demo (saída real)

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

## Como rodar

```sh
make check
./bin/ara1360 demo
./bin/ara1360 curate exemplo/acervo.json
./bin/ara1360 serve   # http://127.0.0.1:13600
```

Depois abra o endereço local impresso pelo `serve`. Comandos: `demo`, `curate <arquivo.json>`, `grafico`, `serve`, `--version`.

## API

- `GET /api/health` → `{"ok":true,"agente":"ara1360","porta":13600}`
- `GET /api/demo`
- `POST /api/curate` with the same JSON shape as `exemplo/acervo.json`

## Testes

```sh
make check
```

## Privacidade

Roda só em `127.0.0.1`, só biblioteca padrão, zero dependências, sem rede externa, sem CDN, sem telemetria. Seus dados nunca saem da sua máquina.

## Limites honestos

Pontuações e resumos são heurísticas simples sobre os dados que você fornece; não substituem profissional, órgão oficial nem fontes primárias. Os dados da demo são fictícios e fixos.

## Licença

MIT © 2026 allyxzs
