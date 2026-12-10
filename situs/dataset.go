// Paket situs menyusun dataset terstruktur dari korpus kasus dan membangunnya
// menjadi artefak web statis: satu halaman HTML mandiri dan satu berkas JSON.
// Keluarannya deterministik: data yang sama selalu menghasilkan byte yang sama.
package situs

import (
	"math"
	"sort"

	"github.com/badaruddin-arete/alat-atau-perangkat/kasus"
	"github.com/badaruddin-arete/alat-atau-perangkat/penilai"
	"github.com/badaruddin-arete/alat-atau-perangkat/rubrik"
)

// Identitas dataset.
const (
	Versi      = "1.0.0"
	Lisensi    = "CC BY 4.0"
	LisensiURL = "https://creativecommons.org/licenses/by/4.0/"
	Judul      = "Alat atau Perangkat: menimbang benda fokal dengan rubrik terbuka"
	Penulis    = "M. Badaruddin"
	Repositori = "https://github.com/badaruddin-arete/alat-atau-perangkat"

	// NamaPenyusun menandai skor bawaan di antara skor para penilai.
	NamaPenyusun = "penyusun"
)

// Tiga klasifikasi untuk penyaringan kasus.
const (
	PraktikFokal = "praktik_fokal"
	Perangkat    = "perangkat"
	KasusBatas   = "kasus_batas"
)

// AmbangStabil adalah bagian minimum kombinasi bobot yang harus mempertahankan
// golongan bawaan supaya sebuah kasus tidak dianggap kasus batas. Seperti
// ambang golongan, angka ini pilihan penyusun, bukan batas alami.
const AmbangStabil = 0.8

// Dataset adalah isi lengkap berkas JSON yang diterbitkan.
type Dataset struct {
	Versi        string     `json:"versi"`
	Judul        string     `json:"judul"`
	Penulis      string     `json:"penulis"`
	Repositori   string     `json:"repositori"`
	Lisensi      string     `json:"lisensi"`
	LisensiURL   string     `json:"lisensi_url"`
	StatusData   string     `json:"status_data"`
	Ringkasan    Ringkasan  `json:"ringkasan"`
	Skala        Skala      `json:"skala"`
	Sumbu        []Sumbu    `json:"sumbu"`
	Golongan     []Golongan `json:"golongan"`
	AmbangStabil float64    `json:"ambang_stabil_kasus_batas"`
	Penilai      []string   `json:"penilai"`
	Kasus        []Kasus    `json:"kasus"`
	Pasangan     []Pasangan `json:"pasangan"`
}

// Ringkasan memuat ukuran korpus.
type Ringkasan struct {
	Kasus          int `json:"jumlah_kasus"`
	Pasangan       int `json:"jumlah_pasangan"`
	Sumbu          int `json:"jumlah_sumbu"`
	Penilai        int `json:"jumlah_penilai"`
	KombinasiBobot int `json:"jumlah_kombinasi_bobot"`
}

// Skala adalah rentang skor tiap sumbu.
type Skala struct {
	Min  int `json:"min"`
	Maks int `json:"maks"`
}

// Sumbu adalah definisi satu sumbu rubrik.
type Sumbu struct {
	Kode       string `json:"kode"`
	Nama       string `json:"nama"`
	Kelompok   string `json:"kelompok"`
	Pertanyaan string `json:"pertanyaan"`
}

// Golongan adalah satu rentang indeks; urutan dari paling fokal. Indeks masuk
// golongan pertama yang batas atasnya belum terlampaui.
type Golongan struct {
	Nama      string  `json:"nama"`
	BatasAtas float64 `json:"batas_atas"`
	Inklusif  bool    `json:"batas_atas_inklusif"`
}

var tabelGolongan = []Golongan{
	{"benda fokal", rubrik.AmbangFokal, true},
	{"condong benda fokal", rubrik.AmbangCondongFokal, false},
	{"di tengah", rubrik.AmbangCondongPerangkat, true},
	{"condong perangkat", rubrik.AmbangPerangkat, false},
	{"perangkat", 1, true},
}

func golonganDari(tabel []Golongan, indeks float64) string {
	for _, g := range tabel {
		if indeks < g.BatasAtas || (g.Inklusif && indeks <= g.BatasAtas) {
			return g.Nama
		}
	}
	return tabel[len(tabel)-1].Nama
}

