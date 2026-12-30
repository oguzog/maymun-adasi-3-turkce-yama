package main

import (
	"errors"
	"io"
	"maymunadasi/cekirdek"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// Kurulumdan sonra bu programın bir kopyası oyunun klasöründe durur ve seçim penceresini açar
const secimAdi = "Maymun Adasi 3 Turkce.exe"

var (
	secKlasor, secHata string
	secDugme           []uintptr
)

func kurulu() string {
	e, _ := os.Executable()
	k := filepath.Dir(e)
	for _, a := range []string{cekirdek.Isaret, "oyun.ini"} {
		if _, er := os.Stat(filepath.Join(k, a)); er != nil {
			return ""
		}
	}
	return k
}

func secimKoy(h string) error {
	e, _ := os.Executable()
	hd := filepath.Join(h, secimAdi)
	if strings.EqualFold(e, hd) {
		return nil
	}
	r, er := os.Open(e)
	if er != nil {
		return er
	}
	defer r.Close()
	w, er := os.Create(hd)
	if er != nil {
		return errors.New("Oyun seçim penceresi açık. Kapatıp yeniden dene.")
	}
	if _, er = io.Copy(w, r); er != nil {
		w.Close()
		return er
	}
	return w.Close()
}

func oyna(i int) {
	h, k := secKlasor, cekirdek.Kipler[i]
	exe := filepath.Join(h, "scummvm", "scummvm.exe")
	if _, e := os.Stat(exe); e != nil {
		exe = scummBul()
	}
	if exe == "" {
		kutu("ScummVM bulunamadı. Kurulumu yeniden çalıştır.", 0x10)
		return
	}
	if e := cekirdek.BicimAyarla(h, k); e != nil {
		kutu("Ayar dosyası yazılamadı.\n\n"+e.Error(), 0x10)
		return
	}
	os.WriteFile(filepath.Join(h, "son-secim.txt"), []byte(k.Klasor), 0644)
	u32.NewProc("ShowWindow").Call(pana, 0)
	go func() {
		t := time.Now()
		c := exec.Command(exe, "-c", "oyun.ini", cekirdek.OyunAdi)
		c.Dir = h
		e := c.Run()
		secHata = ""
		if e != nil && time.Since(t) < 5*time.Second {
			secHata = "Oyun açılamadı.\n\n" + e.Error()
		}
		pPost.Call(pana, 0x8003, 0, 0)
	}()
}

func secYordam(h, m, wp, lp uintptr) uintptr {
	switch m {
	case 0x111:
		if wp>>16 == 0 && lp != 0 {
			for i, d := range secDugme {
				if d == lp {
					oyna(i)
				}
			}
		}
		return 0
	case 0x8003: // oyun kapandı: başka seçenekle devam edilebilsin
		u32.NewProc("ShowWindow").Call(pana, 5)
		u32.NewProc("SetForegroundWindow").Call(pana)
		odak()
		if secHata != "" {
			kutu(secHata, 0x10)
		}
		return 0
	case 0x138:
		g32.NewProc("SetBkMode").Call(wp, 1)
		return fircaB
	case 0x10:
		os.Exit(0)
	}
	r, _, _ := pDef.Call(h, m, wp, lp)
	return r
}

// odak: son oynanan seçenek seçili gelir
func odak() {
	b, _ := os.ReadFile(filepath.Join(secKlasor, "son-secim.txt"))
	s := 0
	for i, k := range cekirdek.Kipler {
		if k.Klasor == strings.TrimSpace(string(b)) {
			s = i
		}
	}
	u32.NewProc("SetFocus").Call(secDugme[s])
}

func secim(h string) {
	secKlasor = h
	ek := hazirla(secYordam, 460, 400)
	ek("STATIC", "Maymun Adası 3", 0, 0, 24, 16, 412, 36, fB)
	ek("STATIC", "Nasıl oynamak istersin?", 0, 0, 24, 54, 412, 22, fN)
	for i, k := range cekirdek.Kipler {
		secDugme = append(secDugme, ek("BUTTON", k.Dugme, 0x10000, 0, 24, 86+i*48, 412, 40, fN))
	}
	ek("STATIC", "Kayıtlı oyunların hepsinde ortaktır. Oyundan çıkınca bu pencere geri gelir: kaydet, çık, başka seçenek seç, kaydını yükle.", 0, 0, 24, 288, 412, 40, fK)
	ek("STATIC", "Altyazıyı oyundan çıkmadan da değiştirebilirsin: Ctrl+T (birkaç kez basınca seçenekler sırayla gelir).", 0, 0, 24, 336, 412, 40, fK)
	u32.NewProc("ShowWindow").Call(pana, 5)
	odak()
	dongu()
}
