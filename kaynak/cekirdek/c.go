// Package cekirdek: fark dosyası üretir ve uygular. Fark dosyasında özgün oyun verisi yoktur; değişmeyen her bölüm
// kullanıcının kendi oyun dosyasından kopyalanır.
package cekirdek

import (
	"bufio"
	"bytes"
	"compress/flate"
	"crypto/md5"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

const Imza = "MA3TR1\n"

type Dosya struct {
	Ad      string `json:"ad"`   // RESOURCE/VOXDISK1.BUN
	Grup    string `json:"grup"` // ses | yazi
	EskiMD5 string `json:"eski"`
	EskiBoy int64  `json:"eskiBoy"`
	YeniMD5 string `json:"yeni"`
	YeniBoy int64  `json:"yeniBoy"`
	Yer     int64  `json:"yer"` // veri bölümünde başlangıç
	Boy     int64  `json:"boy"`
}
type Dizin struct {
	Surum    string  `json:"surum"`
	Dosyalar []Dosya `json:"dosyalar"`
}

const blok = 48

func ozet(b []byte) uint64 { // blok özeti (kayan polinom)
	var h uint64
	for _, c := range b {
		h = h*1099511628211 + uint64(c) + 1
	}
	return h
}

// Fark: yeni'yi eski'den kopyalar ve yeni veri olarak yazar
func Fark(eski, yeni []byte, w io.Writer) (kop, ver int64, err error) {
	ix := make(map[uint64]int32, len(eski)/blok)
	for i := 0; i+blok <= len(eski); i += blok {
		h := ozet(eski[i : i+blok])
		if _, ok := ix[h]; !ok {
			ix[h] = int32(i)
		}
	}
	var us uint64 = 1
	for i := 0; i < blok-1; i++ {
		us *= 1099511628211
	}
	var t [17]byte
	yaz := func(tur byte, a, b int64) error {
		t[0] = tur
		binary.LittleEndian.PutUint64(t[1:], uint64(a))
		binary.LittleEndian.PutUint64(t[9:], uint64(b))
		_, e := w.Write(t[:])
		return e
	}
	veri := func(a, b int) error {
		if a >= b {
			return nil
		}
		ver += int64(b - a)
		if e := yaz(2, 0, int64(b-a)); e != nil {
			return e
		}
		_, e := w.Write(yeni[a:b])
		return e
	}
	esles := func(s, d int) int {
		n := 0
		for s+n < len(eski) && d+n < len(yeni) && eski[s+n] == yeni[d+n] {
			n++
		}
		return n
	}
	i, bas, kay := 0, 0, 0
	var h uint64
	taze := false
	for i < len(yeni) {
		s := -1
		if kay+(i-bas) < len(eski) && i+blok <= len(yeni) && kay+(i-bas)+blok <= len(eski) && bytes.Equal(eski[kay+(i-bas):kay+(i-bas)+blok], yeni[i:i+blok]) {
			s = kay + (i - bas)
		} else if i+blok <= len(yeni) {
			if !taze {
				h = ozet(yeni[i : i+blok])
				taze = true
			}
			if p, ok := ix[h]; ok && bytes.Equal(eski[p:int(p)+blok], yeni[i:i+blok]) {
				s = int(p)
			}
		}
		if s < 0 {
			if taze && i+blok < len(yeni) {
				h = (h-us*(uint64(yeni[i])+1))*1099511628211 + uint64(yeni[i+blok]) + 1
			} else {
				taze = false
			}
			i++
			continue
		}
		for s > 0 && i > bas && eski[s-1] == yeni[i-1] {
			s--
			i--
		}
		n := esles(s, i)
		if err = veri(bas, i); err != nil {
			return
		}
		if err = yaz(1, int64(s), int64(n)); err != nil {
			return
		}
		kop += int64(n)
		i += n
		bas, kay, taze = i, s+n, false
	}
	if err = veri(bas, len(yeni)); err != nil {
		return
	}
	err = yaz(0, 0, 0)
	return
}

type sayan struct {
	w io.Writer
	n int64
}

func (s *sayan) Write(b []byte) (int, error) { n, e := s.w.Write(b); s.n += int64(n); return n, e }

func Paketle(eskiK, yeniK, cikti, surum string, adlar [][2]string) error {
	f, err := os.Create(cikti + ".veri")
	if err != nil {
		return err
	}
	defer os.Remove(cikti + ".veri")
	d := Dizin{Surum: surum}
	sw := &sayan{w: f}
	for _, a := range adlar {
		e, err := os.ReadFile(filepath.Join(eskiK, a[0]))
		if err != nil {
			return err
		}
		y, err := os.ReadFile(filepath.Join(yeniK, a[0]))
		if err != nil {
			return err
		}
		if bytes.Equal(e, y) {
			fmt.Println(a[0], "aynı, atlandı")
			continue
		}
		bas := sw.n
		z, _ := flate.NewWriter(sw, 6)
		bw := bufio.NewWriterSize(z, 1<<20)
		k, v, err := Fark(e, y, bw)
		if err != nil {
			return err
		}
		bw.Flush()
		z.Close()
		em, ym := md5.Sum(e), md5.Sum(y)
		d.Dosyalar = append(d.Dosyalar, Dosya{a[0], a[1], hex.EncodeToString(em[:]), int64(len(e)), hex.EncodeToString(ym[:]), int64(len(y)), bas, sw.n - bas})
		fmt.Printf("%-26s kopya %5.1f MB, yeni %5.1f MB, pakette %5.1f MB\n", a[0], float64(k)/1e6, float64(v)/1e6, float64(sw.n-bas)/1e6)
	}
	f.Close()
	j, _ := json.Marshal(d)
	o, err := os.Create(cikti)
	if err != nil {
		return err
	}
	defer o.Close()
	o.WriteString(Imza)
	binary.Write(o, binary.LittleEndian, uint32(len(j)))
	o.Write(j)
	g, _ := os.Open(cikti + ".veri")
	defer g.Close()
	_, err = io.Copy(o, g)
	return err
}

func Ac(yol string) (*os.File, Dizin, int64, error) {
	var d Dizin
	f, err := os.Open(yol)
	if err != nil {
		return nil, d, 0, err
	}
	b := make([]byte, len(Imza)+4)
	if _, err = io.ReadFull(f, b); err != nil || string(b[:len(Imza)]) != Imza {
		f.Close()
		return nil, d, 0, errors.New("yama dosyası bozuk ya da eksik inmiş")
	}
	n := binary.LittleEndian.Uint32(b[len(Imza):])
	if n > 1<<24 {
		f.Close()
		return nil, d, 0, errors.New("yama dosyası bozuk")
	}
	j := make([]byte, n)
	if _, err = io.ReadFull(f, j); err == nil {
		err = json.Unmarshal(j, &d)
	}
	return f, d, int64(len(b)) + int64(n), err
}

func MD5(yol string, il func(int64)) (string, error) {
	f, err := os.Open(yol)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := md5.New()
	b := make([]byte, 1<<20)
	for {
		n, e := f.Read(b)
		h.Write(b[:n])
		if il != nil {
			il(int64(n))
		}
		if e == io.EOF {
			return hex.EncodeToString(h.Sum(nil)), nil
		}
		if e != nil {
			return "", e
		}
	}
}

// Uygula: eski dosyadan yenisini üretir; sonuç doğrulanmadan yerine konmaz
func Uygula(p *os.File, veri int64, d Dosya, eski, yeni string, il func(int64)) error {
	e, err := os.Open(eski)
	if err != nil {
		return err
	}
	defer e.Close()
	r := bufio.NewReaderSize(flate.NewReader(io.NewSectionReader(p, veri+d.Yer, d.Boy)), 1<<20)
	gec := yeni + ".yarim"
	o, err := os.Create(gec)
	if err != nil {
		return err
	}
	tamam := false
	defer func() {
		if !tamam {
			o.Close()
			os.Remove(gec)
		}
	}()
	h := md5.New()
	bw := bufio.NewWriterSize(o, 1<<20)
	w := io.MultiWriter(bw, h)
	var t [17]byte
	buf := make([]byte, 1<<18)
	for {
		if _, err = io.ReadFull(r, t[:]); err != nil {
			return errors.New("yama dosyası bozuk")
		}
		a, n := int64(binary.LittleEndian.Uint64(t[1:])), int64(binary.LittleEndian.Uint64(t[9:]))
		var k io.Reader
		switch t[0] {
		case 0:
			if err = bw.Flush(); err != nil {
				return err
			}
			if hex.EncodeToString(h.Sum(nil)) != d.YeniMD5 {
				return errors.New(d.Ad + " doğrulanamadı")
			}
			if err = o.Close(); err != nil {
				return err
			}
			os.Remove(yeni)
			tamam = true
			return os.Rename(gec, yeni)
		case 1:
			k = io.NewSectionReader(e, a, n)
		case 2:
			k = io.LimitReader(r, n)
		default:
			return errors.New("yama dosyası bozuk")
		}
		m, err := io.CopyBuffer(struct{ io.Writer }{w}, k, buf)
		if err != nil {
			return err
		}
		if m != n {
			return errors.New("yama dosyası bozuk")
		}
		if il != nil {
			il(n)
		}
	}
}
