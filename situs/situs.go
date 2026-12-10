package situs

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/badaruddin-arete/alat-atau-perangkat/rubrik"
)

// NamaDataset adalah nama berkas JSON di folder keluaran.
const NamaDataset = "alat-atau-perangkat.json"

var (
	//go:embed halaman.html
	sumberHalaman string
	//go:embed gaya.css
	gaya string
	//go:embed aplikasi.js
	aplikasi string
)

var namaKlasifikasi = map[string]string{
	PraktikFokal: "Praktik Fokal",
	Perangkat:    "Perangkat",
	KasusBatas:   "Kasus Batas/Ambigu",
}

var fungsi = template.FuncMap{
	"indeks": func(x float64) string { return fmt.Sprintf("%+.2f", x) },
	"angka":  func(x float64) string { return fmt.Sprintf("%g", x) },
	"persen": func(x float64) string { return fmt.Sprintf("%.1f%%", 100*x) },
	// letak memetakan indeks -1..+1 ke 0..100 persen pada garis spektrum.
	"letak": func(x float64) string { return fmt.Sprintf("%.2f%%", (x+1)*50) },
	// barKiri dan barLebar menggambar batang yang berangkat dari titik nol.
	"barKiri":     func(x float64) string { return fmt.Sprintf("%.2f%%", 50+math.Min(x, 0)*50) },
	"barLebar":    func(x float64) string { return fmt.Sprintf("%.2f%%", math.Abs(x)*50) },
	"tinggi":      func(skor int) string { return fmt.Sprintf("%d%%", 100*skor/rubrik.SkorMaks) },
	"klasifikasi": func(k string) string { return namaKlasifikasi[k] },
}

// posisi memetakan skor satu sumbu ke skala -1 (kutub praktik fokal) sampai +1
// (kutub perangkat). Pada sumbu keterlibatan arah skor dibalik. Rata-rata
// delapan posisi sama dengan indeks kasus.
func posisi(kelompok string, skor int) float64 {
	x := float64(skor)/rubrik.SkorMaks*2 - 1
	if kelompok == string(rubrik.Keterlibatan) {
		return -x
	}
	return x
}

// kutub adalah rumusan operasional kedua ujung sebuah sumbu. Isinya penjabaran
// pertanyaan sumbu untuk tampilan, bukan bagian dari dataset.
type kutub struct{ Fokal, Perangkat string }

var kutubSumbu = map[string]kutub{
	"tubuh":        {"Tangan, indra, dan tenaga bekerja penuh", "Tubuh hampir tidak dilibatkan"},
	"keterampilan": {"Kecakapan perlu dilatih dan terus tumbuh", "Tidak ada kecakapan yang perlu dilatih"},
	"keterlihatan": {"Bahan, asal-usul, dan cara kerja terlihat", "Cara kerja dan asal-usul tersembunyi"},
	"kebersamaan":  {"Mengumpulkan orang dan membentuk kebiasaan", "Dijalani sendiri tanpa kebiasaan bersama"},
	"instan":       {"Hasil menuntut waktu tunggu panjang", "Hasil tersedia seketika"},
	"di_mana_saja": {"Terikat tempat, musim, dan keadaan", "Lepas dari tempat, musim, dan keadaan"},
	"aman":         {"Risiko gagal, kotor, atau celaka nyata", "Risiko hampir tidak ada"},
	"mudah":        {"Menuntut usaha dan perhatian penuh", "Hampir tanpa usaha dan perhatian"},
}

type halaman struct {
	Data       Dataset
	Gaya       template.CSS
	Aplikasi   template.JS
	Kalkulator kalkulator
	Terurut    []Kasus // dari paling fokal
	Kelompok   []kelompok
	kasus      map[string]Kasus
	sumbu      map[string]Sumbu
	nomor      map[string]int
}

// kalkulator adalah data yang ditanam untuk skrip di peramban.
type kalkulator struct {
	Versi        string     `json:"versi"`
	Lisensi      string     `json:"lisensi"`
	Repositori   string     `json:"repositori"`
	Sumbu        []Sumbu    `json:"sumbu"`
	Golongan     []Golongan `json:"golongan"`
	Skala        Skala      `json:"skala"`
	AmbangStabil float64    `json:"ambang_stabil"`
	Kasus        []Kasus    `json:"kasus"`
}

type kelompok struct {
	Nama  string
	Sumbu []Sumbu
}

// titik adalah satu kasus pada garis spektrum; Lajur memisahkan titik berdekatan.
type titik struct {
	Kasus
	Lajur int
}

// garisSkala adalah satu takik pada garis spektrum.
type garisSkala struct {
	Letak string
	Utama bool
}

// bedaSumbu adalah satu baris perbandingan berdampingan sebuah pasangan.
type bedaSumbu struct {
	Kode, Nama   string
	Fokal, Lawan int
	Beda         int
	Arah         string // didapat, tergeser, berlawanan, atau tetap
}

// Kasus mengembalikan kasus dari ID-nya.
func (h halaman) Kasus(id string) Kasus { return h.kasus[id] }

// Sumbu mengembalikan nama sumbu dari kodenya.
func (h halaman) Sumbu(kode string) string { return h.sumbu[kode].Nama }

