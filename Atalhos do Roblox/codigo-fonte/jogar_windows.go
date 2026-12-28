package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"
)

const exeRoblox = "RobloxPlayerBeta.exe"

var (
	k32, u32, s32 = syscall.NewLazyDLL("kernel32.dll"), syscall.NewLazyDLL("user32.dll"), syscall.NewLazyDLL("shell32.dll")
	dwm           = syscall.NewLazyDLL("dwmapi.dll")
	msgBox        = u32.NewProc("MessageBoxW")
	enumWindows   = u32.NewProc("EnumWindows")
	isVisible     = u32.NewProc("IsWindowVisible")
	isIconic      = u32.NewProc("IsIconic")
	getRect       = u32.NewProc("GetWindowRect")
	winPid        = u32.NewProc("GetWindowThreadProcessId")
	shellExec     = s32.NewProc("ShellExecuteW")
	dwmGet        = dwm.NewProc("DwmGetWindowAttribute")
	createJob     = k32.NewProc("CreateJobObjectW")
	setJob        = k32.NewProc("SetInformationJobObject")
	assignJob     = k32.NewProc("AssignProcessToJobObject")
)

type rect struct{ L, T, R, B int32 }

// Guarda os últimos textos para o Go não liberar a memória durante a chamada.
var (
	textos   [512]*uint16
	proxText atomic.Uint32
)

func w(s string) uintptr {
	p, _ := syscall.UTF16PtrFromString(strings.ReplaceAll(s, "\x00", ""))
	textos[proxText.Add(1)%512] = p
	return uintptr(unsafe.Pointer(p))
}

func abrir(link string) bool {
	r, _, _ := shellExec.Call(0, w("open"), w(link), 0, 0, 1)
	return r > 32
}

// Diário curto em %TEMP%\atalho-roblox.log, para descobrir problemas.
var diario *os.File

func anotar(f string, a ...any) {
	if diario != nil {
		fmt.Fprintf(diario, time.Now().Format("15:04:05 ")+f+"\r\n", a...)
	}
}

func pidsRoblox() map[uint32]bool {
	pids := map[uint32]bool{}
	h, err := syscall.CreateToolhelp32Snapshot(syscall.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return pids
	}
	defer syscall.CloseHandle(h)
	var e syscall.ProcessEntry32
	e.Size = uint32(unsafe.Sizeof(e))
	for err = syscall.Process32First(h, &e); err == nil; err = syscall.Process32Next(h, &e) {
		if strings.EqualFold(syscall.UTF16ToString(e.ExeFile[:]), exeRoblox) {
			pids[e.ProcessID] = true
		}
	}
	return pids
}

var (
	alvo  map[uint32]bool
	achou bool
	olhar = syscall.NewCallback(func(hwnd, _ uintptr) uintptr {
		var pid uint32
		winPid.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
		if alvo[pid] && janelaReal(hwnd) {
			achou = true
			return 0
		}
		return 1
	})
)

// Ignora janelas invisíveis, ocultadas pelo Windows ou minúsculas, que o Roblox
// deixa para trás quando fica em segundo plano.
func janelaReal(h uintptr) bool {
	if v, _, _ := isVisible.Call(h); v == 0 {
		return false
	}
	var oculta uint32
	if dwmGet.Find() == nil {
		dwmGet.Call(h, 14, uintptr(unsafe.Pointer(&oculta)), 4)
	}
	if oculta != 0 {
		return false
	}
	if v, _, _ := isIconic.Call(h); v != 0 {
		return true
	}
	var r rect
	getRect.Call(h, uintptr(unsafe.Pointer(&r)))
	return r.R-r.L >= 200 && r.B-r.T >= 100
}

func robloxAberto(pids map[uint32]bool) bool {
	alvo, achou = pids, false
	if len(pids) > 0 {
		enumWindows.Call(olhar, 0)
	}
	return achou
}

func fecharRoblox() {
	for pid := range pidsRoblox() {
		h, err := syscall.OpenProcess(syscall.PROCESS_TERMINATE, false, pid)
		if err == nil {
			err = syscall.TerminateProcess(h, 0)
			syscall.CloseHandle(h)
		}
		anotar("fechar Roblox (pid %d): erro=%v", pid, err)
	}
}

// Grupo de processos: se este atalho for encerrado (botão Parar da Steam),
// o Windows fecha junto tudo o que estiver no grupo.
type grupo struct {
	h  uintptr
	ja map[uint32]bool
}

func novoGrupo() *grupo {
	h, _, _ := createJob.Call(0, 0)
	if h != 0 {
		var info [144]byte                             // JOBOBJECT_EXTENDED_LIMIT_INFORMATION (64 bits)
		*(*uint32)(unsafe.Pointer(&info[16])) = 0x2000 // KILL_ON_JOB_CLOSE
		if r, _, _ := setJob.Call(h, 9, uintptr(unsafe.Pointer(&info[0])), uintptr(len(info))); r == 0 {
			h = 0
		}
	}
	return &grupo{h, map[uint32]bool{}}
}