// Rentang adalah nilai terkecil dan terbesar.
type Rentang struct {
	Min  float64 `json:"min"`
	Maks float64 `json:"maks"`
}

// SkorMentah adalah skor satu penilai pada satu sumbu.
type SkorMentah struct {
	Penilai string `json:"penilai"`
	Skor    int    `json:"skor"`
	Alasan  string `json:"alasan"`
}

// SkorSumbu merangkum skor satu sumbu. Rentang bernilai null bila penilainya satu.
type SkorSumbu struct {
	Sumbu   string       `json:"sumbu"`
	Mentah  []SkorMentah `json:"mentah"`
	Median  float64      `json:"median"`
	Rentang *int         `json:"rentang_antarpenilai"`
}

// HasilPenilai adalah indeks menurut skor satu penilai.
type HasilPenilai struct {
	Penilai  string  `json:"penilai"`
	Indeks   float64 `json:"indeks"`
	Golongan string  `json:"golongan"`
}

// Agregat merangkum seluruh penilai sebuah kasus.
type Agregat struct {
	Penilai          int      `json:"jumlah_penilai"`
	IndeksMedianSkor float64  `json:"indeks_dari_median_skor"`
	RentangIndeks    *Rentang `json:"rentang_indeks_antarpenilai"`
}

// KepekaanBobot adalah sebaran hasil di semua kombinasi bobot.
type KepekaanBobot struct {
	Min           float64 `json:"indeks_min"`
	Maks          float64 `json:"indeks_maks"`
	GolonganTetap float64 `json:"bagian_golongan_tetap"`
}

// BuangSumbu adalah hasil satu kasus bila satu sumbu dilepas.
type BuangSumbu struct {
	Sumbu           string  `json:"sumbu"`
	Indeks          float64 `json:"indeks"`
	Golongan        string  `json:"golongan"`
	GolonganBerubah bool    `json:"golongan_berubah"`
	Peringkat       int     `json:"peringkat"`
}

// Kasus adalah satu kasus beserta skor mentah, agregat, dan uji kepekaannya.
// Indeks dan golongan utama memakai skor penyusun.
type Kasus struct {
	ID            string         `json:"id"`
	Nama          string         `json:"nama"`
	Pasangan      string         `json:"pasangan"`
	Penguji       bool           `json:"penguji"`
	Kisah         string         `json:"kisah"`
	Klasifikasi   string         `json:"klasifikasi"`
	Golongan      string         `json:"golongan"`
	Keterlibatan  float64        `json:"keterlibatan"`
	Ketersediaan  float64        `json:"ketersediaan"`
	Indeks        float64        `json:"indeks"`
	IndeksMedian  float64        `json:"indeks_median_sumbu"`
	Peringkat     int            `json:"peringkat"`
	Skor          []SkorSumbu    `json:"skor"`
	HasilPenilai  []HasilPenilai `json:"hasil_per_penilai"`
	Agregat       Agregat        `json:"agregat"`
	KepekaanBobot KepekaanBobot  `json:"kepekaan_bobot"`

	UjiBuangSatuSumbu    []BuangSumbu `json:"uji_buang_satu_sumbu"`
	SumbuPenentuGolongan []string     `json:"sumbu_penentu_golongan"`
	SumbuPenentuPasangan []string     `json:"sumbu_penentu_pasangan"`
}

// UrutanPasangan adalah hasil sebuah pasangan bila satu sumbu dilepas.
type UrutanPasangan struct {
	Sumbu       string  `json:"sumbu"`
	IndeksFokal float64 `json:"indeks_fokal"`
	IndeksLawan float64 `json:"indeks_lawan"`
	Bertahan    bool    `json:"urutan_bertahan"`
}

// Pasangan adalah satu perbandingan berpasangan.
type Pasangan struct {
	Fokal         string  `json:"fokal"`
	Lawan         string  `json:"lawan"`
	IndeksFokal   float64 `json:"indeks_fokal"`
	IndeksLawan   float64 `json:"indeks_lawan"`
	TitikBalik    int     `json:"titik_balik_poin"`
	BobotBertahan float64 `json:"bagian_bobot_urutan_bertahan"`

	SumbuPenentuPasangan []string         `json:"sumbu_penentu_pasangan"`
	UjiBuangSatuSumbu    []UrutanPasangan `json:"uji_buang_satu_sumbu"`
}

