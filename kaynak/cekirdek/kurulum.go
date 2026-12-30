package cekirdek

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

const Isaret = "maymun-adasi-tr.json" // hedef klasörün bize ait olduğunu gösterir

// Kip: ses ve yazı ayrı ayrı Türkçe ya da İngilizce olabilir
type Kip struct {
	Klasor, Ad, Bat, Dil string
	Ses, Yazi            bool
	Yol                  string // dosya klasörü (boşsa Klasor)
	Altyazisiz           bool
	Dugme                string
}

func (k Kip) yol() string {
	if k.Yol != "" {
		return k.Yol
	}
	return k.Klasor
}

var Kipler = []Kip{
	{"turkce", "Maymun Adası 3 (Türkçe)", "OYNA - Turkce ses, Turkce altyazi.bat", "tr", true, true, "", false, "Türkçe ses, Türkçe altyazı"},
	{"ses-en", "Maymun Adası 3 (İngilizce ses, Türkçe altyazı)", "OYNA - Ingilizce ses, Turkce altyazi.bat", "tr", false, true, "", false, "İngilizce ses, Türkçe altyazı"},
	{"yazi-en", "Maymun Adası 3 (Türkçe ses, İngilizce altyazı)", "OYNA - Turkce ses, Ingilizce altyazi.bat", "en", true, false, "", false, "Türkçe ses, İngilizce altyazı"},
	{"altyazisiz", "Maymun Adası 3 (Türkçe ses, altyazısız)", "OYNA - Turkce ses, altyazisiz.bat", "tr", true, true, "turkce", true, "Türkçe ses, altyazısız"},
}

var Gerekli = func() []string {
	a := []string{"COMI.LA0", "COMI.LA1", "COMI.LA2"}
	for _, s := range strings.Fields("BBSAN.SAN CURSERNG.SAN FG010GP.SAN FINALE.SAN KIS030.SAN LAVARIDE.SAN LIFTCRSE.SAN MORESLAW.SAN NEWBOOTS.SAN OPENING.SAN SB010.SAN SB020.SAN SINKSHP.SAN WRECKSAN.SAN ZAP010.SAN FONT0.NUT FONT1.NUT FONT2.NUT FONT3.NUT FONT4.NUT LANGUAGE.TAB MUSDISK1.BUN MUSDISK2.BUN VOXDISK1.BUN VOXDISK2.BUN") {
		a = append(a, "RESOURCE/"+s)
	}
	return a
}()

// Bul: dosyayı büyük-küçük harfe bakmadan bulur
func Bul(kok, ad string) string {
	y := kok
	for _, p := range strings.Split(ad, "/") {
		q := filepath.Join(y, p)
		if _, e := os.Stat(q); e != nil {
			l, _ := os.ReadDir(y)
			ok := false
			for _, d := range l {
				if strings.EqualFold(d.Name(), p) {
					q, ok = filepath.Join(y, d.Name()), true
				}
			}
			if !ok {
				return ""
			}
		}
		y = q
	}
	return y
}

func OyunMu(k string) bool {
	return k != "" && Bul(k, "COMI.LA0") != "" && Bul(k, "RESOURCE/VOXDISK1.BUN") != ""
}

func kopya(a, b string, il func(int64)) error {
	r, e := os.Open(a)
	if e != nil {
		return e
	}
	defer r.Close()
	w, e := os.Create(b)
	if e != nil {
		return e
	}
	buf := make([]byte, 1<<20)
	for {
		n, er := r.Read(buf)
		if n > 0 {
			if _, e = w.Write(buf[:n]); e != nil {
				w.Close()
				os.Remove(b)
				return e
			}
			if il != nil {
				il(int64(n))
			}
		}
		if er == io.EOF {
			return w.Close()
		}
		if er != nil {
			w.Close()
			os.Remove(b)
			return er
		}
	}
}

// bagla: aynı diskte yer kaplamayan bağ kurar, olmazsa kopyalar
func bagla(a, b string) error {
	os.Remove(b)
	if os.Link(a, b) == nil {
		return nil
	}
	return kopya(a, b, nil)
}

// OyunAdi: ScummVM kayıtlı oyunları bu adla saklar; bütün biçimler aynı adı kullanır ki kayıtlar ortak olsun
const OyunAdi = "maymun3"

func iniYaz(h string) error {
	y := filepath.Join(h, "oyun.ini")
	if b, e := os.ReadFile(y); e == nil && strings.Contains(string(b), "["+OyunAdi+"]") {
		return nil // oyuncunun ayarları kalsın
	}
	s := "[scummvm]\r\nfullscreen=true\r\nupdates_check=0\r\nversioninfo=2.0.0\r\n"
	s += fmt.Sprintf("\r\n[%s]\r\ndescription=Maymun Adasi 3\r\ngameid=comi\r\nplatform=windows\r\nsavepath=Kayitlar\r\nobject_labels=true\r\n", OyunAdi)
	if e := os.WriteFile(y, []byte(s), 0644); e != nil {
		return e
	}
	return BicimAyarla(h, Kipler[0])
}

