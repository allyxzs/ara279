package main

// Núcleo do ARA 279: colaboração científica e revisão aberta, 100% offline.
import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

const dataRef = "2026-12-16"
const avisoCientifico = "Apoio à organização da revisão aberta. Não substitui revisão por pares formal, comitê de ética nem as normas da revista ou da instituição."

var reSegredo = regexp.MustCompile(`(?i)\b(token|segredo|senha|api[_-]?key|chave)\s*[:=]\s*\S+`)
var reLongo = regexp.MustCompile(`\b[A-Za-z0-9_\-]{24,}\b`)

func mascarar(s string) string {
	s = reSegredo.ReplaceAllString(s, "$1=••••")
	return reLongo.ReplaceAllString(s, "••••")
}

type Comentario struct {
	Autor     string `json:"autor"`
	Tipo      string `json:"tipo"`
	Texto     string `json:"texto"`
	Resolvido bool   `json:"resolvido"`
}
type Manuscrito struct {
	Titulo              string       `json:"titulo"`
	Area                string       `json:"area"`
	Autores             []string     `json:"autores"`
	Instituicoes        []string     `json:"instituicoes"`
	Status              string       `json:"status"`
	Metodo              string       `json:"metodo"`
	DadosAbertos        bool         `json:"dados_abertos"`
	CodigoAberto        bool         `json:"codigo_aberto"`
	EticaAprovada       bool         `json:"etica_aprovada"`
	ConflitosDeclarados bool         `json:"conflitos_declarados"`
	ResumoPalavras      int          `json:"resumo_palavras"`
	Referencias         int          `json:"referencias"`
	Comentarios         []Comentario `json:"comentarios"`
	Token               string       `json:"token,omitempty"`
}
type Revisor struct {
	Nome        string   `json:"nome"`
	Areas       []string `json:"areas"`
	Instituicao string   `json:"instituicao"`
	Disponivel  bool     `json:"disponivel"`
	Carga       int      `json:"carga"`
}
type Entrada struct {
	Manuscritos []Manuscrito `json:"manuscritos"`
	Revisores   []Revisor    `json:"revisores"`
}
type Sugestao struct {
	Revisor string   `json:"revisor"`
	Nota    int      `json:"nota"`
	Motivos []string `json:"motivos"`
}
type Avaliacao struct {
	Titulo             string       `json:"titulo"`
	Area               string       `json:"area"`
	Status             string       `json:"status"`
	Autores            []string     `json:"autores"`
	Prontidao          int          `json:"prontidao"`
	Pendencias         []string     `json:"pendencias"`
	ComentariosAbertos int          `json:"comentarios_abertos"`
	Comentarios        []Comentario `json:"comentarios"`
	RevisoresSugeridos []Sugestao   `json:"revisores_sugeridos"`
}
type Resultado struct {
	Agente         string         `json:"agente"`
	DataReferencia string         `json:"data_referencia"`
	Aviso          string         `json:"aviso"`
	Manuscritos    []Avaliacao    `json:"manuscritos"`
	Resumo         map[string]any `json:"resumo"`
	Alertas        []string       `json:"alertas"`
}

