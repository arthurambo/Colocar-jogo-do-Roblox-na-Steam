package main

import (
	"image"
	"os/exec"
	"path/filepath"
	"runtime"
	"syscall"
	"unsafe"
)

var (
	g32 = syscall.NewLazyDLL("gdi32.dll")

	defProc, regClass, createWin = u32.NewProc("DefWindowProcW"), u32.NewProc("RegisterClassExW"), u32.NewProc("CreateWindowExW")
	getMsg, transMsg, dispMsg    = u32.NewProc("GetMessageW"), u32.NewProc("TranslateMessage"), u32.NewProc("DispatchMessageW")
	isDlgMsg, postMsg, sendMsg   = u32.NewProc("IsDialogMessageW"), u32.NewProc("PostMessageW"), u32.NewProc("SendMessageW")
	postQuit, setTimer           = u32.NewProc("PostQuitMessage"), u32.NewProc("SetTimer")
	killTimer, invalidate        = u32.NewProc("KillTimer"), u32.NewProc("InvalidateRect")
	beginPaint, endPaint         = u32.NewProc("BeginPaint"), u32.NewProc("EndPaint")
	fillRect, drawText           = u32.NewProc("FillRect"), u32.NewProc("DrawTextW")
	adjustRect, showWin          = u32.NewProc("AdjustWindowRect"), u32.NewProc("ShowWindow")
	getText, setText             = u32.NewProc("GetWindowTextW"), u32.NewProc("SetWindowTextW")
	setFocus, enableWin          = u32.NewProc("SetFocus"), u32.NewProc("EnableWindow")
	loadIcon, loadCursor         = u32.NewProc("LoadIconW"), u32.NewProc("LoadCursorW")
	getDC, releaseDC, sysMetric  = u32.NewProc("GetDC"), u32.NewProc("ReleaseDC"), u32.NewProc("GetSystemMetrics")
	getModule                    = k32.NewProc("GetModuleHandleW")
	brush, pen, font             = g32.NewProc("CreateSolidBrush"), g32.NewProc("CreatePen"), g32.NewProc("CreateFontW")
	selObj, delObj, roundRect    = g32.NewProc("SelectObject"), g32.NewProc("DeleteObject"), g32.NewProc("RoundRect")
	textColor, bkColor, bkMode   = g32.NewProc("SetTextColor"), g32.NewProc("SetBkColor"), g32.NewProc("SetBkMode")
	devCaps, setDIB              = g32.NewProc("GetDeviceCaps"), g32.NewProc("SetDIBitsToDevice")
	dwmSet                       = dwm.NewProc("DwmSetWindowAttribute")
)

type wndClass struct {
	size, style                        uint32
	proc                               uintptr
	clsExtra, wndExtra                 int32
	inst, icon, cursor, bg, menu, name uintptr
	iconSm                             uintptr
}
type msgT struct {
	hwnd           uintptr
	msg            uint32
	wp, lp         uintptr
	time           uint32
	x, y, reservar int32
}
type paintT struct {
	hdc   uintptr
	erase int32
	rc    rect
	resto [40]byte
}
type drawItem struct {
	tipo, id, item, acao, estado uint32
	hwnd, hdc                    uintptr
	rc                           rect
	dados                        uintptr
}

// Cores no formato do Windows (BBGGRR)
const (
	corFundo, corCaixa, corBorda    = 0x20180F + 0x030303, 0x3A2C22, 0x57463A
	corTexto, corFraca              = 0xF5EFEA, 0xB3A196
	corAzul, corAzulEsc, corApagada = 0xF56B4C, 0xD0532F, 0x4A3B30
	corErro, corOk                  = 0x7C7CFF, 0x8FD67A

	idCriar, idLink, idNome, idPasta = 1, 101, 102, 103
	msgBusca                         = 0x8001
)

type busca struct {
	num int
	j   *jogo
	id  string
	err error
}

var ui struct {
	eu                             string
	hwnd, link, nome, criar, pasta uintptr
	fonte, fonteG, fonteP          uintptr
	brFundo, brCaixa               uintptr
	dpi                            int32
	num                            int
	atual                          *jogo
	mini                           []byte
	info, status                   string
	corStatus                      uintptr
	resultados                     chan busca
	ultimo                         string
}