func (g *grupo) incluir(pids map[uint32]bool) {
	for pid := range pids {
		if g.h == 0 || g.ja[pid] {
			continue
		}
		g.ja[pid] = true
		h, err := syscall.OpenProcess(syscall.PROCESS_TERMINATE|0x0100, false, pid) // + SET_QUOTA
		if err == nil {
			var r uintptr
			if r, _, err = assignJob.Call(g.h, uintptr(h)); r != 0 {
				err = nil
			}
			syscall.CloseHandle(h)
		}
		anotar("Roblox (pid %d) no grupo: erro=%v", pid, err)
	}
}

// Segunda garantia: uma cópia deste programa espera o atalho sumir e fecha o Roblox.
func iniciarVigia(eu string) {
	for _, flags := range []uint32{0x01000000, 0} { // tenta sair do grupo da Steam
		c := exec.Command(eu, "--vigia", strconv.Itoa(os.Getpid()))
		c.SysProcAttr = &syscall.SysProcAttr{CreationFlags: flags}
		if err := c.Start(); err == nil {
			c.Process.Release()
			return
		}
	}
	anotar("vigia não iniciou")
}

func vigiar(pid string) {
	n, err := strconv.ParseUint(pid, 10, 32)
	if err != nil {
		return
	}
	h, err := syscall.OpenProcess(syscall.SYNCHRONIZE, false, uint32(n))
	if err != nil {
		return
	}
	syscall.WaitForSingleObject(h, syscall.INFINITE)
	fecharRoblox()
}

// Acompanha o log do próprio Roblox para saber quando a pessoa sai do jogo.
type leitorLog struct {
	pasta, atual string
	pos          map[string]int64
	menu         bool
}

func novoLeitor() *leitorLog {
	l := &leitorLog{pasta: filepath.Join(os.Getenv("LOCALAPPDATA"), "Roblox", "logs"), pos: map[string]int64{}}
	es, _ := os.ReadDir(l.pasta) // o que já estava escrito não interessa
	for _, e := range es {
		if i, err := e.Info(); err == nil {
			l.pos[e.Name()] = tamanho(filepath.Join(l.pasta, e.Name()), i.Size())
		}
	}
	return l
}

// O tamanho listado na pasta pode estar atrasado; abrir o arquivo dá o valor certo.
func tamanho(p string, senao int64) int64 {
	if f, err := os.Open(p); err == nil {
		defer f.Close()
		if i, err := f.Stat(); err == nil {
			return i.Size()
		}
	}
	return senao
}

func (l *leitorLog) voltouAoMenu() bool {
	es, _ := os.ReadDir(l.pasta)
	for _, e := range es {
		if !strings.Contains(strings.ToLower(e.Name()), "player") {
			continue
		}
		p := filepath.Join(l.pasta, e.Name())
		if i, err := e.Info(); err != nil || time.Since(i.ModTime()) > 24*time.Hour && l.pos[e.Name()] > 0 {
			continue
		}
		f, err := os.Open(p)
		if err != nil {
			continue
		}
		f.Seek(l.pos[e.Name()], io.SeekStart)
		b, _ := io.ReadAll(io.LimitReader(f, 16<<20))
		f.Close()
		// só linhas completas
		if n := strings.LastIndexByte(string(b), '\n') + 1; n > 0 {
			l.pos[e.Name()] += int64(n)
			antes := l.menu
			if l.menu = analisarLog(string(b[:n]), l.menu); l.menu != antes {
				anotar("log do Roblox: no menu=%v", l.menu)
			}
		}
	}
	return l.menu
}

func jogar(eu, id string) {
	diario, _ = os.Create(filepath.Join(os.TempDir(), "atalho-roblox.log"))
	anotar("jogo %s", id)
	log, g := novoLeitor(), novoGrupo()
	iniciarVigia(eu)
	if !abrir("roblox://placeId="+id) && !abrir("https://www.roblox.com/games/start?placeId="+id) {
		msgBox.Call(0, w("Não consegui abrir o Roblox. Ele está instalado?"), w("Atalho Roblox"), 0x10)
		return
	}
	limite := time.Now().Add(10 * time.Minute) // tempo para o Roblox atualizar, se precisar
	for {
		pids := pidsRoblox()
		g.incluir(pids)
		if robloxAberto(pids) {
			break
		}
		if time.Now().After(limite) {
			anotar("o Roblox não abriu")
			return
		}
		time.Sleep(500 * time.Millisecond)
	}
	anotar("janela do Roblox apareceu")
	var semJanela, noMenu int
	for semJanela < 4 && noMenu < 6 { // espera um pouco: pode ser só troca de janela ou de jogo
		time.Sleep(time.Second)
		pids := pidsRoblox()
		g.incluir(pids)
		if robloxAberto(pids) {
			semJanela = 0
		} else {
			semJanela++
		}
		if log.voltouAoMenu() {
			noMenu++
		} else {
			noMenu = 0
		}
	}
	anotar("fim: sem janela=%d, no menu=%d", semJanela, noMenu)
	fecharRoblox()
}
