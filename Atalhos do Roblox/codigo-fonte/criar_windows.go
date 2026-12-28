package main

import (
	"errors"
	"image"
	"os"
	"path/filepath"
	"syscall"
	"unsafe"
)

var (
	beginRes = k32.NewProc("BeginUpdateResourceW")
	updRes   = k32.NewProc("UpdateResourceW")
	endRes   = k32.NewProc("EndUpdateResourceW")
	shNotify = s32.NewProc("SHChangeNotify")
)

const manifesto = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<assembly xmlns="urn:schemas-microsoft-com:asm.v1" manifestVersion="1.0">
<trustInfo xmlns="urn:schemas-microsoft-com:asm.v3"><security><requestedPrivileges><requestedExecutionLevel level="asInvoker" uiAccess="false"/></requestedPrivileges></security></trustInfo>
<application xmlns="urn:schemas-microsoft-com:asm.v3"><windowsSettings><dpiAware xmlns="http://schemas.microsoft.com/SMI/2005/WindowsSettings">true</dpiAware></windowsSettings></application>
</assembly>`

func porIcone(exe string, im image.Image) error {
	h, _, err := beginRes.Call(w(exe), 1)
	if h == 0 {
		return err
	}
	ps := partesIcone(im)
	ok := true
	por := func(tipo, id uintptr, d []byte) {
		r, _, e := updRes.Call(h, tipo, id, 0, uintptr(unsafe.Pointer(&d[0])), uintptr(len(d)))
		if r == 0 {
			ok, err = false, e
		}
	}
	for i, p := range ps {
		por(3, uintptr(i+1), p.dados)
	}
	por(14, 1, grupoIcone(ps))
	por(24, 1, []byte(manifesto))
	descartar := uintptr(0)
	if !ok {
		descartar = 1
	}
	if r, _, e := endRes.Call(h, descartar); r == 0 {
		return e
	}
	if !ok {
		return err
	}
	return nil
}

var errExiste = errors.New("Já existe outro arquivo com esse nome. Escolha outro.")

func criarAtalho(eu, nome string, j *jogo, confirma func() bool) (string, error) {
	base, err := os.ReadFile(eu)
	if err != nil {
		return "", err
	}
	destino := filepath.Join(filepath.Dir(eu), nome+".exe")
	if velho, err := os.ReadFile(destino); err == nil {
		if lerID(velho) == "" { // só substitui arquivos que sejam atalhos nossos
			return "", errExiste
		}
		if !confirma() {
			return "", nil
		}
	} else if !os.IsNotExist(err) {
		return "", errExiste
	}
	f, err := os.CreateTemp(filepath.Dir(eu), "atalho-*.tmp")
	if err != nil {
		return "", errors.New("Não consigo salvar nesta pasta. Mova o programa para outra.")
	}
	tmp := f.Name()
	defer os.Remove(tmp)
	_, err = f.Write(base)
	if e := f.Close(); err == nil {
		err = e
	}
	if err != nil {
		return "", err
	}
	if j.Icone != nil {
		if err := porIcone(tmp, j.Icone); err != nil {
			return "", errors.New("Não consegui colocar o ícone: " + err.Error())
		}
	}
	comIcone, err := os.ReadFile(tmp)
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(tmp, gravarID(comIcone, j.ID), 0o755); err != nil {
		return "", err
	}
	if err := os.Rename(tmp, destino); err != nil {
		if errors.Is(err, syscall.ERROR_ACCESS_DENIED) || errors.Is(err, syscall.Errno(32)) {
			return "", errors.New("Esse atalho está aberto. Feche o jogo e tente de novo.")
		}
		return "", err
	}
	shNotify.Call(0x08000000, 0, 0, 0) // atualiza os ícones no Explorer
	return destino, nil
}
