package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDemoDeterministica(t *testing.T) {
	a, _ := json.Marshal(demo())
	b, _ := json.Marshal(demo())
	if string(a) != string(b) || formatar(demo()) != formatar(demo()) {
		t.Fatal("demo não determinística")
	}
	r := demo()
	if r.Resumo["manuscritos"] != 4 || r.Resumo["comentarios_abertos"] != 3 {
		t.Fatalf("resumo inesperado: %v", r.Resumo)
	}
	if r.Manuscritos[0].Prontidao != 100 {
		t.Fatalf("líder deveria ter prontidão 100, tem %d", r.Manuscritos[0].Prontidao)
	}
	if !strings.Contains(formatar(r), "Não substitui revisão por pares formal") {
		t.Fatal("ressalva científica ausente")
	}
}
func TestConflitoExcluiRevisor(t *testing.T) {
	r := demo()
	for _, m := range r.Manuscritos {
		if m.Titulo == "Memória oral de feirantes da cidade" {
			for _, s := range m.RevisoresSugeridos {
				if s.Revisor == "João Prado" {
					t.Fatal("revisor da mesma instituição não pode ser sugerido")
				}
			}
		}
	}
}
func TestPendencias(t *testing.T) {
	nota, pendencias := prontidao(Manuscrito{ResumoPalavras: 100})
	if nota != 0 || len(pendencias) != 7 {
		t.Fatalf("nota %d pendências %v", nota, pendencias)
	}
}
func TestMascaraSegredo(t *testing.T) {
	if strings.Contains(mascarar("token=abc123segredo"), "abc123segredo") {
		t.Fatal("segredo vazou")
	}
	e := demoEntrada()
	e.Manuscritos[0].Titulo += " token=abc123segredo"
	r, _ := analisar(e)
	dados, _ := json.Marshal(r)
	if strings.Contains(string(dados), "abc123segredo") {
		t.Fatal("segredo vazou no resultado")
	}
}
func TestExigeManuscrito(t *testing.T) {
	if _, err := analisar(Entrada{}); err == nil {
		t.Fatal("deveria exigir manuscrito")
	}
}
func TestGraficoDeterministico(t *testing.T) {
	if graficoSVG(demo()) != graficoSVG(demo()) || !strings.Contains(graficoSVG(demo()), "Prontidão") {
		t.Fatal("gráfico inválido")
	}
}
func TestServidor(t *testing.T) {
	srv := httptest.NewServer(novoMux())
	defer srv.Close()
	for rota, trecho := range map[string]string{
		"/api/health": `"porta":2790`, "/api/demo": "ara279", "/": "MANUSCRITO EM REVISÃO ABERTA",
	} {
		resp, err := http.Get(srv.URL + rota)
		if err != nil || resp.StatusCode != 200 {
			t.Fatalf("%s: %v %v", rota, resp, err)
		}
		corpo, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if !strings.Contains(string(corpo), trecho) {
			t.Fatalf("%s sem %q", rota, trecho)
		}
	}
	resp, err := http.Post(srv.URL+"/api/revisao", "application/json",
		strings.NewReader(`{"manuscritos":[{"titulo":"X","area":"história","resumo_palavras":200,"referencias":12}],"revisores":[]}`))
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("POST falhou: %v %v", resp, err)
	}
	resp.Body.Close()
}
