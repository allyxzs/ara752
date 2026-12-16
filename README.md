# ARA 752 — Gerador de Dados de Teste

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="logo ARA 752">

**Uma fábrica de manequins para os seus testes: pessoas, empresas e pedidos brasileiros 100% fictícios, determinísticos por seed — sem expor ninguém de verdade.**

> ⚠️ **Dados 100% fictícios.** Nomes, empresas, endereços e pedidos são inventados por um gerador local. CPF e CNPJ têm **dígitos verificadores válidos** (para passarem na validação de formato do seu sistema), mas **não são documentos reais** e não devem ser usados como documento, cadastro ou identificação de ninguém. E-mails usam o domínio `exemplo.com.br`.

O ARA 752 produz lotes reproduzíveis: a **mesma seed sempre gera o mesmo lote**, byte a byte — ideal para fixtures, testes de integração, demos e povoar ambiente de homologação. Se um lote precisar circular, o modo **anonimizado** mascara nome, documento, contato e endereço mantendo cidade/UF para estatística; e o comando `anonimizar` mascara CPF/CNPJ/e-mail encontrados num texto livre (um log colado, por exemplo).

![print da fábrica de manequins](assets/print.png)

## O que sai da esteira

| Tipo | Campos |
|---|---|
| **Pessoa fictícia** | nome, CPF fictício (DV válido), nascimento, e-mail `@exemplo.com.br`, celular com DDD da cidade, endereço, cidade/UF |
| **Empresa fictícia** | razão social, nome fantasia, CNPJ fictício (DV válido, matriz `/0001`), segmento, cidade/UF, e-mail |
| **Pedido fictício** | código `PED-0001`, cliente do próprio lote, produto, quantidade, valor em R$ (e em centavos), status, data |

- **Determinístico:** PRNG próprio (splitmix64) com seed; sem relógio do sistema — datas ancoradas na referência fixa 2026-12-15.
- **Limites sãos:** até 500 de cada tipo por lote.
- **Anonimização:** `A. C.` no nome, `***.***.***-58` no CPF, `**.***.***/****-09` no CNPJ, `a***@exemplo.com.br`, telefone e endereço mascarados.

## Exemplo real (demo)

`./bin/ara752 demo` produz o lote de `exemplo/pedido.json` (seed 752, 3 pessoas, 2 empresas, 3 pedidos). Saída real, conferida:

```text
Lote fictício ARA 752 — seed 752 · referência 2026-12-15
Aviso: dados 100% fictícios gerados localmente — CPF/CNPJ válidos só no dígito verificador, não são documentos reais.

PESSOAS (3)
  André Cardoso · CPF fictício 587.702.580-58 · nasc. 11/01/2004
    andre.cardoso74@exemplo.com.br · (85) 95239-1793
    Avenida Central, 314 — Alto da Serra — Fortaleza/CE
  João Ignácio · CPF fictício 243.758.874-43 · nasc. 20/06/2003
    joao.ignacio43@exemplo.com.br · (92) 94774-4390
    Rua das Acácias, 559 — Jardim Aurora — Manaus/AM
  Tomás Monteiro · CPF fictício 009.739.856-07 · nasc. 16/05/2004
    tomas.monteiro60@exemplo.com.br · (19) 98595-5614
    Travessa das Flores, 1696 — Santa Clara — Campinas/SP

EMPRESAS (2)
  Horizonte Comércio Varejista S.A. (Horizonte) · CNPJ fictício 81.448.971/0001-09
    comércio varejista — Goiânia/GO · contato@horizonte.exemplo.com.br
  Alvorada Logística EI (Alvorada) · CNPJ fictício 87.688.949/0001-04
    logística — Natal/RN · contato@alvorada.exemplo.com.br

PEDIDOS (3)
  PED-0001 · Tomás Monteiro · 5x Cadeira de escritório = R$ 3.745,00 · separando no estoque · 16/11/2026
  PED-0002 · André Cardoso · 4x Cadeira de escritório = R$ 2.996,00 · cancelado · 21/11/2026
  PED-0003 · André Cardoso · 4x Livro de receitas regionais = R$ 319,60 · enviado · 19/11/2026
Total dos pedidos: R$ 7.060,60
```

![gráfico de manequins por UF](assets/grafico.svg)

## Como rodar (CLI)

Requer Go 1.22+ (só biblioteca padrão, zero dependências). O lançador compila na primeira chamada.

```bash
./bin/ara752 demo                          # lote determinístico de exemplo (seed 752)
./bin/ara752 gerar exemplo/pedido.json     # gera a partir da config JSON
./bin/ara752 gerar --json exemplo/pedido.json > fixture.json   # lote em JSON p/ testes
echo '{"seed":7,"pessoas":50,"empresas":10,"pedidos":80,"anonimizar":true}' | ./bin/ara752 gerar
./bin/ara752 anonimizar log.txt            # mascara CPF/CNPJ/e-mail num texto
./bin/ara752 grafico assets/grafico.svg    # regenera o gráfico (determinístico)
./bin/ara752 serve                         # interface web local
./bin/ara752 --version
```

A config é `{"seed":752,"pessoas":3,"empresas":2,"pedidos":3,"anonimizar":false}` — troque a seed para um lote novo, repita a seed para o mesmo lote.

## Interface web

`./bin/ara752 serve` abre a **fábrica de manequins** em <http://127.0.0.1:7520>: placa de metal parafusada, estações Molde → Montagem → Etiqueta → Inspeção, esteira com roletes carregando bonecos carimbados **FICTÍCIO**, etiquetas de papel kraft amarradas com barbante, moldes pendurados na parede e painel de controle com botoeira vermelha para ligar a esteira com a seed e as quantidades que você quiser (com chave de anonimizar).

API JSON (só localhost):

- `GET /api/health` → `{"ok":true,"agente":"ara752","versao":"1.0.0","porta":7520}`
- `GET /api/demo` → lote da demo
- `POST /api/gerar` com `{"seed":752,"pessoas":3,"empresas":2,"pedidos":3,"anonimizar":false}` → lote completo
- `POST /api/anonimizar` com `{"texto":"..."}` → `{"texto_anonimizado":"..."}`

## Testes

```bash
make test    # go vet + go test ./... (determinismo, DV de CPF/CNPJ, anonimização, servidor)
make check   # testes + gráfico byte a byte + demo + exemplo
```

Os testes conferem, entre outras coisas: mesma seed → mesmo lote (e seed diferente → lote diferente); 200 CPFs e 200 CNPJs fictícios com dígito verificador válido recalculado por fórmula independente; nenhum campo sensível vaza no modo anonimizado nem no `anonimizar` de texto; pedidos com cliente do lote e valor coerente.

## Privacidade

Tudo roda localmente: sem rede externa, sem CDN, sem telemetria, sem dependências além da stdlib do Go. O servidor escuta só em `127.0.0.1:7520`. Nenhum dado real é lido, enviado ou armazenado — os manequins nascem e morrem na sua máquina.

## Licença

MIT © 2026 allyxzs. Família ARA 7xx — Engenharia & Qualidade.
