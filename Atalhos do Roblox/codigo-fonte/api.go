package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"time"
)

// Endereços públicos do Roblox (não precisam de login).
var (
	apiUniverso = "https://apis.roblox.com"
	apiJogos    = "https://games.roblox.com"
	apiIcones   = "https://thumbnails.roblox.com"
)

type jogo struct {
	ID, Nome, Criador string
	Icone             image.Image
}

var cliente = &http.Client{Timeout: 15 * time.Second}

func baixar(url string) ([]byte, error) {
	r, err := cliente.Get(url)
	if err != nil {
		return nil, err
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		return nil, fmt.Errorf("resposta %d", r.StatusCode)
	}
	return io.ReadAll(io.LimitReader(r.Body, 8<<20))
}

func baixarJSON(url string, v any) error {
	b, err := baixar(url)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, v)
}

func buscarJogo(id string) (*jogo, error) {
	var u struct{ UniverseID int64 }
	if err := baixarJSON(apiUniverso+"/universes/v1/places/"+id+"/universe", &u); err != nil {
		return nil, err
	}
	if u.UniverseID == 0 {
		return nil, errors.New("jogo não encontrado")
	}
	var g struct {
		Data []struct {
			Name    string
			Creator struct{ Name string }
		}
	}
	if err := baixarJSON(fmt.Sprintf("%s/v1/games?universeIds=%d", apiJogos, u.UniverseID), &g); err != nil {
		return nil, err
	}
	if len(g.Data) == 0 {
		return nil, errors.New("jogo não encontrado")
	}
	j := &jogo{ID: id, Nome: g.Data[0].Name, Criador: g.Data[0].Creator.Name}
	// Sem ícone ainda dá para criar o atalho, então erros aqui não param nada.
	var t struct {
		Data []struct{ State, ImageURL string }
	}
	if baixarJSON(fmt.Sprintf("%s/v1/games/icons?universeIds=%d&size=256x256&format=Png&isCircular=false", apiIcones, u.UniverseID), &t) == nil && len(t.Data) > 0 && t.Data[0].State == "Completed" {
		if r, err := cliente.Get(t.Data[0].ImageURL); err == nil {
			defer r.Body.Close()
			if im, _, err := image.Decode(io.LimitReader(r.Body, 8<<20)); err == nil {
				j.Icone = im
			}
		}
	}
	return j, nil
}