func px(v int32) int32 { return v * ui.dpi / 96 }
func r4(x, y, l, a int32) rect {
	return rect{px(x), px(y), px(x + l), px(y + a)}
}

var cxLink, cxCard, cxNome = [4]int32{28, 92, 504, 40}, [4]int32{28, 148, 504, 112}, [4]int32{28, 300, 504, 40}

func texto(h uintptr) string {
	b := make([]uint16, 2048)
	getText.Call(h, uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)))
	return syscall.UTF16ToString(b)
}

func escrever(dc uintptr, s string, r rect, f, cor uintptr, modo uintptr) {
	if s == "" {
		return
	}
	selObj.Call(dc, f)
	textColor.Call(dc, cor)
	bkMode.Call(dc, 1)
	drawText.Call(dc, w(s), ^uintptr(0), uintptr(unsafe.Pointer(&r)), modo|0x800) // NOPREFIX
}

func caixa(dc uintptr, r rect, fundo, borda uintptr) {
	b, _, _ := brush.Call(fundo)
	p, _, _ := pen.Call(0, 1, borda)
	ob, _, _ := selObj.Call(dc, b)
	op, _, _ := selObj.Call(dc, p)
	roundRect.Call(dc, uintptr(r.L), uintptr(r.T), uintptr(r.R), uintptr(r.B), uintptr(px(10)), uintptr(px(10)))
	selObj.Call(dc, ob)
	selObj.Call(dc, op)
	delObj.Call(b)
	delObj.Call(p)
}

func status(s string, cor uintptr) {
	ui.status, ui.corStatus = s, cor
	invalidate.Call(ui.hwnd, 0, 1)
}

func pintar(h uintptr) {
	var ps paintT
	dc, _, _ := beginPaint.Call(h, uintptr(unsafe.Pointer(&ps)))
	escrever(dc, "Criador de Atalhos Roblox", r4(28, 18, 504, 34), ui.fonteG, corTexto, 0x20)
	escrever(dc, "Link do jogo", r4(28, 66, 504, 22), ui.fonteP, corFraca, 0x20)
	escrever(dc, "Nome do atalho", r4(28, 274, 504, 22), ui.fonteP, corFraca, 0x20)
	for _, c := range [][4]int32{cxLink, cxCard, cxNome} {
		caixa(dc, r4(c[0], c[1], c[2], c[3]), corCaixa, corBorda)
	}
	if ui.atual != nil && ui.atual.Nome != "" {
		n := px(80)
		if ui.mini != nil {
			bi := [10]uint32{40, uint32(n), uint32(-n), 1 | 32<<16}
			setDIB.Call(dc, uintptr(px(44)), uintptr(px(164)), uintptr(n), uintptr(n), 0, 0, 0, uintptr(n),
				uintptr(unsafe.Pointer(&ui.mini[0])), uintptr(unsafe.Pointer(&bi[0])), 0)
		}
		escrever(dc, ui.atual.Nome, r4(142, 176, 374, 28), ui.fonte, corTexto, 0x8020)
		escrever(dc, "por "+ui.atual.Criador, r4(142, 206, 374, 24), ui.fonteP, corFraca, 0x8020)
	} else {
		escrever(dc, ui.info, r4(44, 148, 472, 112), ui.fonteP, corFraca, 0x25)
	}
	escrever(dc, ui.status, r4(28, 416, 504, 48), ui.fonteP, ui.corStatus, 0x10)
	endPaint.Call(h, uintptr(unsafe.Pointer(&ps)))
}

func botao(d *drawItem) {
	cor, borda, txt, s := uintptr(corAzul), uintptr(corAzul), uintptr(0xFFFFFF), "Criar atalho"
	if d.id == idPasta {
		cor, borda, txt, s = corCaixa, corBorda, corTexto, "Abrir pasta"
	}
	if d.estado&1 != 0 { // pressionado
		if d.id == idCriar {
			cor = corAzulEsc
		} else {
			cor = corBorda
		}
	}
	if d.estado&4 != 0 { // desativado
		cor, borda, txt = corApagada, corApagada, corFraca
	}
	if d.estado&16 != 0 { // foco do teclado
		borda = 0xFFFFFF
	}
	fillRect.Call(d.hdc, uintptr(unsafe.Pointer(&d.rc)), ui.brFundo)
	caixa(d.hdc, d.rc, cor, borda)
	escrever(d.hdc, s, d.rc, ui.fonte, txt, 0x25)
}

