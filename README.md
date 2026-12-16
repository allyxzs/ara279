# ARA 279 · Pesquisadores Conectados

![Demo do ARA 279](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="Logo do ARA 279">

> **Revisão aberta, com dados, método e ética à vista.**

Agente local para grupos de pesquisa: avalia a prontidão de manuscritos (dados e código abertos, ética, conflitos, método, resumo e referências), organiza os comentários da revisão aberta e sugere revisores sem conflito de instituição — sem subir manuscrito de ninguém para a nuvem.

![Print da interface](assets/print.png)

![Gráfico da demo](assets/grafico.svg)

## O que faz

- **Prontidão 0–100** por manuscrito, com a lista exata de pendências.
- **Revisores sugeridos** por área e disponibilidade, excluindo autores e quem é da mesma instituição.
- **Comentários abertos/resolvidos** por tipo (método, dados, ética, texto).
- Comando principal: `./bin/ara279 analisar exemplo/rede.json`.

## Exemplo conferido (demo determinística offline)

```text
ARA 279 · Pesquisadores Conectados — revisão aberta offline
Data de referência: 2026-12-16 · 4 manuscritos · 5 revisores · 3 comentários abertos
Apoio à organização da revisão aberta. Não substitui revisão por pares formal, comitê de ética nem as normas da revista ou da instituição.

- Marés e pesca artesanal no litoral norte (oceanografia, em revisão aberta) — prontidão 100/100
  revisor sugerido: Iris Melo (100/100) — área em comum: oceanografia; disponível; carga leve (1 revisões)
  revisor sugerido: Ana Serra (40/100) — disponível; carga leve (0 revisões)
  comentário [dados/resolvido] Iris Melo: Link dos dados conferido.
- Redes de colaboração entre laboratórios (computação, em revisão aberta) — prontidão 70/100
  pendências: publicar o código de análise; declarar conflitos de interesse
  revisor sugerido: Ana Serra (100/100) — área em comum: computação; disponível; carga leve (0 revisões)
  revisor sugerido: Rui Alves (100/100) — área em comum: computação; disponível; carga leve (2 revisões)
  comentário [método/aberto] Rui Alves: Detalhar o corte de arestas fracas.
  comentário [texto/aberto] Ana Serra: Figura 2 precisa de legenda completa.
- Solo vivo: cobertura vegetal em pequenas áreas (agronomia, pré-envio) — prontidão 60/100
  pendências: registrar aprovação ética quando aplicável; descrever o método de forma reproduzível; reforçar as referências (mínimo sugerido: 10)
  revisor sugerido: Sônia Terra (85/100) — área em comum: agronomia; disponível
  revisor sugerido: Ana Serra (40/100) — disponível; carga leve (0 revisões)
- Memória oral de feirantes da cidade (história, rascunho) — prontidão 55/100
  pendências: abrir ou descrever o acesso aos dados; publicar o código de análise; ajustar o resumo para 150–300 palavras
  revisor sugerido: Ana Serra (100/100) — área em comum: história; disponível; carga leve (0 revisões)
  revisor sugerido: Iris Melo (40/100) — disponível; carga leve (1 revisões)
  comentário [ética/aberto] João Prado: Confirmar consentimento das gravações antigas.
```

## Como rodar

Só biblioteca padrão da linguagem, zero dependências de rede.

```sh
./bin/ara279 demo
./bin/ara279 --version
./bin/ara279 serve        # http://127.0.0.1:2790
make test
make check
```

## API local

- `GET /api/health` → `{"ok":true,"agente":"ara279","porta":2790}`
- `GET /api/demo` → resultado completo da demo em JSON
- `POST /api/revisao` → analisa o JSON enviado no corpo e devolve o resultado

## Privacidade

Local e privado: servidor só em `127.0.0.1:2790`, sem CDN, sem telemetria e sem rede externa. Comunicação externa só aconteceria com endereço ou credencial que o próprio usuário indicasse — por padrão tudo é análise/simulação local determinística offline. Segredos ou tokens na entrada são mascarados na saída e nunca ecoados por inteiro. Dados de exemplo são fictícios.

## Ressalva científica

Apoio à organização da revisão aberta. **Não substitui revisão por pares formal, comitê de ética nem as normas da revista ou da instituição.**

## Testes

`make check` roda a suíte, regenera o gráfico em temporário e confere byte a byte com `assets/grafico.svg`, além da demo e do comando principal no exemplo.

## Licença

MIT © 2026 allyxzs. Veja [LICENSE](LICENSE).
