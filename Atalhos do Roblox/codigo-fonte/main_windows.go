package main

import "os"

func main() {
	eu, err := os.Executable()
	if err != nil {
		return
	}
	if len(os.Args) == 3 && os.Args[1] == "--vigia" {
		vigiar(os.Args[2])
		return
	}
	if len(os.Args) == 3 && os.Args[1] == "--icone-padrao" { // usado só na montagem
		if porIcone(os.Args[2], iconePadrao()) != nil {
			os.Exit(1)
		}
		return
	}
	exe, err := os.ReadFile(eu)
	if err != nil {
		return
	}
	if id := lerID(exe); id != "" {
		jogar(eu, id)
		return
	}
	janela(eu)
}