// KayitTasi: eski sürümde her biçim için ayrı duran kayıtları ortak ada taşır. Hiçbir kaydın üstüne yazmaz.
func KayitTasi(h string) error {
	k := filepath.Join(h, "Kayitlar")
	l, _ := os.ReadDir(k)
	type kayit struct {
		ad  string
		yer int
		t   int64
	}
	var A []kayit
	dolu := map[int]bool{}
	for _, d := range l {
		a := strings.ToLower(d.Name())
		n := strings.LastIndex(a, ".s")
		if n < 0 || len(a) != n+4 {
			continue
		}
		yer, e := strconv.Atoi(a[n+2:])
		if e != nil {
			continue
		}
		if a[:n] == OyunAdi {
			dolu[yer] = true
			continue
		}
		for _, p := range Kipler {
			if a[:n] == p.Klasor {
				if i, e := d.Info(); e == nil {
					A = append(A, kayit{d.Name(), yer, i.ModTime().UnixNano()})
				}
			}
		}
	}
	sort.Slice(A, func(i, j int) bool { return A[i].t > A[j].t }) // en yeni kendi yerini korur
	for _, x := range A {
		y := x.yer
		for i := 1; dolu[y]; i++ {
			y = i
		}
		if y > 99 {
			break
		}
		if e := os.Rename(filepath.Join(k, x.ad), filepath.Join(k, fmt.Sprintf("%s.s%02d", OyunAdi, y))); e != nil {
			return e
		}
		dolu[y] = true
	}
	return nil
}

// Kur: özgün oyuna dokunmadan hedef klasöre Türkçe kurulum yapar. il(yüzde, yazı)
func Kur(paket, oyun, h, scumm string, il func(int, string)) error {
	p, d, veri, e := Ac(paket)
	if e != nil {
		return e
	}
	defer p.Close()
	a, _ := filepath.Abs(oyun)
	b, _ := filepath.Abs(h)
	if strings.EqualFold(a, b) || strings.HasPrefix(strings.ToLower(b)+string(os.PathSeparator), strings.ToLower(a)+string(os.PathSeparator)) {
		return errors.New("Türkçe sürüm, oyunun kendi klasörünün içine kurulamaz. Başka bir klasör seç.")
	}
	if l, e := os.ReadDir(h); e == nil && len(l) > 0 {
		if _, e := os.Stat(filepath.Join(h, Isaret)); e != nil {
			return errors.New("Seçtiğin kurulum klasörü boş değil. Boş ya da yeni bir klasör seç.")
		}
	}
	yama := map[string]Dosya{}
	var top, yap int64
	for _, x := range d.Dosyalar {
		yama[x.Ad] = x
		top += x.EskiBoy + x.YeniBoy
	}
	art := func(ad string) func(int64) {
		son := -1
		return func(n int64) {
			yap += n
			if y := int(yap * 94 / top); y != son {
				son = y
				il(y, ad)
			}
		}
	}
	// 1. özgün dosyaları doğrula
	src := map[string]string{}
	for _, ad := range Gerekli {
		y := Bul(oyun, ad)
		if y == "" {
			return errors.New("Oyun klasöründe " + ad + " yok. Oyunu yeniden kurup dene.")
		}
		src[ad] = y
	}
	for _, x := range d.Dosyalar {
		st, e := os.Stat(src[x.Ad])
		if e != nil {
			return e
		}
		m := ""
		if st.Size() == x.EskiBoy {
			if m, e = MD5(src[x.Ad], art("Oyun dosyaları denetleniyor: "+filepath.Base(x.Ad))); e != nil {
				return e
			}
		}
		if m != x.EskiMD5 {
			return errors.New(x.Ad + " beklenen sürüm değil.\n\nBu yama GOG ve Steam'deki İngilizce sürüm içindir ve oyunun değiştirilmemiş olması gerekir. Oyununa dokunulmadı.")
		}
	}
	// 2. hedefi hazırla
	yk := filepath.Join(h, "dosyalar")
	if e = os.MkdirAll(filepath.Join(yk, "RESOURCE"), 0755); e != nil {
		return e
	}
	j, _ := json.Marshal(map[string]string{"surum": d.Surum, "oyun": a})
	if e = os.WriteFile(filepath.Join(h, Isaret), j, 0644); e != nil {
		return e
	}
	os.MkdirAll(filepath.Join(h, "Kayitlar"), 0755)
	for _, x := range d.Dosyalar {
		hd := filepath.Join(yk, filepath.FromSlash(x.Ad))
		yz := "Türkçe dosyalar hazırlanıyor: " + filepath.Base(x.Ad)
		if st, e := os.Stat(hd); e == nil && st.Size() == x.YeniBoy {
			if m, _ := MD5(hd, nil); m == x.YeniMD5 {
				art(yz)(x.YeniBoy)
				continue
			}
		}
		if e = Uygula(p, veri, x, src[x.Ad], hd, art(yz)); e != nil {
			return e
		}
	}
	// 3. oynama biçimleri
	il(95, "Oynama seçenekleri kuruluyor")
	oz := filepath.Join(h, "ozgun")
	for _, k := range Kipler {
		if k.yol() != k.Klasor {
			continue // dosyaları başka biçimle ortak
		}
		os.MkdirAll(filepath.Join(h, k.Klasor, "RESOURCE"), 0755)
		for _, ad := range Gerekli {
			dst := filepath.Join(h, k.Klasor, filepath.FromSlash(ad))
			x, var1 := yama[ad]
			if var1 && (x.Grup == "ses" && k.Ses || x.Grup == "yazi" && k.Yazi) {
				if e = bagla(filepath.Join(yk, filepath.FromSlash(ad)), dst); e != nil {
					return e
				}
				continue
			}
			os.Remove(dst)
			if os.Link(src[ad], dst) == nil {
				continue
			}
			// başka disk: bir kez kopyala, sonra bağla
			c := filepath.Join(oz, filepath.FromSlash(ad))
			if st, e := os.Stat(c); e != nil || st.Size() == 0 {
				os.MkdirAll(filepath.Dir(c), 0755)
				il(96, "Oyun dosyaları kopyalanıyor: "+filepath.Base(ad))
				if e = kopya(src[ad], c, nil); e != nil {
					return e
				}
			}
			if e = bagla(c, dst); e != nil {
				return e
			}
		}
	}
	// 4. ScummVM
	if k := Bul(oyun, "scummvm"); k != "" && Bul(k, "scummvm.exe") != "" {
		os.MkdirAll(filepath.Join(h, "scummvm"), 0755)
		l, _ := os.ReadDir(k)
		for _, f := range l {
			if f.Type().IsRegular() && (strings.HasSuffix(strings.ToLower(f.Name()), ".exe") || strings.HasSuffix(strings.ToLower(f.Name()), ".dll")) {
				if e = kopya(filepath.Join(k, f.Name()), filepath.Join(h, "scummvm", f.Name()), nil); e != nil {
					return e
				}
			}
		}
	} else if scumm == "" {
		return errors.New("ScummVM bulunamadı. scummvm.org adresinden ScummVM'i kurup yeniden dene.")
	}
	if e = iniYaz(h); e != nil {
		return e
	}
	for _, k := range Kipler { // önceki sürümün başlatma dosyaları
		os.Remove(filepath.Join(h, k.Bat))
	}
	if e = KayitTasi(h); e != nil {
		return e
	}
	il(100, "Bitti")
	return nil
}

