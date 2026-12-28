package main

import "testing"

func TestTudo(t *testing.T) {
	for in, want := range map[string]string{
		"920587237": "920587237",
		" https://www.roblox.com/games/920587237/Adopt-Me ":          "920587237",
		"https://www.roblox.com/pt/games/920587237/Adopt-Me?x=1":     "920587237",
		"https://www.roblox.com/pt-br/games/920587237":               "920587237",
		"https://www.roblox.com/games/start?placeId=77&launchData=a": "77",
		"roblox://placeId=88": "88",
		"https://www.roblox.com/share?code=abc&type=ExperienceDetails": "",
		"oi": "", "": "",
	} {
		if got, _ := extrairID(in); got != want {
			t.Errorf("%q: %q != %q", in, got, want)
		}
	}
	for in, want := range map[string]string{"Pega: Ladrão?": "Pega Ladrão", "..": "Jogo Roblox", "CON": "Jogo Roblox", "Conan": "Conan"} {
		if g := limparNome(in); g != want {
			t.Errorf("%q: %q", in, g)
		}
	}
	if lerID([]byte("MZabc")) != "" || lerID(gravarID([]byte("MZabc"), "42")) != "42" {
		t.Error("gravação")
	}
}

func TestNovo(t *testing.T) {
	for in, want := range map[string]string{"[🎃] Adopt Me!": "Adopt Me!", "🔥Fuga da Prisão 2🔥 [UPD]": "Fuga da Prisão 2", "🎃": "Jogo Roblox", "ブルックヘブン": "ブルックヘブン"} {
		if g := nomeSugerido(in); g != want {
			t.Errorf("%q: %q", in, g)
		}
	}
	sai, entra := "x [FLog::SingleSurfaceApp] leaveUGCGameInternal\n", "x [FLog::Output] ! Joining game 'a' place 1\n"
	if !analisarLog(entra+sai, false) || analisarLog(sai+entra, false) || !analisarLog("nada", true) {
		t.Error("log")
	}
}
