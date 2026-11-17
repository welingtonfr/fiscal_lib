# Prompt: Estruturação do monorepo fiscal-libs

## Contexto

Monorepo que centraliza a infraestrutura fiscal da empresa em duas camadas independentes:

1. **Motor fiscal (Go)** — lógica pura de cálculo tributário, compilado como shared library (.so/.dll) com interface C
2. **ACBrLib** — biblioteca já existente (Object Pascal) para montagem de XML, assinatura digital e transmissão à SEFAZ

Ambas as camadas são consumidas via FFI por múltiplas linguagens através de wrappers finos. Consumidores ativos:

- **PDV Desktop (Dart/Flutter)** — roda offline no terminal Elgin, precisa calcular impostos e emitir NFC-e localmente
- **API Backend (Java)** — emite NF-e/NFC-e no servidor

O objetivo principal é **nunca duplicar lógica fiscal**. Quando mudar regra de cálculo ou schema da SEFAZ, atualiza em um lugar só.

---

## Parte 1: Motor Fiscal (Go)

### Responsabilidade

Recebe dados do produto/operação **já com as alíquotas configuradas pelo sistema do usuário** e devolve todos os impostos calculados com base, alíquota e valor. Lógica pura de cálculo — sem lookup de tabelas, sem XML, sem SOAP, sem certificado.

> As alíquotas (ICMS, PIS, COFINS, IPI, MVA, FCP, CBS, IBS, etc.) são sempre fornecidas pelo sistema chamador. O engine não mantém tabelas de alíquotas.

### Escopo de cálculos

#### ICMS
- ICMS próprio (CST 00, 10, 20, 30, 40, 41, 50, 51, 60, 70, 90)
- Redução de base de cálculo
- Diferimento (parcial e total)
- ICMS desonerado

#### ICMS-ST (Substituição Tributária)
- Base de cálculo ST (base simples e base dupla)
- ICMS-ST retido
- ICMS-ST retido anteriormente (CST 60)

#### DIFAL
- Diferencial de alíquota (operações interestaduais para consumidor final)
- Partilha ICMS (UF origem × UF destino) — regras pós EC 87/2015
- FCP (Fundo de Combate à Pobreza) — alíquota fornecida pelo chamador

#### PIS e COFINS
- Regime cumulativo e não-cumulativo
- CSTs de saída (01 a 09, 49, 99)
- PIS/COFINS-ST

#### IPI
- Cálculo pela alíquota fornecida
- Código de enquadramento
- CSTs de IPI (00 a 99)
- IPI na base do ICMS-ST (quando aplicável)

#### Simples Nacional
- CSOSNs (101, 102, 103, 201, 202, 203, 300, 400, 500, 900)
- Crédito de ICMS permitido (CSOSN 101, 201)
- Alíquota efetiva fornecida pelo chamador

#### Reforma Tributária (2026+)
- IBS (Imposto sobre Bens e Serviços)
- CBS (Contribuição sobre Bens e Serviços)
- IS (Imposto Seletivo)
- Período de transição (2026-2033) — alíquotas fornecidas pelo chamador

### Interface C exportada

Todas as funções exportadas seguem o padrão:
- Prefixo `Fiscal`
- Entrada: JSON string (`*C.char`) com os dados da operação
- Saída: JSON string (`*C.char`) com o resultado ou erro
- Retorno padronizado: `{"sucesso": bool, "dados": {...}, "erro": "...", "codigo": int}`

#### Funções a exportar

```
FiscalConfigurar(jsonConfig *C.char) *C.char
  → configura UF do emitente e regime tributário

FiscalCalcularItem(jsonItem *C.char) *C.char
  → calcula todos os impostos de um item
  → entrada: {ncm, cfop, valor, quantidade, cst_icms, aliq_icms, aliq_pis,
              aliq_cofins, aliq_ipi, aliq_mva, aliq_fcp, aliq_cbs, aliq_ibs, ...}
  → saída: {icms: {...}, pis: {...}, cofins: {...}, ipi: {...}, st: {...},
            difal: {...}, cbs: {...}, ibs: {...}}

FiscalCalcularNota(jsonNota *C.char) *C.char
  → calcula todos os itens + totaliza a nota
  → entrada: {emitente, destinatario, itens: [...]}
  → saída: {itens: [{impostos}], totais: {icms, st, pis, cofins, ipi, cbs, ibs, ...}}

FiscalVersao() *C.char
  → retorna versão da lib

FiscalLiberarMemoria(ptr *C.char)
  → libera string alocada pelo Go
```

### Estrutura de packages Go

