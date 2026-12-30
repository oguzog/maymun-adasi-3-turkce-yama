package main

import (
	"errors"
	"fmt"
	"maymunadasi/cekirdek"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"unsafe"
)

const paketAdi = "maymun-adasi-3-turkce.dat"
const baslik = "Maymun Adası 3 Türkçe"

var (
	u32, g32                        = syscall.NewLazyDLL("user32.dll"), syscall.NewLazyDLL("gdi32.dll")
	s32, k32                        = syscall.NewLazyDLL("shell32.dll"), syscall.NewLazyDLL("kernel32.dll")
	ole, cc                         = syscall.NewLazyDLL("ole32.dll"), syscall.NewLazyDLL("comctl32.dll")
	pCreate, pDef                   = u32.NewProc("CreateWindowExW"), u32.NewProc("DefWindowProcW")
	pSend, pPost                    = u32.NewProc("SendMessageW"), u32.NewProc("PostMessageW")
	pMsg, pEnable                   = u32.NewProc("MessageBoxW"), u32.NewProc("EnableWindow")
	pSetT, pGetT                    = u32.NewProc("SetWindowTextW"), u32.NewProc("GetWindowTextW")
	pana, eOyun, eHedef, bKur, bKal uintptr
	bG1, bG2, cKis, ilerleme, durum uintptr
	fN, fB, fK, fircaB              uintptr
	olcek                           = 96
	calisiyor                       bool
	sonYuzde                        int
	sonYazi, sonHata                string
	bittiMi, kaldirMi               bool
)

// Windows'a verilen yazılar bellekte tutulur, çöp toplayıcı kullanım sırasında silmesin
var (
	tut  []*uint16
	kilt sync.Mutex
)

func w(s string) uintptr {
	p, _ := syscall.UTF16PtrFromString(strings.ReplaceAll(s, "\x00", ""))
	kilt.Lock()
	tut = append(tut, p)
	kilt.Unlock()
	return uintptr(unsafe.Pointer(p))
}
func o(n int) uintptr { return uintptr(n * olcek / 96) }
func metin(h uintptr) string {
	b := make([]uint16, 1024)
	pGetT.Call(h, uintptr(unsafe.Pointer(&b[0])), 1024)
	return strings.TrimSpace(syscall.UTF16ToString(b))
}
func yaz(h uintptr, s string) { pSetT.Call(h, w(s)) }
func kutu(s string, f uintptr) uintptr {
	r, _, _ := pMsg.Call(pana, w(s), w(baslik), f)
	return r
}
func ogren(anahtar syscall.Handle, yol, ad string) string {
	var h syscall.Handle
	for _, e := range []uint32{0x20019 | 0x200, 0x20019 | 0x100} {
		if syscall.RegOpenKeyEx(anahtar, syscall.StringToUTF16Ptr(yol), 0, e, &h) == nil {
			b := make([]uint16, 1024)
			n, t := uint32(2048), uint32(0)
			er := syscall.RegQueryValueEx(h, syscall.StringToUTF16Ptr(ad), nil, &t, (*byte)(unsafe.Pointer(&b[0])), &n)
			syscall.RegCloseKey(h)
			if er == nil {
				return syscall.UTF16ToString(b)
			}
		}
	}
	return ""
}

