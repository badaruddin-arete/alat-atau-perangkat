package situs

import (
	"math"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/badaruddin-arete/alat-atau-perangkat/kasus"
	"github.com/badaruddin-arete/alat-atau-perangkat/penilai"
	"github.com/badaruddin-arete/alat-atau-perangkat/rubrik"
)

func susunBawaan(t *testing.T, lain ...penilai.Penilai) Dataset {
	t.Helper()
	daftar, err := kasus.Semua()
	if err != nil {
		t.Fatal(err)
	}
	return Susun(daftar, lain)
}

func cariKasus(t *testing.T, d Dataset, id string) Kasus {
	t.Helper()
	for _, k := range d.Kasus {
		if k.ID == id {
			return k
		}
	}
	t.Fatalf("kasus %q tidak ada di dataset", id)
	return Kasus{}
}

func TestDatasetMetadataDanUkuranKorpus(t *testing.T) {
	d := susunBawaan(t)
	if d.Versi != "1.0.0" || d.Lisensi != "CC BY 4.0" {
		t.Errorf("versi %q, lisensi %q", d.Versi, d.Lisensi)
	}
	r := d.Ringkasan
	if r.Kasus != 12 || r.Pasangan != 6 || r.Sumbu != 8 || r.Penilai != 1 || r.KombinasiBobot != 6561 {
		t.Errorf("ringkasan: %+v", r)
	}
	if !strings.Contains(d.StatusData, "bukan survei panel manusia empiris") {
		t.Errorf("status data tidak jujur: %q", d.StatusData)
	}
	if len(d.Sumbu) != 8 || len(d.Kasus) != 12 || len(d.Pasangan) != 6 {
		t.Fatalf("sumbu %d, kasus %d, pasangan %d", len(d.Sumbu), len(d.Kasus), len(d.Pasangan))
	}
	for _, k := range d.Kasus {
		if len(k.Skor) != 8 || len(k.UjiBuangSatuSumbu) != 8 {
			t.Errorf("%s: skor %d, uji buang %d", k.ID, len(k.Skor), len(k.UjiBuangSatuSumbu))
		}
	}
}

func TestSatuPenilaiTidakPunyaRentangAntarpenilai(t *testing.T) {
	k := cariKasus(t, susunBawaan(t), "tungku-kayu")
	if k.Agregat.Penilai != 1 || k.Agregat.RentangIndeks != nil {
		t.Errorf("agregat: %+v", k.Agregat)
	}
	for _, s := range k.Skor {
		if s.Rentang != nil || len(s.Mentah) != 1 || s.Median != float64(s.Mentah[0].Skor) {
			t.Errorf("%s: %+v", s.Sumbu, s)
		}
	}
}

func TestPenilaiTambahanDiagregasi(t *testing.T) {
	daftar, err := kasus.Semua()
	if err != nil {
		t.Fatal(err)
	}
	// Lembar sintetis khusus uji: semua sumbu tungku-kayu diberi skor 2.
	var b strings.Builder
	b.WriteString(strings.Join(penilai.Kolom, ",") + "\n")
	for _, s := range rubrik.DaftarSumbu {
		b.WriteString("tungku-kayu," + s.Kode + ",,2,alasan uji\n")
	}
	lain, err := penilai.MuatSemua(fstest.MapFS{"p/penilai-a.csv": {Data: []byte(b.String())}}, "p", daftar)
	if err != nil {
		t.Fatal(err)
	}
	d := Susun(daftar, lain)
	if d.Ringkasan.Penilai != 2 {
		t.Fatalf("jumlah penilai = %d", d.Ringkasan.Penilai)
	}
	k := cariKasus(t, d, "tungku-kayu")
	tubuh := k.Skor[0] // penyusun 4, penilai-a 2
	if tubuh.Median != 3 || tubuh.Rentang == nil || *tubuh.Rentang != 2 {
		t.Errorf("tubuh: %+v", tubuh)
	}
	r := k.Agregat.RentangIndeks
	if k.Agregat.Penilai != 2 || r == nil || r.Min != -0.8125 || r.Maks != 0 {
		t.Errorf("agregat: %+v, rentang %+v", k.Agregat, r)
	}
	// Kasus yang tidak diisi penilai-a tetap satu penilai.
	if lain := cariKasus(t, d, "kopi-kapsul"); lain.Agregat.Penilai != 1 {
		t.Errorf("kopi-kapsul: %+v", lain.Agregat)
	}
}

func TestKlasifikasi(t *testing.T) {
	d := susunBawaan(t)
	ingin := map[string]string{
		"tungku-kayu":     PraktikFokal,
		"surat-tangan":    PraktikFokal,
		"kopi-kapsul":     Perangkat,
		"sayur-aplikasi":  Perangkat,
		"kartu-pos":       KasusBatas, // golongan "di tengah"
		"nasi-listrik":    KasusBatas, // golongan bertahan pada 52,6% bobot
		"panggilan-video": KasusBatas, // golongan bertahan pada 78,2% bobot
	}
	for id, w := range ingin {
		if got := cariKasus(t, d, id).Klasifikasi; got != w {
			t.Errorf("%s: klasifikasi %q, ingin %q", id, got, w)
		}
	}
}

func TestUjiBuangSatuSumbu(t *testing.T) {
	d := susunBawaan(t)
	k := cariKasus(t, d, "kartu-pos")
	var instan BuangSumbu
	for _, u := range k.UjiBuangSatuSumbu {
		if u.Sumbu == "instan" {
			instan = u
		}
	}
	// Tanpa "instan": ketersediaan (1+3+2)/3 = 2; indeks (2-1,25)/4.
	if math.Abs(instan.Indeks-0.1875) > 1e-9 || instan.Golongan != "condong perangkat" || !instan.GolonganBerubah {
		t.Errorf("tanpa instan: %+v", instan)
	}
	ada := false
	for _, s := range k.SumbuPenentuGolongan {
		ada = ada || s == "instan"
	}
	if !ada {
		t.Errorf("sumbu penentu golongan kartu-pos: %v", k.SumbuPenentuGolongan)
	}
}

func TestPeringkatPersaingan(t *testing.T) {
	d := susunBawaan(t)
	if got := cariKasus(t, d, "tungku-kayu").Peringkat; got != 1 {
		t.Errorf("peringkat tungku-kayu = %d", got)
	}
	// Indeks sama (+0,875) harus berperingkat sama.
	a, b := cariKasus(t, d, "kopi-kapsul"), cariKasus(t, d, "pemanas-listrik")
	if a.Peringkat != 11 || b.Peringkat != 11 {
		t.Errorf("peringkat seri: %d dan %d", a.Peringkat, b.Peringkat)
	}
}

// Tabel golongan yang diekspor (dipakai kalkulator di peramban) harus
// memberi hasil yang sama dengan rubrik.Golongan.
func TestTabelGolonganSetaraRubrik(t *testing.T) {
	d := susunBawaan(t)
	for i := -1000; i <= 1000; i++ {
		x := float64(i) / 1000
		if got, ingin := golonganDari(d.Golongan, x), rubrik.Golongan(x); got != ingin {
			t.Fatalf("indeks %v: tabel %q, rubrik %q", x, got, ingin)
		}
	}
}