func norm(s string) string {
	r := strings.NewReplacer("á", "a", "à", "a", "â", "a", "ã", "a", "é", "e", "ê", "e", "í", "i", "ó", "o", "ô", "o", "õ", "o", "ú", "u", "ç", "c")
	return strings.TrimSpace(r.Replace(strings.ToLower(s)))
}
func contem(lista []string, alvo string) bool {
	for _, item := range lista {
		if norm(item) == norm(alvo) {
			return true
		}
	}
	return false
}
func prontidao(m Manuscrito) (int, []string) {
	nota := 0
	pendencias := []string{}
	checa := func(ok bool, pontos int, pendencia string) {
		if ok {
			nota += pontos
		} else {
			pendencias = append(pendencias, pendencia)
		}
	}
	checa(m.DadosAbertos, 20, "abrir ou descrever o acesso aos dados")
	checa(m.CodigoAberto, 15, "publicar o código de análise")
	checa(m.EticaAprovada, 20, "registrar aprovação ética quando aplicável")
	checa(m.ConflitosDeclarados, 15, "declarar conflitos de interesse")
	checa(strings.TrimSpace(m.Metodo) != "", 15, "descrever o método de forma reproduzível")
	checa(m.ResumoPalavras >= 150 && m.ResumoPalavras <= 300, 10, "ajustar o resumo para 150–300 palavras")
	checa(m.Referencias >= 10, 5, "reforçar as referências (mínimo sugerido: 10)")
	return nota, pendencias
}
func sugerirRevisores(m Manuscrito, revisores []Revisor) []Sugestao {
	sugestoes := []Sugestao{}
	for _, r := range revisores {
		if contem(m.Autores, r.Nome) || contem(m.Instituicoes, r.Instituicao) {
			continue // conflito: autor ou mesma instituição
		}
		nota := 0
		motivos := []string{}
		if contem(r.Areas, m.Area) {
			nota += 60
			motivos = append(motivos, "área em comum: "+m.Area)
		}
		if r.Disponivel {
			nota += 25
			motivos = append(motivos, "disponível")
		}
		if r.Carga <= 2 {
			nota += 15
			motivos = append(motivos, fmt.Sprintf("carga leve (%d revisões)", r.Carga))
		}
		if nota > 0 {
			sugestoes = append(sugestoes, Sugestao{mascarar(r.Nome), nota, motivos})
		}
	}
	sort.Slice(sugestoes, func(i, j int) bool {
		if sugestoes[i].Nota != sugestoes[j].Nota {
			return sugestoes[i].Nota > sugestoes[j].Nota
		}
		return sugestoes[i].Revisor < sugestoes[j].Revisor
	})
	if len(sugestoes) > 2 {
		sugestoes = sugestoes[:2]
	}
	return sugestoes
}
func analisar(e Entrada) (Resultado, error) {
	if len(e.Manuscritos) == 0 {
		return Resultado{}, fmt.Errorf("informe ao menos 1 manuscrito em 'manuscritos'")
	}
	avaliacoes := []Avaliacao{}
	status := map[string]int{}
	abertosTotal, maior := 0, 0
	alertas := []string{}
	for _, m := range e.Manuscritos {
		if strings.TrimSpace(m.Titulo) == "" {
			return Resultado{}, fmt.Errorf("cada manuscrito precisa de um título")
		}
		nota, pendencias := prontidao(m)
		if nota > maior {
			maior = nota
		}
		abertos := 0
		comentarios := []Comentario{}
		for _, c := range m.Comentarios {
			if !c.Resolvido {
				abertos++
			}
			comentarios = append(comentarios, Comentario{mascarar(c.Autor), mascarar(c.Tipo), mascarar(c.Texto), c.Resolvido})
		}
		abertosTotal += abertos
		st := mascarar(m.Status)
		if st == "" {
			st = "rascunho"
		}
		status[st]++
		autores := []string{}
		for _, a := range m.Autores {
			autores = append(autores, mascarar(a))
		}
		sugeridos := sugerirRevisores(m, e.Revisores)
		if len(sugeridos) == 0 {
			alertas = append(alertas, mascarar(m.Titulo)+": nenhum revisor sem conflito encontrado.")
		}
		avaliacoes = append(avaliacoes, Avaliacao{
			Titulo: mascarar(m.Titulo), Area: mascarar(m.Area), Status: st, Autores: autores,
			Prontidao: nota, Pendencias: pendencias, ComentariosAbertos: abertos,
			Comentarios: comentarios, RevisoresSugeridos: sugeridos,
		})
	}
	sort.Slice(avaliacoes, func(i, j int) bool {
		if avaliacoes[i].Prontidao != avaliacoes[j].Prontidao {
			return avaliacoes[i].Prontidao > avaliacoes[j].Prontidao
		}
		return avaliacoes[i].Titulo < avaliacoes[j].Titulo
	})
	return Resultado{
		Agente: "ara279", DataReferencia: dataRef, Aviso: avisoCientifico,
		Manuscritos: avaliacoes,
		Resumo: map[string]any{
			"manuscritos": len(avaliacoes), "revisores": len(e.Revisores),
			"maior_prontidao": maior, "comentarios_abertos": abertosTotal, "por_status": status,
		},
		Alertas: alertas,
	}, nil
}
func demoEntrada() Entrada {
	return Entrada{
		Manuscritos: []Manuscrito{
			{Titulo: "Marés e pesca artesanal no litoral norte", Area: "oceanografia",
				Autores: []string{"Lia Prado", "Tomé Reis"}, Instituicoes: []string{"Universidade do Litoral"},
				Status: "em revisão aberta", Metodo: "séries de maré e entrevistas codificadas",
				DadosAbertos: true, CodigoAberto: true, EticaAprovada: true, ConflitosDeclarados: true,
				ResumoPalavras: 220, Referencias: 24,
				Comentarios: []Comentario{{"Iris Melo", "dados", "Link dos dados conferido.", true}}},
			{Titulo: "Redes de colaboração entre laboratórios", Area: "computação",
				Autores: []string{"Caio Nunes"}, Instituicoes: []string{"Instituto de Dados"},
				Status: "em revisão aberta", Metodo: "grafo de coautoria 2015–2025",
				DadosAbertos: true, CodigoAberto: false, EticaAprovada: true, ConflitosDeclarados: false,
				ResumoPalavras: 180, Referencias: 18,
				Comentarios: []Comentario{
					{"Rui Alves", "método", "Detalhar o corte de arestas fracas.", false},
					{"Ana Serra", "texto", "Figura 2 precisa de legenda completa.", false}}},
			{Titulo: "Memória oral de feirantes da cidade", Area: "história",
				Autores: []string{"Marta Vieira"}, Instituicoes: []string{"Universidade Central"},
				Status: "rascunho", Metodo: "história oral com roteiro semiestruturado",
				DadosAbertos: false, CodigoAberto: false, EticaAprovada: true, ConflitosDeclarados: true,
				ResumoPalavras: 340, Referencias: 31,
				Comentarios: []Comentario{{"João Prado", "ética", "Confirmar consentimento das gravações antigas.", false}}},
			{Titulo: "Solo vivo: cobertura vegetal em pequenas áreas", Area: "agronomia",
				Autores: []string{"Beto Ramos", "Lia Prado"}, Instituicoes: []string{"Estação Experimental Sul"},
				Status: "pré-envio", Metodo: "",
				DadosAbertos: true, CodigoAberto: true, EticaAprovada: false, ConflitosDeclarados: true,
				ResumoPalavras: 160, Referencias: 9},
		},
		Revisores: []Revisor{
			{"Iris Melo", []string{"oceanografia", "clima"}, "Instituto do Mar", true, 1},
			{"Rui Alves", []string{"computação", "redes"}, "Universidade do Vale", true, 2},
			{"Ana Serra", []string{"computação", "história"}, "Arquivo Nacional", true, 0},
			{"João Prado", []string{"história"}, "Universidade Central", true, 1},
			{"Sônia Terra", []string{"agronomia", "solos"}, "Instituto Agrário", true, 3},
		},
	}
}
func demo() Resultado {
	r, _ := analisar(demoEntrada())
	return r
}
func formatar(r Resultado) string {
	var b strings.Builder
	fmt.Fprintf(&b, "ARA 279 · Pesquisadores Conectados — revisão aberta offline\n")
	fmt.Fprintf(&b, "Data de referência: %s · %v manuscritos · %v revisores · %v comentários abertos\n%s\n\n",
		r.DataReferencia, r.Resumo["manuscritos"], r.Resumo["revisores"], r.Resumo["comentarios_abertos"], r.Aviso)
	for _, m := range r.Manuscritos {
		fmt.Fprintf(&b, "- %s (%s, %s) — prontidão %d/100\n", m.Titulo, m.Area, m.Status, m.Prontidao)
		if len(m.Pendencias) > 0 {
			fmt.Fprintf(&b, "  pendências: %s\n", strings.Join(m.Pendencias, "; "))
		}
		for _, s := range m.RevisoresSugeridos {
			fmt.Fprintf(&b, "  revisor sugerido: %s (%d/100) — %s\n", s.Revisor, s.Nota, strings.Join(s.Motivos, "; "))
		}
		for _, c := range m.Comentarios {
			estado := "aberto"
			if c.Resolvido {
				estado = "resolvido"
			}
			fmt.Fprintf(&b, "  comentário [%s/%s] %s: %s\n", c.Tipo, estado, c.Autor, c.Texto)
		}
	}
	for _, a := range r.Alertas {
		fmt.Fprintf(&b, "alerta: %s\n", a)
	}
	return b.String()
}
func graficoSVG(r Resultado) string {
	var barras strings.Builder
	for i, m := range r.Manuscritos {
		y := 92 + i*64
		larg := 560 * m.Prontidao / 100
		cor := "#38bdf8"
		if i%2 == 1 {
			cor = "#a5f3fc"
		}
		fmt.Fprintf(&barras, `<text x="40" y="%d" font-family="sans-serif" font-size="16" fill="#f0f9ff">%s</text><rect x="40" y="%d" width="560" height="20" rx="10" fill="#0c2a4d"/><rect x="40" y="%d" width="%d" height="20" rx="10" fill="%s"/><text x="%d" y="%d" font-family="sans-serif" font-size="16" fill="#a5f3fc">%d</text>`,
			y+22, m.Titulo, y+32, y+32, larg, cor, 52+larg, y+48, m.Prontidao)
	}
	altura := 140 + len(r.Manuscritos)*64
	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="760" height="%d" viewBox="0 0 760 %d"><rect width="100%%" height="100%%" rx="24" fill="#051026"/><text x="40" y="52" font-family="sans-serif" font-size="26" font-weight="700" fill="#ffffff">Prontidão dos manuscritos</text><text x="40" y="78" font-family="sans-serif" font-size="15" fill="#7dd3fc">dados · código · ética · método — demo do ARA 279</text>%s</svg>`+"\n",
		altura, altura, barras.String())
}
