<p align="center"><img src="assets/demo.gif" alt="ARA 1812 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1812 logo" width="120"></p>

# ARA 1812 — Montador de Lista de Bagagem

**Compartimentos da mala por tipo de viagem, clima e duração — só na sua máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1812/actions/workflows/ci.yml/badge.svg)

## O que faz

O ARA 1812 monta a lista de bagagem a partir do tipo de viagem (praia, trabalho, trilha, cidade, esqui), duração, faixa de temperatura, chance de chuva, lavanderia e só bagagem de mão: quantidades por item, categorias como compartimentos da mala, peso e volume estimados e alertas de excesso.

- Compartimentos em grade de mala por categoria, toque para marcar guardado
- Regras de quantidade por dias e lavanderia; camadas para frio, sol e chuva
- Kits por tipo: praia, trabalho, trilha, cidade e esqui
- Interface trilíngue EN (padrão) / PT / ES com preferência salva (itens inclusos)
- CLI + API JSON local, demo determinística offline, gráfico SVG do próprio código

## Interface

![ARA 1812](assets/print.png)

## Gráfico gerado pelo próprio código

![chart](assets/grafico.svg)

## Rodar localmente

Sem dependências externas. Só biblioteca padrão. (Go, standard library only)

```bash
./bin/ara1812 demo
./bin/ara1812 build exemplo/viagem.json
./bin/ara1812 grafico assets/grafico.svg
./bin/ara1812 serve   # http://127.0.0.1:18120
make check
```

## Demo determinística

```text
ARA 1812 — Packing List Builder (demo, 2026-12-18)
beach · 7 days · 22–31°C · rain 20%
[clothing] 4.4 kg
- Bottoms                  x3
- Extra shoes              x1
- Sleepwear                x1
- Socks                    x7
- Swimwear                 x2
- Tops / t-shirts          x7
- Underwear                x7
[gear] 1.4 kg
- Beach towel              x1
- Dry bag                  x1
- Hat / cap                x1
- Laundry bag              x1
- Sandals                  x1
- Sunglasses               x1
- Reusable bottle          x1
[health] 0.8 kg
- Medication               x1
- Sunscreen                x1
- Toiletries kit           x1
- Toothbrush + paste       x1
[electronics] 0.4 kg
- Earphones                x1
- Phone charger            x1
- Power bank               x1
[documents] 0.1 kg
- Passport / ID            x1
- Payment card + cash      x1
44 units · 23 distinct · 7.0 kg · 24.1 L · warnings: sun_strong
```

## Exemplo de entrada

Veja [`exemplo/`](exemplo/) — dados fictícios e fixos (data de referência 2026-12-18), totalmente offline. `tripType` é beach/business/hiking/city/ski; mais days, tempMinC, tempMaxC, rainChancePct, laundry e carryOnOnly.

## API local

| Método | Rota | Descrição |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1812","porta":18120}` |
| GET | `/api/demo` | resumo determinístico da demo |
| POST | `/api/build` | montar uma lista `{tripType, days, tempMinC, tempMaxC, ...}` |

## Testes

```bash
make test
make check   # testes + diff do gráfico byte a byte + demo + exemplo
```

## Privacidade

Roda só em `127.0.0.1`, offline, sem telemetria, sem CDN e sem nuvem. Seus dados nunca saem da sua máquina. A interface é trilíngue (EN padrão, PT, ES) com a preferência salva em `localStorage`.

## Limites honestos

Quantidades, pesos e volumes são regras práticas sobre os detalhes que você fornece. Regras de bagagem, limites de líquidos e exigências do destino variam — confirme sempre com sua companhia e fontes oficiais. A viagem da demo é fictícia.

## Licença

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