```
engine/
├── go.mod                          # module github.com/fiscallibs/fiscal-libs/engine
├── Makefile                        # targets: build-linux, build-windows, test
├── cbridge/
│   └── exports.go                  # funções //export com interface C
└── pkg/
    ├── config/
    │   └── config.go               # ConfigFiscal (UF emitente, regime)
    ├── models/
    │   ├── item.go                  # ItemCalculo (entrada), ItemResultado (saída)
    │   ├── nota.go                  # NotaCalculo, NotaResultado, Totais
    │   └── imposto.go               # ICMS, PIS, COFINS, IPI, ST, DIFAL, CBS, IBS
    ├── icms/
    │   ├── icms.go                  # interface ICMSCalculator + implementação
    │   ├── reducao.go               # reduções de base de cálculo
    │   └── diferimento.go           # diferimento parcial/total
    ├── st/
    │   ├── st.go                    # interface STCalculator
    │   └── base.go                  # base simples vs base dupla
    ├── difal/
    │   ├── difal.go                 # interface DIFALCalculator (implementado)
    │   └── fcp.go                   # cálculo FCP
    ├── pis_cofins/
    │   ├── pis_cofins.go            # interface PISCOFINSCalculator
    │   ├── cumulativo.go            # regime cumulativo
    │   └── nao_cumulativo.go        # regime não-cumulativo
    ├── ipi/
    │   └── ipi.go                   # interface IPICalculator
    ├── simples/
    │   ├── simples.go               # interface SimplesCalculator
    │   └── credito.go               # crédito ICMS do Simples
    ├── reforma/
    │   └── reforma.go               # interface ReformaCalculator (IBS/CBS)
    ├── calculator/
    │   └── calculator.go            # orquestrador — recebe item, chama cada calculator
    └── errors/
        └── errors.go                # códigos de erro padronizados
```

### Requisitos técnicos do engine

- **Go puro** — sem dependências externas, só stdlib
- **Build:** `go build -buildmode=c-shared`
- **Thread safe** — cada chamada é stateless
- **Extensível** — interface `Calculator` que cada imposto implementa

---

## Parte 2: ACBrLib (wrappers)

### Responsabilidade

A ACBrLib já existe como .so/.dll compilada. Apenas distribuir os binários e criar wrappers FFI finos por linguagem.

### Funções da ACBrLib a expor nos wrappers

```
NFe_Inicializar       → inicializa a lib com arquivo .ini de config
NFe_ConfigGravar      → grava configuração (certificado, ambiente, UF)
NFe_CarregarINI       → carrega dados da nota de um arquivo .ini
NFe_CarregarXML       → carrega XML existente
NFe_Assinar           → assina o XML carregado
NFe_Validar           → valida o XML contra o schema XSD
NFe_Enviar            → envia lote para SEFAZ
NFe_Consultar         → consulta nota por chave
NFe_ConsultarRecibo   → consulta recibo de lote
NFe_Cancelar          → evento de cancelamento
NFe_CartaCorrecao     → evento de carta de correção
NFe_Inutilizar        → inutiliza faixa de numeração
NFe_StatusServico     → consulta status do serviço SEFAZ
NFe_Finalizar         → finaliza e libera recursos
```

---

## Parte 3: Wrappers (Dart e Java)

```
wrappers/
├── dart/
│   ├── lib/
│   │   ├── src/
│   │   │   ├── fiscal_calc.dart        # wrapper do motor fiscal
│   │   │   ├── fiscal_calc_models.dart  # classes de entrada/saída
│   │   │   ├── acbr_nfe.dart           # wrapper da ACBrLib
│   │   │   ├── acbr_nfe_models.dart    # classes de config/retorno
│   │   │   └── ffi_utils.dart          # helpers FFI (strings, memória)
│   │   └── fiscal_libs.dart            # barrel export
│   └── pubspec.yaml
└── java/
    ├── src/main/java/br/com/fiscallibs/
    │   ├── calc/
    │   │   ├── FiscalCalc.java         # wrapper JNA motor fiscal
    │   │   └── models/                 # POJOs entrada/saída
    │   ├── acbr/
    │   │   ├── AcbrNFe.java            # wrapper JNA ACBrLib
    │   │   └── models/                 # POJOs config/retorno
    │   └── common/
    │       └── NativeUtils.java        # helpers JNA
    └── pom.xml
```

---

## Estrutura final do monorepo

```
fiscal-libs/
├── engine/                    # Motor fiscal Go → .so/.dll
│   ├── pkg/                   # packages de cálculo
│   ├── cbridge/               # exports C
│   ├── Makefile
│   └── go.mod
├── acbr/                      # Binários ACBrLib pré-compilados
│   ├── linux-x64/
│   │   └── libacbrnfe64.so
│   ├── windows-x64/
│   │   └── ACBrNFe64.dll
│   ├── dep/                   # Schemas XSD e ACBrNFeServicos.ini (obrigatórios em runtime)
│   └── ini/                   # templates de .ini de configuração
├── wrappers/
│   ├── dart/
│   └── java/
├── examples/
│   ├── dart/
│   └── java/
├── scripts/
│   ├── build-engine.sh
│   └── update-acbr.sh
├── .gitignore
├── LICENSE
└── README.md
```

---

## Convenções

- **Engine (Go):**
  - Funções C exportadas: prefixo `Fiscal`, PascalCase (`FiscalCalcularItem`)
  - Packages internos: snake_case conforme Go idiomático
  - JSON de retorno: `{"sucesso": bool, "dados": {...}, "erro": "...", "codigo": int}`
  - Códigos de erro: 1xxx = config, 2xxx = ICMS, 3xxx = ST, 4xxx = DIFAL, 5xxx = PIS/COFINS, 6xxx = IPI, 7xxx = Simples, 8xxx = Reforma, 9xxx = genérico

- **Wrappers:**
  - Dart: classes com métodos, camelCase
  - Java: classes com métodos, naming conventions Java

- **Versionamento:**
  - SemVer — major bump quando muda interface C, minor quando adiciona função, patch para correções de cálculo
