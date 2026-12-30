# Kaynak kod

`Kur.exe` ile yama paketini hazırlayan aracın kaynak kodu. [Go](https://go.dev) ile yazıldı, başka kitaplık gerekmez.

| Klasör | Ne işe yarar? |
|---|---|
| `cekirdek` | Fark hesaplama, yamayı uygulama, kurma ve kaldırma |
| `kur` | Windows kurulum penceresi ve oyun seçim penceresi |
| `yap` | Özgün ve Türkçe oyun klasörlerinden yama paketi hazırlar |

## Derleme

Windows'ta, bu klasörde:

```
go build -trimpath -ldflags "-s -w -H windowsgui" -o Kur.exe ./kur
```

`Kur.exe`, yanında `maymun-adasi-3-turkce.dat` dosyası ister. Bu dosya Releases bölümündeki zip paketinin içindedir.

## Yama paketi hazırlama

```
go run ./yap OZGUN_OYUN_KLASORU TURKCE_OYUN_KLASORU maymun-adasi-3-turkce.dat 1.0
```

Oyun dosyalarını bu depoya ekleme.
