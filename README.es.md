<p align="center"><img src="assets/demo.gif" alt="ARA 1812 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1812 logo" width="120"></p>

# ARA 1812 — Creador de Lista de Equipaje

**Compartimentos de la maleta por tipo de viaje, clima y duración — solo en tu máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1812/actions/workflows/ci.yml/badge.svg)

## Qué hace

ARA 1812 arma la lista de equipaje desde el tipo de viaje (playa, trabajo, senderismo, ciudad, esquí), duración, rango de temperatura, probabilidad de lluvia, lavandería y solo equipaje de mano: cantidades por ítem, categorías como compartimentos de la maleta, peso y volumen estimados y alertas de exceso.

- Compartimentos en cuadrícula de maleta por categoría, toca para marcar guardado
- Reglas de cantidad por días y lavandería; capas para frío, sol y lluvia
- Kits por tipo: playa, trabajo, senderismo, ciudad y esquí
- Interfaz trilingüe EN (por defecto) / PT / ES con preferencia guardada (ítems incluidos)
- CLI + API JSON local, demo determinista sin conexión, gráfico SVG del propio código

## Interfaz

![ARA 1812](assets/print.png)

## Gráfico generado por el propio código

![chart](assets/grafico.svg)

## Ejecutar localmente

Sin dependencias externas. Solo biblioteca estándar. (Go, standard library only)

```bash
./bin/ara1812 demo
./bin/ara1812 build exemplo/viagem.json
./bin/ara1812 grafico assets/grafico.svg
./bin/ara1812 serve   # http://127.0.0.1:18120
make check
```

## Demo determinista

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

## Ejemplo de entrada

Mira [`exemplo/`](exemplo/) — datos ficticios y fijos (fecha de referencia 2026-12-18), totalmente sin conexión. `tripType` es beach/business/hiking/city/ski; más days, tempMinC, tempMaxC, rainChancePct, laundry y carryOnOnly.

## API local

| Método | Ruta | Descripción |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1812","porta":18120}` |
| GET | `/api/demo` | resumen determinista de la demo |
| POST | `/api/build` | armar una lista `{tripType, days, tempMinC, tempMaxC, ...}` |

## Pruebas

```bash
make test
make check   # pruebas + diff del gráfico byte a byte + demo + ejemplo
```

## Privacidad

Funciona solo en `127.0.0.1`, sin conexión, sin telemetría, sin CDN y sin nube. Tus datos nunca salen de tu máquina. La interfaz es trilingüe (EN por defecto, PT, ES) con la preferencia guardada en `localStorage`.

## Límites honestos

Cantidades, pesos y volúmenes son reglas prácticas sobre los detalles que aportas. Las reglas de equipaje, límites de líquidos y requisitos del destino varían — confirma siempre con tu aerolínea y fuentes oficiales. El viaje de la demo es ficticio.

## Licencia

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
