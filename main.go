package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
)

const versao = "1.0.0"

func main() {
	args := os.Args[1:]
	cmd := "ajuda"
	if len(args) > 0 {
		cmd = args[0]
	}
	var err error
	switch cmd {
	case "--version":
		fmt.Println("ara279", versao)
	case "demo":
		fmt.Print(formatar(demo()))
	case "analisar":
		if len(args) < 2 {
			err = fmt.Errorf("uso: ara279 analisar <arquivo.json>")
			break
		}
		var dados []byte
		dados, err = os.ReadFile(args[1])
		if err == nil {
			var entrada Entrada
			if err = json.Unmarshal(dados, &entrada); err == nil {
				var r Resultado
				if r, err = analisar(entrada); err == nil {
					fmt.Print(formatar(r))
				}
			}
		}
	case "grafico":
		destino := "assets/grafico.svg"
		if len(args) > 1 {
			destino = args[1]
		}
		if err = os.WriteFile(destino, []byte(graficoSVG(demo())), 0o644); err == nil {
			fmt.Println("gráfico escrito em", destino)
		}
	case "serve":
		porta := 2790
		for i, a := range args {
			if a == "--port" && i+1 < len(args) {
				porta, err = strconv.Atoi(args[i+1])
			}
		}
		if err == nil {
			err = serve(porta)
		}
	case "ajuda", "-h", "--help":
		fmt.Println("ARA 279 · Pesquisadores Conectados\nUso: ara279 demo | analisar <arquivo.json> | grafico [saida.svg] | serve [--port N] | --version")
	default:
		err = fmt.Errorf("comando desconhecido: %s", cmd)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
}