// Susun menghitung seluruh dataset. Argumen lain memuat penilai selain penyusun.
func Susun(daftar []rubrik.Kasus, lain []penilai.Penilai) Dataset {
	pasangan := kasus.Pasangan(daftar)
	rentang, kp := rubrik.Kepekaan(daftar, pasangan)

	d := Dataset{
		Versi:        Versi,
		Judul:        Judul,
		Penulis:      Penulis,
		Repositori:   Repositori,
		Lisensi:      Lisensi,
		LisensiURL:   LisensiURL,
		StatusData:   statusData(len(lain)),
		Skala:        Skala{rubrik.SkorMin, rubrik.SkorMaks},
		Golongan:     tabelGolongan,
		AmbangStabil: AmbangStabil,
		Penilai:      []string{NamaPenyusun},
	}
	for _, p := range lain {
		d.Penilai = append(d.Penilai, p.Nama)
	}
	for _, s := range rubrik.DaftarSumbu {
		d.Sumbu = append(d.Sumbu, Sumbu{s.Kode, s.Nama, string(s.Kelompok), s.Pertanyaan})
	}

	bawaan := peringkat(daftar, nil)
	tanpa := map[string][]int{}
	for _, s := range rubrik.DaftarSumbu {
		tanpa[s.Kode] = peringkat(daftar, rubrik.Bobot{s.Kode: 0})
	}

	penentuPasangan := map[string][]string{}
	for _, p := range kp {
		penentu := append([]string{}, rubrik.SumbuPenentu(p.Fokal, p.Lawan)...)
		penentuPasangan[p.Fokal.ID], penentuPasangan[p.Lawan.ID] = penentu, penentu

		ps := Pasangan{
			Fokal:                p.Fokal.ID,
			Lawan:                p.Lawan.ID,
			IndeksFokal:          rubrik.Indeks(p.Fokal, nil),
			IndeksLawan:          rubrik.Indeks(p.Lawan, nil),
			TitikBalik:           rubrik.TitikBalik(p.Fokal, p.Lawan),
			BobotBertahan:        float64(p.Bertahan) / float64(p.JumlahBobot),
			SumbuPenentuPasangan: penentu,
		}
		for _, s := range rubrik.DaftarSumbu {
			b := rubrik.Bobot{s.Kode: 0}
			f, l := rubrik.Indeks(p.Fokal, b), rubrik.Indeks(p.Lawan, b)
			ps.UjiBuangSatuSumbu = append(ps.UjiBuangSatuSumbu, UrutanPasangan{s.Kode, f, l, l > f})
		}
		d.Pasangan = append(d.Pasangan, ps)
	}

	for i, k := range daftar {
		h := rubrik.Nilai(k, nil)
		r := rentang[i]
		x := Kasus{
			ID:           k.ID,
			Nama:         k.Nama,
			Pasangan:     k.Pasangan,
			Penguji:      k.Penguji,
			Kisah:        k.Kisah,
			Golongan:     h.Golongan,
			Keterlibatan: h.Keterlibatan,
			Ketersediaan: h.Ketersediaan,
			Indeks:       h.Indeks,
			IndeksMedian: rubrik.IndeksMedian(k),
			Peringkat:    bawaan[i],
			KepekaanBobot: KepekaanBobot{
				Min:           r.Min,
				Maks:          r.Maks,
				GolonganTetap: float64(r.GolonganTetap) / float64(r.JumlahBobot),
			},
			SumbuPenentuGolongan: []string{},
			SumbuPenentuPasangan: append([]string{}, penentuPasangan[k.ID]...),
		}
		x.Klasifikasi = klasifikasi(h.Indeks, h.Golongan, x.KepekaanBobot.GolonganTetap)
		agregasi(&x, k, lain)

		for _, s := range rubrik.DaftarSumbu {
			indeks := rubrik.Indeks(k, rubrik.Bobot{s.Kode: 0})
			u := BuangSumbu{
				Sumbu:     s.Kode,
				Indeks:    indeks,
				Golongan:  rubrik.Golongan(indeks),
				Peringkat: tanpa[s.Kode][i],
			}
			u.GolonganBerubah = u.Golongan != h.Golongan
			if u.GolonganBerubah {
				x.SumbuPenentuGolongan = append(x.SumbuPenentuGolongan, s.Kode)
			}
			x.UjiBuangSatuSumbu = append(x.UjiBuangSatuSumbu, u)
		}
		d.Kasus = append(d.Kasus, x)
	}

	d.Ringkasan = Ringkasan{
		Kasus:    len(d.Kasus),
		Pasangan: len(d.Pasangan),
		Sumbu:    len(d.Sumbu),
		Penilai:  len(d.Penilai),
	}
	if len(kp) > 0 {
		d.Ringkasan.KombinasiBobot = kp[0].JumlahBobot
	}
	return d
}