func miniatura(im image.Image) []byte {
	n := int(px(80))
	m := redimensionar(im, n)
	out := make([]byte, 0, n*n*4)
	mix := func(c, f, a uint8) byte { return byte((int(c)*int(a) + int(f)*(255-int(a))) / 255) }
	for i := 0; i < len(m.Pix); i += 4 {
		p := m.Pix[i : i+4]
		out = append(out, mix(p[2], corCaixa>>16&255, p[3]), mix(p[1], corCaixa>>8&255, p[3]), mix(p[0], corCaixa&255, p[3]), 0)
	}
	return out
}

func ativarCriar(b bool) {
	v := uintptr(0)
	if b {
		v = 1
	}
	enableWin.Call(ui.criar, v)
}

func procurar() {
	ui.num++
	ui.atual, ui.mini = nil, nil
	ativarCriar(false)
	link := texto(ui.link)
	id, err := extrairID(link)
	if err != nil {
		ui.info = err.Error()
		if link == "" {
			ui.info = "Cole o link da página do jogo aqui em cima."
		}
		status("", 0)
		return
	}
	ui.info = "Procurando o jogo..."
	status("", 0)
	num := ui.num
	go func() {
		j, err := buscarJogo(id)
		ui.resultados <- busca{num, j, id, err}
		postMsg.Call(ui.hwnd, msgBusca, 0, 0)
	}()
}

func chegou(b busca) {
	if b.num != ui.num { // o link já mudou
		return
	}
	if b.err != nil {
		// Ainda dá para criar, só sem nome e ícone automáticos.
		ui.atual = &jogo{ID: b.id}
		ui.info = "Não consegui os dados do jogo. Confira o link e a internet.\r\nVocê ainda pode digitar um nome e criar sem ícone."
	} else {
		ui.atual = b.j
		if b.j.Icone != nil {
			ui.mini = miniatura(b.j.Icone)
		}
		setText.Call(ui.nome, w(nomeSugerido(b.j.Nome)))
	}
	ativarCriar(true)
	status("", 0)
}

func criarClicado() {
	if ui.atual == nil {
		return
	}
	nome := texto(ui.nome)
	if limparNome(nome) != nome {
		nome = limparNome(nome)
		setText.Call(ui.nome, w(nome))
	}
	destino, err := criarAtalho(ui.eu, nome, ui.atual, func() bool {
		r, _, _ := msgBox.Call(ui.hwnd, w("Já existe um atalho \""+nome+"\". Substituir?"), w("Criador de Atalhos"), 0x24)
		return r == 6
	})
	if err != nil {
		status(err.Error(), corErro)
	} else if destino != "" {
		ui.ultimo = destino
		status("Pronto! \""+nome+".exe\" foi criado. Agora é só adicionar na Steam em Jogos > Adicionar um jogo não Steam.", corOk)
	}
}

func proc(h uintptr, m uint32, wp, lp uintptr) uintptr {
	switch m {
	case 0x0F:
		pintar(h)
		return 0
	case 0x2B: // DRAWITEM
		botao(*(**drawItem)(unsafe.Pointer(&lp)))
		return 1
	case 0x133: // cor dos campos
		textColor.Call(wp, corTexto)
		bkColor.Call(wp, corCaixa)
		return ui.brCaixa
	case 0x111:
		switch id, cod := wp&0xFFFF, wp>>16&0xFFFF; {
		case id == idLink && cod == 0x300: // texto mudou: espera parar de digitar
			ativarCriar(false)
			setTimer.Call(h, 1, 500, 0)
		case id == idCriar:
			criarClicado()
		case id == idPasta:
			if ui.ultimo != "" {
				c := exec.Command("explorer.exe")
				c.SysProcAttr = &syscall.SysProcAttr{CmdLine: `explorer.exe /select,"` + ui.ultimo + `"`}
				c.Start()
			} else {
				abrir(filepath.Dir(ui.eu))
			}
		}
		return 0
	case 0x113:
		killTimer.Call(h, 1)
		procurar()
		return 0
	case msgBusca:
		chegou(<-ui.resultados)
		return 0
	case 0x02:
		postQuit.Call(0)
		return 0
	}
	r, _, _ := defProc.Call(h, uintptr(m), wp, lp)
	return r
}