// Kode mengembalikan nomor pendek sumbu, S1 sampai S8.
func (h halaman) Kode(kode string) string { return fmt.Sprintf("S%d", h.nomor[kode]) }

// Kutub mengembalikan rumusan kedua ujung sumbu.
func (h halaman) Kutub(kode string) kutub { return kutubSumbu[kode] }

// Kelompok sumbu, dipakai untuk mewarnai batang.
func (h halaman) KelompokSumbu(kode string) string { return h.sumbu[kode].Kelompok }

// Daftar merangkai nama sumbu, atau "tidak ada".
func (h halaman) Daftar(kode []string) string {
	if len(kode) == 0 {
		return "tidak ada"
	}
	nama := make([]string, len(kode))
	for i, k := range kode {
		nama[i] = h.Kode(k) + " " + h.Sumbu(k)
	}
	return strings.Join(nama, ", ")
}

// Titik menempatkan kasus pada lajur terendah yang tidak bertabrakan.
func (h halaman) Titik() []titik {
	const jarak = 0.16 // 8 persen lebar garis
	var akhir []float64
	hasil := make([]titik, 0, len(h.Terurut))
	for _, k := range h.Terurut {
		lajur := 0
		for lajur < len(akhir) && k.Indeks-akhir[lajur] < jarak {
			lajur++
		}
		if lajur == len(akhir) {
			akhir = append(akhir, k.Indeks)
		} else {
			akhir[lajur] = k.Indeks
		}
		hasil = append(hasil, titik{k, lajur})
	}
	return hasil
}

// Garis adalah takik skala tiap 0,1 indeks.
func (h halaman) Garis() []garisSkala {
	g := make([]garisSkala, 21)
	for i := range g {
		g[i] = garisSkala{fmt.Sprintf("%d%%", i*5), i%5 == 0}
	}
	return g
}

// Selisih membandingkan skor penyusun kedua sisi pasangan, sumbu demi sumbu.
func (h halaman) Selisih(p Pasangan) []bedaSumbu {
	fokal, lawan := h.kasus[p.Fokal], h.kasus[p.Lawan]
	hasil := make([]bedaSumbu, 0, len(h.Data.Sumbu))
	for i, s := range h.Data.Sumbu {
		b := bedaSumbu{
			Kode:  h.Kode(s.Kode),
			Nama:  s.Nama,
			Fokal: fokal.Skor[i].Mentah[0].Skor,
			Lawan: lawan.Skor[i].Mentah[0].Skor,
			Arah:  "berlawanan",
		}
		b.Beda = b.Lawan - b.Fokal
		switch {
		case b.Beda == 0:
			b.Arah = "tetap"
		case s.Kelompok == string(rubrik.Ketersediaan) && b.Beda > 0:
			b.Arah = "didapat"
		case s.Kelompok == string(rubrik.Keterlibatan) && b.Beda < 0:
			b.Arah = "tergeser"
		}
		hasil = append(hasil, b)
	}
	return hasil
}

func susunHalaman(d Dataset) halaman {
	h := halaman{
		Data:     d,
		Gaya:     template.CSS(gaya),
		Aplikasi: template.JS(aplikasi),
		Kalkulator: kalkulator{
			d.Versi, d.Lisensi, d.Repositori, d.Sumbu, d.Golongan, d.Skala, d.AmbangStabil, d.Kasus,
		},
		Terurut: append([]Kasus{}, d.Kasus...),
		kasus:   map[string]Kasus{},
		sumbu:   map[string]Sumbu{},
		nomor:   map[string]int{},
	}
	sort.SliceStable(h.Terurut, func(i, j int) bool { return h.Terurut[i].Indeks < h.Terurut[j].Indeks })
	for _, k := range d.Kasus {
		h.kasus[k.ID] = k
	}
	for i, s := range d.Sumbu {
		h.sumbu[s.Kode] = s
		h.nomor[s.Kode] = i + 1
		if n := len(h.Kelompok); n == 0 || h.Kelompok[n-1].Nama != s.Kelompok {
			h.Kelompok = append(h.Kelompok, kelompok{Nama: s.Kelompok})
		}
		h.Kelompok[len(h.Kelompok)-1].Sumbu = append(h.Kelompok[len(h.Kelompok)-1].Sumbu, s)
	}
	return h
}

// TulisHTML menulis halaman mandiri. Seluruh data terbaca tanpa JavaScript;
// skrip hanya menambah telemetri, penyaringan, sakelar sumbu, dan kalkulator.
func TulisHTML(w io.Writer, d Dataset) error {
	t, err := template.New("halaman").Funcs(fungsi).Parse(sumberHalaman)
	if err != nil {
		return err
	}
	return t.Execute(w, susunHalaman(d))
}

// TulisJSON menulis dataset berindentasi.
func TulisJSON(w io.Writer, d Dataset) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	return enc.Encode(d)
}

// Bangun menulis index.html dan berkas dataset ke folder dir.
func Bangun(dir string, d Dataset) error {
	var h, j bytes.Buffer
	if err := TulisHTML(&h, d); err != nil {
		return err
	}
	if err := TulisJSON(&j, d); err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "index.html"), h.Bytes(), 0o644); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, NamaDataset), j.Bytes(), 0o644)
}
