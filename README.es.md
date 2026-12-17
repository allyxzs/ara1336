<p align="center"><img src="assets/demo.gif" alt="Demo de ARA 1336" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="Logo de ARA 1336" width="120"></p>

# ARA 1336 — Guía de Poesía

**Una velada azul nocturna que cuenta las historias de los lugares poéticos y arma tu ruta a pie — solo en tu máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1336/actions/workflows/ci.yml/badge.svg)

## Qué hace

ARA 1336 guarda un catálogo local fijo de 18 paradas poéticas — seis en Lisboa, seis en Recife y seis en Buenos Aires — cada parada con lugar, poeta asociado, temas, una historia corta en los tres idiomas y una lectura sugerida. Elige ciudad, tema (noche, mar, amor, ciudad, memoria, libertad), número de paradas y, si quieres, un tiempo disponible: selecciona las paradas más relevantes al tema, las ordena como caminata (vecino más cercano desde la parada más relevante), retira las menos relevantes hasta que quepa en tu tiempo e informa distancias por tramo, tiempo de caminata a 4,5 km/h, tiempo en las paradas y duración total.

- Escenario de velada con foco de luz dorado que sigue el acto que tocas en el programa en línea de tiempo
- Los actos dorados coinciden con tu tema; cada acto trae su historia y lectura sugerida
- Interfaz trilingüe EN (predeterminado) / PT / ES con preferencia guardada; historias en los tres idiomas
- CLI + API JSON local, demo determinística sin conexión, gráfico-mapa de la ruta en SVG generado por el propio código

## Interfaz

![ARA 1336](assets/print.png)

## Gráfico generado por el propio código

![gráfico](assets/grafico.svg)

## Cómo ejecutar

Sin dependencias externas. Solo la biblioteca estándar de Go.

```bash
./bin/ara1336 demo
./bin/ara1336 demo --lang es        # o --lang pt
./bin/ara1336 route exemplo/roteiro.json
./bin/ara1336 grafico assets/grafico.svg
./bin/ara1336 serve   # http://127.0.0.1:13360
make check
```

Entrada de ejemplo (`exemplo/roteiro.json`): `{"city": "recife", "theme": "sea", "stops": 4, "minutes": 150}` — ciudades `lisbon|recife|buenos-aires`, temas `night|sea|love|city|memory|freedom`, `stops` de 1 a 6, `minutes` 0 (sin límite) o de 20 a 600.

## Demo determinística

```text
ARA 1336 — Guía de Poesía (demo, 2026-12-17)
city lisbon · theme night · 5 stops (3 on theme)
1. Alfama viewpoint           Fernando Pessoa              leg 0.00 km · 20 min
   Desde el mirador del barrio antiguo, las campanas del tranvía responden al río; los muchos yo de Pessoa firmarían aquí postales distintas.
   read: Livro do Desassossego (The Book of Disquiet)
2. Graça square at dusk       Eugénio de Andrade           leg 1.06 km · 15 min
   ...
5. Estrela garden bench       Cesário Verde                leg 0.61 km · 15 min
total 4.14 km · walk 55 min · dwell 90 min · total 145 min
```

## API local

| Método | Ruta | Descripción |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1336","porta":13360}` |
| GET | `/api/demo` | ruta demo determinística (Lisboa, noche, 5 paradas) |
| POST | `/api/route` | arma una ruta desde `{"city","theme","stops","minutes"}` |

## Pruebas

```bash
make test
make check   # pruebas + diff del gráfico byte a byte + demo + ruta de ejemplo
```

Las pruebas cubren el catálogo, la selección por tema, el orden por vecino más cercano, el recorte por tiempo disponible, errores de entrada, el servidor y la página trilingüe (mismo conjunto de claves i18n en EN/PT/ES, selector, preferencia guardada), además de los tres README enlazados.

## Privacidad

Corre solo en `127.0.0.1:13360`, sin conexión, sin telemetría, sin CDN y sin nube. Tus datos nunca salen de tu máquina. La interfaz es trilingüe (EN predeterminado, PT, ES) con la preferencia guardada en `localStorage`.

## Límites honestos

Es una ruta literaria ilustrativa sobre un catálogo local fijo de 18 paradas, con coordenadas relativas (ficticias) y tiempos de caminata estimados: las distancias son estimaciones en línea recta, no indicaciones callejeras. **No** es una guía turística oficial: verifica horarios, acceso, transporte y seguridad reales antes de ir, y trata la historia de cada parada como invitación literaria, no como placa histórica.

## Licencia

MIT © 2026 allyxzs. Ver [LICENSE](LICENSE).