func janela(eu string) {
	runtime.LockOSThread()
	ui.eu, ui.resultados = eu, make(chan busca, 64)
	ui.info = "Cole o link da página do jogo aqui em cima."
	dc, _, _ := getDC.Call(0)
	d, _, _ := devCaps.Call(dc, 88)
	releaseDC.Call(0, dc)
	if ui.dpi = int32(d); ui.dpi < 96 {
		ui.dpi = 96
	}
	fonte := func(tam int32, peso uintptr) uintptr {
		f, _, _ := font.Call(uintptr(-px(tam)), 0, 0, 0, peso, 0, 0, 0, 1, 0, 0, 5, 0, w("Segoe UI"))
		return f
	}
	ui.fonte, ui.fonteG, ui.fonteP = fonte(17, 600), fonte(24, 700), fonte(14, 400)
	ui.brFundo, _, _ = brush.Call(corFundo)
	ui.brCaixa, _, _ = brush.Call(corCaixa)
	inst, _, _ := getModule.Call(0)
	ico, _, _ := loadIcon.Call(inst, 1)
	cur, _, _ := loadCursor.Call(0, 32512)
	cls := w("CriadorAtalhosRoblox")
	wc := wndClass{proc: syscall.NewCallback(proc), inst: inst, icon: ico, cursor: cur, bg: ui.brFundo, name: cls, iconSm: ico}
	wc.size = uint32(unsafe.Sizeof(wc))
	regClass.Call(uintptr(unsafe.Pointer(&wc)))

	const estilo = 0x00CA0000 | 0x02000000 // título, fechar, minimizar, CLIPCHILDREN
	r := rect{0, 0, px(560), px(476)}
	adjustRect.Call(uintptr(unsafe.Pointer(&r)), estilo, 0)
	lw, lh := r.R-r.L, r.B-r.T
	sx, _, _ := sysMetric.Call(0)
	sy, _, _ := sysMetric.Call(1)
	ui.hwnd, _, _ = createWin.Call(0, cls, w("Criador de Atalhos Roblox"), estilo,
		uintptr((int32(sx)-lw)/2), uintptr((int32(sy)-lh)/2), uintptr(lw), uintptr(lh), 0, 0, inst, 0)
	if dwmSet.Find() == nil { // barra de título escura
		um := uint32(1)
		dwmSet.Call(ui.hwnd, 20, uintptr(unsafe.Pointer(&um)), 4)
	}
	filho := func(classe string, est uintptr, x, y, l, a int32, id uintptr, f uintptr) uintptr {
		h, _, _ := createWin.Call(0, w(classe), w(""), 0x50010000|est, uintptr(px(x)), uintptr(px(y)), uintptr(px(l)), uintptr(px(a)), ui.hwnd, id, inst, 0)
		sendMsg.Call(h, 0x30, f, 1)
		return h
	}
	fonteCampo := fonte(16, 400)
	ui.link = filho("EDIT", 0x80, 40, 101, 480, 24, idLink, fonteCampo)
	ui.nome = filho("EDIT", 0x80, 40, 309, 480, 24, idNome, fonteCampo)
	sendMsg.Call(ui.nome, 0xC5, 80, 0)
	ui.criar = filho("BUTTON", 0xB, 28, 358, 330, 44, idCriar, ui.fonte)
	ui.pasta = filho("BUTTON", 0xB, 370, 358, 162, 44, idPasta, ui.fonte)
	ativarCriar(false)
	showWin.Call(ui.hwnd, 5)
	setFocus.Call(ui.link)
	var m msgT
	for {
		if r, _, _ := getMsg.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0); int32(r) <= 0 {
			return
		}
		if r, _, _ := isDlgMsg.Call(ui.hwnd, uintptr(unsafe.Pointer(&m))); r == 0 {
			transMsg.Call(uintptr(unsafe.Pointer(&m)))
			dispMsg.Call(uintptr(unsafe.Pointer(&m)))
		}
	}
}