func statusData(penilaiLain int) string {
	const dasar = "Korpus uji kalibrasi rubrik: seluruh kasus fiktif dan skor merupakan simulasi analitis, bukan survei panel manusia empiris."
	if penilaiLain == 0 {
		return dasar + " Belum ada lembar skor dari penilai lain, sehingga kesepakatan antarpenilai belum dapat dihitung."
	}
	return dasar + " Lembar penilai tambahan diperlakukan sama, sebagai bahan kalibrasi."
}

func klasifikasi(indeks float64, golongan string, tetap float64) string {
	switch {
	case golongan == "di tengah" || tetap < AmbangStabil:
		return KasusBatas
	case indeks < 0:
		return PraktikFokal
	default:
		return Perangkat
	}
}

// agregasi mengisi skor mentah, median, dan rentang antarpenilai satu kasus.
func agregasi(x *Kasus, asli rubrik.Kasus, lain []penilai.Penilai) {
	nama := []string{NamaPenyusun}
	lembar := []rubrik.Kasus{asli}
	for _, p := range lain {
		if k, ada := p.Kasus[asli.ID]; ada {
			nama = append(nama, p.Nama)
			lembar = append(lembar, k)
		}
	}

	medianSumbu := map[string]float64{}
	for _, s := range rubrik.DaftarSumbu {
		ss := SkorSumbu{Sumbu: s.Kode}
		var skor []float64
		for i, k := range lembar {
			p := k.Penilaian[s.Kode]
			ss.Mentah = append(ss.Mentah, SkorMentah{nama[i], p.Skor, p.Alasan})
			skor = append(skor, float64(p.Skor))
		}
		sort.Float64s(skor)
		n := len(skor)
		ss.Median = (skor[(n-1)/2] + skor[n/2]) / 2
		if n > 1 {
			selisih := int(skor[n-1] - skor[0])
			ss.Rentang = &selisih
		}
		medianSumbu[s.Kode] = ss.Median
		x.Skor = append(x.Skor, ss)
	}

	r := Rentang{math.Inf(1), math.Inf(-1)}
	for i, k := range lembar {
		indeks := rubrik.Indeks(k, nil)
		r.Min, r.Maks = math.Min(r.Min, indeks), math.Max(r.Maks, indeks)
		x.HasilPenilai = append(x.HasilPenilai, HasilPenilai{nama[i], indeks, rubrik.Golongan(indeks)})
	}

	rata := map[rubrik.Kelompok]float64{}
	for _, kel := range []rubrik.Kelompok{rubrik.Keterlibatan, rubrik.Ketersediaan} {
		sumbu := rubrik.SumbuKelompok(kel)
		for _, s := range sumbu {
			rata[kel] += medianSumbu[s.Kode] / float64(len(sumbu))
		}
	}
	x.Agregat = Agregat{
		Penilai:          len(lembar),
		IndeksMedianSkor: (rata[rubrik.Ketersediaan] - rata[rubrik.Keterlibatan]) / rubrik.SkorMaks,
	}
	if len(lembar) > 1 {
		x.Agregat.RentangIndeks = &r
	}
}

// peringkat mengurutkan dari paling fokal (1). Indeks yang sama berperingkat sama.
func peringkat(daftar []rubrik.Kasus, b rubrik.Bobot) []int {
	indeks := make([]float64, len(daftar))
	for i, k := range daftar {
		indeks[i] = rubrik.Indeks(k, b)
	}
	hasil := make([]int, len(daftar))
	for i := range indeks {
		hasil[i] = 1
		for _, lain := range indeks {
			if lain < indeks[i]-1e-9 {
				hasil[i]++
			}
		}
	}
	return hasil
}
