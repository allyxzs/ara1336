<p align="center"><img src="assets/demo.gif" alt="Demo do ARA 1336" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="Logo do ARA 1336" width="120"></p>

# ARA 1336 — Guia de Poesia

**Um sarau azul-noturno que conta as histórias dos lugares poéticos e monta o seu roteiro a pé — só na sua máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1336/actions/workflows/ci.yml/badge.svg)

## O que faz

O ARA 1336 guarda um catálogo local fixo de 18 paradas poéticas — seis em Lisboa, seis no Recife e seis em Buenos Aires — cada parada com lugar, poeta associado, temas, uma história curta nos três idiomas e uma leitura sugerida. Escolha cidade, tema (noite, mar, amor, cidade, memória, liberdade), número de paradas e, se quiser, um tempo disponível: ele seleciona as paradas mais relevantes ao tema, ordena como caminhada (vizinho mais próximo a partir da parada mais relevante), retira as menos relevantes até caber no seu tempo e informa distâncias por trecho, tempo de caminhada a 4,5 km/h, tempo nas paradas e duração total.

- Palco de sarau com foco de luz dourado que segue o ato clicado no programa em linha do tempo
- Atos dourados combinam com o seu tema; cada ato traz sua história e leitura sugerida
- Interface trilíngue EN (padrão) / PT / ES com preferência salva; histórias nos três idiomas
- CLI + API JSON local, demo determinística offline, gráfico-mapa do roteiro em SVG gerado pelo próprio código

## Interface

![ARA 1336](assets/print.png)

## Gráfico gerado pelo próprio código

![gráfico](assets/grafico.svg)

## Como rodar

Sem dependências externas. Só a biblioteca padrão do Go.

```bash
./bin/ara1336 demo
./bin/ara1336 demo --lang pt        # ou --lang es
./bin/ara1336 route exemplo/roteiro.json
./bin/ara1336 grafico assets/grafico.svg
./bin/ara1336 serve   # http://127.0.0.1:13360
make check
```

Entrada de exemplo (`exemplo/roteiro.json`): `{"city": "recife", "theme": "sea", "stops": 4, "minutes": 150}` — cidades `lisbon|recife|buenos-aires`, temas `night|sea|love|city|memory|freedom`, `stops` de 1 a 6, `minutes` 0 (sem limite) ou de 20 a 600.

## Demo determinística

```text
ARA 1336 — Guia de Poesia (demo, 2026-12-17)
city lisbon · theme night · 5 stops (3 on theme)
1. Alfama viewpoint           Fernando Pessoa              leg 0.00 km · 20 min
   Do miradouro do bairro antigo, os sinos do elétrico respondem ao rio; os muitos eus de Pessoa assinariam aqui postais diferentes.
   read: Livro do Desassossego (The Book of Disquiet)
2. Graça square at dusk       Eugénio de Andrade           leg 1.06 km · 15 min
   ...
5. Estrela garden bench       Cesário Verde                leg 0.61 km · 15 min
total 4.14 km · walk 55 min · dwell 90 min · total 145 min
```

## API local

| Método | Rota | Descrição |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1336","porta":13360}` |
| GET | `/api/demo` | roteiro demo determinístico (Lisboa, noite, 5 paradas) |
| POST | `/api/route` | monta roteiro a partir de `{"city","theme","stops","minutes"}` |

## Testes

```bash
make test
make check   # testes + diff do gráfico byte a byte + demo + roteiro de exemplo
```

Os testes cobrem o catálogo, a seleção por tema, a ordem por vizinho mais próximo, o corte por tempo disponível, erros de entrada, o servidor e a página trilíngue (mesmo conjunto de chaves i18n em EN/PT/ES, seletor, preferência salva), além dos três READMEs linkados.

## Privacidade

Roda só em `127.0.0.1:13360`, offline, sem telemetria, sem CDN e sem nuvem. Seus dados nunca saem da sua máquina. A interface é trilíngue (EN padrão, PT, ES) com a preferência salva em `localStorage`.

## Limites honestos

É um roteiro literário ilustrativo sobre um catálogo local fixo de 18 paradas, com coordenadas relativas (fictícias) e tempos de caminhada estimados — as distâncias são estimativas em linha reta, não direções de rua. **Não** é um guia turístico oficial: confira horários, acesso, transporte e segurança reais antes de ir, e trate a história de cada parada como convite literário, não placa histórica.

## Licença

MIT © 2026 allyxzs. Veja [LICENSE](LICENSE).