// Kaldir: yalnızca kurulumun koyduklarını siler; kayıtlı oyunlar kalır
func Kaldir(h string) error {
	if _, e := os.Stat(filepath.Join(h, Isaret)); e != nil {
		return errors.New("Bu klasörde Türkçe kurulum yok.")
	}
	A := []string{"son-secim.txt", "dosyalar", "ozgun", "scummvm", "oyun.ini"}
	for _, k := range Kipler {
		A = append(A, k.Klasor, k.Bat)
	}
	for _, a := range A {
		if e := os.RemoveAll(filepath.Join(h, a)); e != nil {
			return errors.New("Silinemeyen dosya var. Oyun açıksa kapatıp yeniden dene.\n" + e.Error())
		}
	}
	os.Remove(filepath.Join(h, Isaret))
	os.Remove(filepath.Join(h, "Kayitlar")) // boşsa
	os.Remove(h)
	return nil
}

// BicimAyarla: seçilen ses ve yazıyı ayar dosyasına işler, oyuncunun öbür ayarlarına dokunmaz
func BicimAyarla(h string, k Kip) error {
	y := filepath.Join(h, "oyun.ini")
	b, e := os.ReadFile(y)
	if e != nil {
		return e
	}
	var c []string
	icinde, bulundu := false, false
	for _, l := range strings.Split(strings.ReplaceAll(strings.TrimRight(string(b), "\r\n"), "\r\n", "\n"), "\n") {
		t := strings.TrimSpace(l)
		if strings.HasPrefix(t, "[") {
			icinde = t == "["+OyunAdi+"]"
			c = append(c, l)
			if icinde {
				bulundu = true
				c = append(c, "path="+k.yol(), "language="+k.Dil, fmt.Sprintf("subtitles=%t", !k.Altyazisiz), "speech_mute=false")
			}
			continue
		}
		if icinde {
			atla := false
			for _, a := range []string{"path=", "language=", "subtitles=", "speech_mute="} {
				atla = atla || strings.HasPrefix(t, a)
			}
			if atla {
				continue
			}
		}
		c = append(c, l)
	}
	if !bulundu {
		return errors.New("oyun.ini bozuk. Kurulumu yeniden çalıştır.")
	}
	return os.WriteFile(y, []byte(strings.Join(c, "\r\n")+"\r\n"), 0644)
}