func oyunuBul() string {
	A := []string{ogren(syscall.HKEY_LOCAL_MACHINE, `SOFTWARE\GOG.com\Games\1528148981`, "path")}
	for _, d := range []string{"C", "D", "E", "F"} {
		for _, k := range []string{`GOG Games`, `Program Files (x86)\GOG Galaxy\Games`, `Program Files\GOG Galaxy\Games`, `Games`, `Program Files (x86)\Steam\steamapps\common`, `SteamLibrary\steamapps\common`} {
			for _, a := range []string{"The Curse of Monkey Island", "Curse of Monkey Island", "Monkey Island 3"} {
				A = append(A, d+`:\`+k+`\`+a)
			}
		}
	}
	for _, a := range A {
		if cekirdek.OyunMu(a) {
			return a
		}
	}
	return ""
}
func hedefOner(oyun string) string {
	if oyun != "" {
		u := filepath.Dir(oyun)
		t := filepath.Join(u, "~yaz")
		if os.WriteFile(t, nil, 0644) == nil {
			os.Remove(t)
			return filepath.Join(u, "Maymun Adasi 3 Turkce")
		}
	}
	return filepath.Join(os.Getenv("LOCALAPPDATA"), "Maymun Adasi 3 Turkce")
}
func scummBul() string {
	for _, e := range []string{"ProgramFiles", "ProgramFiles(x86)", "ProgramW6432"} {
		y := filepath.Join(os.Getenv(e), "ScummVM", "scummvm.exe")
		if _, er := os.Stat(y); er == nil {
			return y
		}
	}
	return ""
}

func klasorSec(yazi string) string {
	type bi struct {
		h, kok, ad, bas uintptr
		f               uint32
		fn, lp          uintptr
		im              int32
	}
	b := make([]uint16, 300)
	x := bi{h: pana, ad: uintptr(unsafe.Pointer(&b[0])), bas: w(yazi), f: 0x51}
	p, _, _ := s32.NewProc("SHBrowseForFolderW").Call(uintptr(unsafe.Pointer(&x)))
	if p == 0 {
		return ""
	}
	q := make([]uint16, 1024)
	s32.NewProc("SHGetPathFromIDListW").Call(p, uintptr(unsafe.Pointer(&q[0])))
	ole.NewProc("CoTaskMemFree").Call(p)
	runtime.KeepAlive(b)
	return syscall.UTF16ToString(q)
}

// kısayollar: PowerShell ile masaüstüne ve Başlat menüsüne
func kisayol(h string, kur bool) {
	t := func(s string) string { return "'" + strings.ReplaceAll(s, "'", "''") + "'" }
	exe := filepath.Join(h, secimAdi)
	s := "$k=@([Environment]::GetFolderPath('Desktop'),[Environment]::GetFolderPath('Programs'));"
	for i, k := range cekirdek.Kipler {
		for d := 0; d < 2; d++ {
			y := fmt.Sprintf("(Join-Path $k[%d] %s)", d, t(k.Ad+".lnk"))
			if kur && i == 0 { // tek kısayol: seçim penceresi
				s += fmt.Sprintf("$l=(New-Object -ComObject WScript.Shell).CreateShortcut(%s);$l.TargetPath=%s;$l.Arguments='';$l.WorkingDirectory=%s;$l.IconLocation=%s;$l.Save();", y, t(exe), t(h), t(exe+",0"))
			} else { // önceki sürümün kısayolları da temizlenir
				s += "Remove-Item -LiteralPath " + y + " -ErrorAction SilentlyContinue;"
			}
		}
	}
	c := exec.Command("powershell", "-NoProfile", "-ExecutionPolicy", "Bypass", "-Command", s)
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	c.Run()
}

func paket() string {
	e, _ := os.Executable()
	return filepath.Join(filepath.Dir(e), paketAdi)
}
func bosYer(h string) int64 {
	for {
		if _, e := os.Stat(h); e == nil {
			break
		}
		u := filepath.Dir(h)
		if u == h {
			return 1 << 60
		}
		h = u
	}
	var n int64
	r, _, _ := k32.NewProc("GetDiskFreeSpaceExW").Call(w(h), uintptr(unsafe.Pointer(&n)), 0, 0)
	if r == 0 {
		return 1 << 60
	}
	return n
}
func ac(b bool) {
	v := uintptr(0)
	if b {
		v = 1
	}
	for _, h := range []uintptr{eOyun, eHedef, bKur, bG1, bG2, cKis} {
		pEnable.Call(h, v)
	}
	kaldirDurum(b)
}
func kaldirDurum(b bool) {
	v := uintptr(0)
	if _, e := os.Stat(filepath.Join(metin(eHedef), cekirdek.Isaret)); e == nil && b {
		v = 1
	}
	pEnable.Call(bKal, v)
}
func baslat() {
	oy, h := metin(eOyun), metin(eHedef)
	if !cekirdek.OyunMu(oy) {
		kutu("Bu klasörde oyun bulunamadı.\n\nİçinde COMI.LA0 dosyası olan klasörü seç.", 0x30)
		return
	}
	if h == "" || !filepath.IsAbs(h) {
		kutu("Türkçe sürümün kurulacağı klasörü seç.", 0x30)
		return
	}
	if _, e := os.Stat(paket()); e != nil {
		kutu(paketAdi+" bulunamadı.\n\nİndirdiğin zip dosyasının tamamını bir klasöre çıkar, sonra kurulumu oradan çalıştır.", 0x30)
		return
	}
	if y := bosYer(h); y < 2200<<20 {
		if _, e := os.Stat(filepath.Join(h, cekirdek.Isaret)); e != nil {
			kutu(fmt.Sprintf("Diskte yeterli boş yer yok. En az 2,2 GB gerekiyor, %d MB var.", y>>20), 0x30)
			return
		}
	}
	calisiyor, kaldirMi = true, false
	ac(false)
	kis, _, _ := pSend.Call(cKis, 0xF0, 0, 0)
	go func() {
		e := cekirdek.Kur(paket(), oy, h, scummBul(), func(y int, s string) { sonYuzde, sonYazi = y, s; pPost.Call(pana, 0x8001, 0, 0) })
		if e == nil {
			e = secimKoy(h)
		}
		if e == nil && kis == 1 {
			kisayol(h, true)
		}
		bitir(e)
	}()
}
func bitir(e error) {
	sonHata = ""
	if e != nil {
		sonHata = e.Error()
	}
	pPost.Call(pana, 0x8002, 0, 0)
}
func kaldir() {
	h := metin(eHedef)
	if kutu("Türkçe sürüm silinsin mi?\n\nÖzgün oyunun ve kayıtlı oyunların silinmez.", 0x24) != 6 {
		return
	}
	calisiyor, kaldirMi = true, true
	ac(false)
	yaz(durum, "Kaldırılıyor")
	go func() {
		e := os.RemoveAll(filepath.Join(h, secimAdi))
		if e != nil {
			e = errors.New("Oyun seçim penceresi açık. Kapatıp yeniden dene.")
		} else {
			e = cekirdek.Kaldir(h)
		}
		if e == nil {
			kisayol(h, false)
		}
		bitir(e)
	}()
}

func yordam(h, m, wp, lp uintptr) uintptr {
	switch m {
	case 0x111:
		if wp>>16 == 0x300 && lp == eHedef && !calisiyor && bKal != 0 {
			kaldirDurum(true)
		}
		if wp>>16 == 0 && lp != 0 {
			switch lp {
			case bG1:
				if s := klasorSec("The Curse of Monkey Island oyununun kurulu olduğu klasörü seç"); s != "" {
					yaz(eOyun, s)
					if !cekirdek.OyunMu(s) {
						kutu("Bu klasörde oyun bulunamadı.\n\nİçinde COMI.LA0 dosyası olan klasörü seç.", 0x30)
					}
				}
			case bG2:
				if s := klasorSec("Türkçe sürüm bu klasörün içine kurulacak"); s != "" {
					if _, e := os.Stat(filepath.Join(s, cekirdek.Isaret)); e != nil {
						s = filepath.Join(s, "Maymun Adasi 3 Turkce")
					}
					yaz(eHedef, s)
				}
			case bKur:
				baslat()
			case bKal:
				kaldir()
			}
		}
		return 0
	case 0x8001:
		pSend.Call(ilerleme, 0x402, uintptr(sonYuzde), 0)
		yaz(durum, sonYazi)
		return 0
	case 0x8002:
		calisiyor = false
		ac(true)
		if sonHata != "" {
			pSend.Call(ilerleme, 0x402, 0, 0)
			yaz(durum, "Kurulum yapılmadı.")
			kutu(sonHata, 0x10)
		} else if kaldirMi {
			pSend.Call(ilerleme, 0x402, 0, 0)
			yaz(durum, "Kaldırıldı. Özgün oyunun olduğu gibi duruyor.")
		} else {
			pSend.Call(ilerleme, 0x402, 100, 0)
			yaz(durum, "Hazır! Oyunu masaüstündeki Maymun Adası 3 kısayolundan aç.")
			if kutu("Kurulum bitti. Oyunu şimdi açmak ister misin?", 0x44) == 6 {
				c := exec.Command(filepath.Join(metin(eHedef), secimAdi))
				c.Dir = metin(eHedef)
				c.Start()
			}
		}
		return 0
	case 0x138: // statik yazı zemini
		g32.NewProc("SetBkMode").Call(wp, 1)
		return fircaB
	case 0x10:
		if calisiyor && kutu("Kurulum sürüyor. Yine de kapatılsın mı?", 0x134) != 6 {
			return 0
		}
		os.Exit(0)
	}
	r, _, _ := pDef.Call(h, m, wp, lp)
	return r
}

func main() {
	if len(os.Args) == 4 && os.Args[1] == "-sessiz" {
		e := cekirdek.Kur(paket(), os.Args[2], os.Args[3], scummBul(), func(int, string) {})
		if e == nil {
			e = secimKoy(os.Args[3])
		}
		s := "tamam"
		if e != nil {
			s = e.Error()
		}
		os.WriteFile(filepath.Join(filepath.Dir(paket()), "sonuc.txt"), []byte(s), 0644)
		return
	}
	if kurulu() != "" {
		secim(kurulu())
		return
	}
	ek := hazirla(yordam, 620, 408)
	ek("STATIC", "Maymun Adası 3: Maymun Adası'nın Laneti", 0, 0, 24, 18, 572, 36, fB)
	ek("STATIC", "Türkçe seslendirme ve altyazı. Oyununun ayrı bir Türkçe sürümünü kurar, özgün oyununa dokunmaz. Önce oyunun kendisi bilgisayarında kurulu olmalı.", 0, 0, 24, 58, 572, 42, fN)
	ek("STATIC", "Oyunun kurulu olduğu klasör", 0, 0, 24, 112, 400, 20, fN)
	oy := oyunuBul()
	eOyun = ek("EDIT", oy, 0x10080, 0x200, 24, 134, 468, 26, fN)
	bG1 = ek("BUTTON", "Gözat", 0x10000, 0, 502, 133, 94, 28, fN)
	ek("STATIC", "Türkçe sürümün kurulacağı klasör", 0, 0, 24, 172, 400, 20, fN)
	eHedef = ek("EDIT", hedefOner(oy), 0x10080, 0x200, 24, 194, 468, 26, fN)
	bG2 = ek("BUTTON", "Gözat", 0x10000, 0, 502, 193, 94, 28, fN)
	cKis = ek("BUTTON", "Masaüstüne ve Başlat menüsüne kısayol koy", 0x10003, 0, 24, 230, 400, 24, fN)
	pSend.Call(cKis, 0xF1, 1, 0)
	ilerleme = ek("msctls_progress32", "", 0, 0, 24, 268, 572, 16, fN)
	d0 := "Oyun bulundu. Kurmaya hazır."
	if oy == "" {
		d0 = "Oyun kendiliğinden bulunamadı. Klasörünü Gözat ile göster."
	}
	durum = ek("STATIC", d0, 0x4000, 0, 24, 290, 572, 20, fN)
	bKur = ek("BUTTON", "Kur", 0x10001, 0, 24, 322, 140, 34, fN)
	bKal = ek("BUTTON", "Kaldır", 0x10000, 0, 174, 322, 110, 34, fN)
	ek("STATIC", "Ücretsiz ve resmî olmayan bir hayran çalışmasıdır. Oyun dosyası içermez.", 0, 0, 24, 374, 572, 20, fK)
	kaldirDurum(true)
	dongu()
}

// hazirla: pencereyi kurar, içine öge ekleyen işlevi verir
func hazirla(yor func(h, m, wp, lp uintptr) uintptr, gen, yuk int) func(tur, s string, st uintptr, ex uintptr, x, y, g, yk int, f uintptr) uintptr {
	runtime.LockOSThread()
	u32.NewProc("SetProcessDPIAware").Call()
	ole.NewProc("CoInitialize").Call(0)
	cc.NewProc("InitCommonControls").Call()
	dc, _, _ := u32.NewProc("GetDC").Call(0)
	if d, _, _ := g32.NewProc("GetDeviceCaps").Call(dc, 90); d > 0 {
		olcek = int(d)
	}
	u32.NewProc("ReleaseDC").Call(0, dc)
	font := func(px, kal int) uintptr {
		h, _, _ := g32.NewProc("CreateFontW").Call(uintptr(-int(o(px))), 0, 0, 0, uintptr(kal), 0, 0, 0, 1, 0, 0, 5, 0, w("Segoe UI"))
		return h
	}
	fN, fB, fK = font(15, 400), font(26, 600), font(13, 400)
	fircaB, _, _ = u32.NewProc("GetSysColorBrush").Call(5)
	ins, _, _ := k32.NewProc("GetModuleHandleW").Call(0)
	type sinif struct {
		boy, stil               uint32
		yor                     uintptr
		a, b                    int32
		ins, ikon, imlec, firca uintptr
		menu, ad, kucuk         uintptr
	}
	ikon, _, _ := u32.NewProc("LoadIconW").Call(ins, 1)
	imlec, _, _ := u32.NewProc("LoadCursorW").Call(0, 32512)
	sn := w("MaymunAdasiTR")
	c := sinif{yor: syscall.NewCallback(yor), ins: ins, ikon: ikon, imlec: imlec, firca: fircaB, ad: sn, kucuk: ikon}
	c.boy = uint32(unsafe.Sizeof(c))
	u32.NewProc("RegisterClassExW").Call(uintptr(unsafe.Pointer(&c)))
	const stil = 0x00CA0000
	r := [4]int32{0, 0, int32(o(gen)), int32(o(yuk))}
	u32.NewProc("AdjustWindowRect").Call(uintptr(unsafe.Pointer(&r)), stil, 0)
	W, H := uintptr(r[2]-r[0]), uintptr(r[3]-r[1])
	gm := u32.NewProc("GetSystemMetrics")
	sx, _, _ := gm.Call(0)
	sy, _, _ := gm.Call(1)
	pana, _, _ = pCreate.Call(0, sn, w(baslik), stil, (sx-W)/2, (sy-H)/2, W, H, 0, 0, ins, 0)
	return func(tur, s string, st uintptr, ex uintptr, x, y, g, yk int, f uintptr) uintptr {
		h, _, _ := pCreate.Call(ex, w(tur), w(s), 0x50000000|st, o(x), o(y), o(g), o(yk), pana, 0, ins, 0)
		pSend.Call(h, 0x30, f, 1)
		return h
	}
}

func dongu() {
	u32.NewProc("ShowWindow").Call(pana, 5)
	var ms [8]uintptr
	get, isd := u32.NewProc("GetMessageW"), u32.NewProc("IsDialogMessageW")
	for {
		r, _, _ := get.Call(uintptr(unsafe.Pointer(&ms[0])), 0, 0, 0)
		if int32(r) <= 0 {
			return
		}
		if q, _, _ := isd.Call(pana, uintptr(unsafe.Pointer(&ms[0]))); q == 0 {
			u32.NewProc("TranslateMessage").Call(uintptr(unsafe.Pointer(&ms[0])))
			u32.NewProc("DispatchMessageW").Call(uintptr(unsafe.Pointer(&ms[0])))
		}
	}
}
