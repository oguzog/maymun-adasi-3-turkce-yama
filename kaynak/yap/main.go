// yap ESKI_KLASOR YENI_KLASOR CIKTI SURUM
package main

import (
	"fmt"
	"maymunadasi/cekirdek"
	"os"
)

func main() {
	A := [][2]string{{"COMI.LA1", "yazi"}, {"COMI.LA2", "yazi"}, {"RESOURCE/LANGUAGE.TAB", "yazi"}}
	for i := 0; i < 5; i++ {
		A = append(A, [2]string{fmt.Sprintf("RESOURCE/FONT%d.NUT", i), "yazi"})
	}
	for _, s := range []string{"VOXDISK1.BUN", "VOXDISK2.BUN", "MUSDISK1.BUN", "MUSDISK2.BUN", "BBSAN.SAN", "CURSERNG.SAN", "FG010GP.SAN", "FINALE.SAN", "KIS030.SAN", "LAVARIDE.SAN", "LIFTCRSE.SAN", "MORESLAW.SAN", "NEWBOOTS.SAN", "OPENING.SAN", "SB010.SAN", "SB020.SAN", "SINKSHP.SAN", "WRECKSAN.SAN", "ZAP010.SAN"} {
		A = append(A, [2]string{"RESOURCE/" + s, "ses"})
	}
	if e := cekirdek.Paketle(os.Args[1], os.Args[2], os.Args[3], os.Args[4], A); e != nil {
		fmt.Println("HATA", e)
		os.Exit(1)
	}
}
