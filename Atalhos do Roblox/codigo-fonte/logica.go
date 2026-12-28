package main

import (
	"bytes"
	"errors"
	"regexp"
	"strings"
	"unicode"
)

// O ID do jogo fica gravado no final do .exe: MARCA + ID + "\n"
// A marca é montada em partes para não aparecer inteira no código do programa.
var marca = []byte(strings.Join([]string{"\n##ATALHO", "ROBLOX", "ID##"}, "-"))

var (
	reNumero = regexp.MustCompile(`^\d{1,19}$`)
	reGames  = regexp.MustCompile(`(?i)roblox\.com/(?:[a-z]{2}(?:-[a-z]{2})?/)?games/(\d{1,19})`)
	rePlace  = regexp.MustCompile(`(?i)[?&/]placeId=(\d{1,19})`)
	reRuim   = regexp.MustCompile(`[<>:"/\\|?*\x00-\x1f]`)
	reReserv = regexp.MustCompile(`(?i)^(con|prn|aux|nul|com\d|lpt\d)(\..*)?$`)
)

func extrairID(s string) (string, error) {
	s = strings.TrimSpace(s)
	if reNumero.MatchString(s) {
		return s, nil
	}
	for _, re := range []*regexp.Regexp{reGames, rePlace} {
		if m := re.FindStringSubmatch(s); m != nil {
			return m[1], nil
		}
	}
	if strings.Contains(strings.ToLower(s), "/share") {
		return "", errors.New("Link de compartilhar não serve. Use o link da página do jogo.")
	}
	return "", errors.New("Não achei o jogo nesse link. Ele precisa ter /games/ e um número.")
}

func limparNome(s string) string {
	s = strings.Trim(reRuim.ReplaceAllString(s, ""), " .")
	if r := []rune(s); len(r) > 80 {
		s = strings.Trim(string(r[:80]), " .")
	}
	if s == "" || reReserv.MatchString(s) {
		return "Jogo Roblox"
	}
	return s
}

func lerID(exe []byte) string {
	i := bytes.LastIndex(exe, marca)
	if i < 0 {
		return ""
	}
	id := strings.TrimSpace(string(exe[i+len(marca):]))
	if !reNumero.MatchString(id) {
		return ""
	}
	return id
}

func gravarID(exe []byte, id string) []byte {
	out := append([]byte{}, exe...)
	out = append(out, marca...)
	return append(out, id+"\n"...)
}

var reColchete = regexp.MustCompile(`\[[^\]]*\]`)

// "[🎃] Adopt Me!" vira "Adopt Me!"
func nomeSugerido(s string) string {
	s = reColchete.ReplaceAllString(s, " ")
	s = strings.Map(func(r rune) rune {
		if r < 0x80 || unicode.IsLetter(r) || unicode.IsNumber(r) || unicode.IsMark(r) && r != 0xFE0F {
			return r
		}
		return ' '
	}, s)
	return limparNome(strings.Join(strings.Fields(s), " "))
}

// Lê as linhas novas do log do Roblox. voltouMenu muda só quando algo relevante aparece.
func analisarLog(txt string, voltouMenu bool) bool {
	for _, l := range strings.Split(txt, "\n") {
		if strings.Contains(l, "[FLog::SingleSurfaceApp] leaveUGCGameInternal") {
			voltouMenu = true
		} else if strings.Contains(l, "[FLog::Output] ! Joining game") {
			voltouMenu = false
		}
	}
	return voltouMenu
}
