package situs

import (
	"bytes"
	"encoding/json"
	"html/template"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/badaruddin-arete/alat-atau-perangkat/rubrik"
)

var skrip = regexp.MustCompile(`(?s)<script.*?</script>`)

func bangunSementara(t *testing.T) (html, data string) {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "_site")
	if err := Bangun(dir, susunBawaan(t)); err != nil {
		t.Fatal(err)
	}
	baca := func(nama string) string {
		b, err := os.ReadFile(filepath.Join(dir, nama))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	return baca("index.html"), baca(NamaDataset)
}

func TestBangunMenulisJSONSah(t *testing.T) {
	_, data := bangunSementara(t)
	var d Dataset
	if err := json.Unmarshal([]byte(data), &d); err != nil {
		t.Fatal(err)
	}
	if d.Versi != "1.0.0" || len(d.Kasus) != 12 {
		t.Errorf("versi %q, %d kasus", d.Versi, len(d.Kasus))
	}
	for _, kunci := range []string{`"versi"`, `"lisensi"`, `"sumbu"`, `"kasus"`, `"median"`, `"rentang_indeks_antarpenilai"`, `"sumbu_penentu_pasangan"`, `"uji_buang_satu_sumbu"`} {
		if !strings.Contains(data, kunci) {
			t.Errorf("JSON tidak memuat %s", kunci)
		}
	}
}

// Tanpa JavaScript, seluruh kasus, alasan skor, dan rubrik tetap terbaca.
func TestHalamanTerbacaTanpaSkrip(t *testing.T) {
	html, _ := bangunSementara(t)
	statis := skrip.ReplaceAllString(html, "")
	for _, k := range susunBawaan(t).Kasus {
		if !strings.Contains(statis, template.HTMLEscapeString(k.Nama)) {
			t.Errorf("nama %q tidak ada di HTML statis", k.Nama)
		}
		for _, s := range k.Skor {
			if a := s.Mentah[0].Alasan; !strings.Contains(statis, template.HTMLEscapeString(a)) {
				t.Errorf("%s/%s: alasan tidak ada di HTML statis", k.ID, s.Sumbu)
			}
		}
	}
	for _, s := range rubrik.DaftarSumbu {
		if !strings.Contains(statis, template.HTMLEscapeString(s.Pertanyaan)) {
			t.Errorf("pertanyaan sumbu %q tidak ada", s.Kode)
		}
	}
	for _, wajib := range []string{
		"Unduh Dataset JSON", `href="alat-atau-perangkat.json" download`,
		"https://github.com/badaruddin-arete/alat-atau-perangkat",
		"bukan survei panel manusia empiris", "Sumbu penentu",
		"#F5F3EF", "#FFFFFF", "#ECE8E0", "#D5CFC4", "#161615", "#57534E",
		"#9A3412", "#166534", "#B45309",
	} {
		if !strings.Contains(statis, wajib) {
			t.Errorf("HTML tidak memuat %q", wajib)
		}
	}
}

func TestHalamanMandiri(t *testing.T) {
	html, _ := bangunSementara(t)
	luar := regexp.MustCompile(`(<script[^>]+src=|<link[^>]+href=|<img[^>]+src="http|@import|url\(["']?http)`)
	if m := luar.FindString(html); m != "" {
		t.Errorf("halaman memuat sumber luar: %q", m)
	}
}

func TestDataTertanamUntukKalkulatorSah(t *testing.T) {
	html, _ := bangunSementara(t)
	m := regexp.MustCompile(`(?s)<script type="application/json" id="data-rubrik">(.*?)</script>`).FindStringSubmatch(html)
	if m == nil {
		t.Fatal("data kalkulator tidak ditemukan")
	}
	var d struct {
		Sumbu    []Sumbu    `json:"sumbu"`
		Golongan []Golongan `json:"golongan"`
		Kasus    []Kasus    `json:"kasus"`
	}
	if err := json.Unmarshal([]byte(m[1]), &d); err != nil {
		t.Fatalf("%v: %s", err, m[1])
	}
	if len(d.Sumbu) != 8 || len(d.Golongan) != 5 || len(d.Kasus) != 12 {
		t.Errorf("sumbu %d, golongan %d, kasus %d", len(d.Sumbu), len(d.Golongan), len(d.Kasus))
	}
}

func TestHalamanMeloloskanTeksData(t *testing.T) {
	d := susunBawaan(t)
	d.Kasus[0].Nama = `<script>alert(1)</script>`
	var b bytes.Buffer
	if err := TulisHTML(&b, d); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(b.String(), "<script>alert(1)") {
		t.Error("teks data tidak diloloskan")
	}
}

func TestBangunMelaporkanGalat(t *testing.T) {
	berkas := filepath.Join(t.TempDir(), "bukan-folder")
	if err := os.WriteFile(berkas, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Bangun(berkas, susunBawaan(t)); err == nil {
		t.Fatal("folder keluaran yang ternyata berkas harus ditolak")
	}
}

func cacah(html, pola string) int { return len(regexp.MustCompile(pola).FindAllString(html, -1)) }

func TestStrukturInstrumen(t *testing.T) {
	html, _ := bangunSementara(t)
	statis := skrip.ReplaceAllString(html, "")
	for _, id := range []string{"rubrik", "sensitivitas", "kasus", "pasangan", "kalkulator", "keterbatasan"} {
		if !strings.Contains(statis, `<section id="`+id+`"`) || !strings.Contains(statis, `href="#`+id+`"`) {
			t.Errorf("seksi atau tautan navigasi %q tidak ada", id)
		}
	}
	for nama, u := range map[string]struct {
		pola  string
		ingin int
	}{
		"titik spektrum":      {`class="titik `, 12},
		"kartu kasus":         {`<article class="kasus `, 12},
		"diagram batang mini": {`class="mini"`, 12},
		"tombol salin kasus":  {`data-salin="`, 12},
		"tombol lepas sumbu":  {`data-lepas="`, 9},
		"baris peringkat":     {`<tr data-id="`, 12},
		"beda pasangan":       {`class="beda"`, 6},
		"penggeser":           {`type="range"`, 8},
		"saringan":            {`data-saring="`, 4},
	} {
		if got := cacah(statis, u.pola); got != u.ingin {
			t.Errorf("%s: %d, ingin %d", nama, got, u.ingin)
		}
	}
	for _, wajib := range []string{
		"ARETE // MODUL 03", "v1.0.0", "JSON ↓", "Repositori GitHub ↗", "Lihat Bedah Kasus ↓",
		`id="cari"`, "Salin JSON Kasus", "Muat dari Kasus", "Reset (0.00)", "Salin Ringkasan Skor",
		"Penilai Tunggal", "MIT", "CC BY 4.0", "Tanpa S1", "Tanpa S8",
		`class="intip"`,
	} {
		if !strings.Contains(statis, wajib) {
			t.Errorf("HTML tidak memuat %q", wajib)
		}
	}
}

// Kontrol yang hanya berfungsi dengan JavaScript harus tersembunyi tanpa JavaScript.
func TestKontrolSkripTersembunyi(t *testing.T) {
	html, _ := bangunSementara(t)
	semua := regexp.MustCompile(`<[a-z]+ [^>]*perlu-skrip[^>]*>`).FindAllString(skrip.ReplaceAllString(html, ""), -1)
	if len(semua) < 5 {
		t.Fatalf("hanya %d wadah perlu-skrip", len(semua))
	}
	for _, tag := range semua {
		if !strings.Contains(tag, " hidden") {
			t.Errorf("tampil tanpa skrip: %s", tag)
		}
	}
}

func TestTanpaHiasanGenerik(t *testing.T) {
	for _, pola := range []string{`gradient\(`, `box-shadow`, `text-shadow`, `backdrop-filter`, `blur\(`} {
		if regexp.MustCompile(pola).MatchString(gaya) {
			t.Errorf("gaya.css memuat %q", pola)
		}
	}
	for _, m := range regexp.MustCompile(`border-radius:\s*([^;}]+)`).FindAllStringSubmatch(gaya, -1) {
		if v := strings.TrimSpace(m[1]); v != "0" && v != "2px" && v != "3px" && v != "4px" {
			t.Errorf("border-radius %q di luar 2px sampai 4px", v)
		}
	}
}

// Posisi per sumbu pada skala -1..+1 harus konsisten dengan indeks rubrik:
// rata-rata delapan posisi sama dengan indeks kasus.
func TestPosisiSumbuSetaraIndeks(t *testing.T) {
	for _, k := range susunBawaan(t).Kasus {
		total := 0.0
		for i, s := range k.Skor {
			total += posisi(string(rubrik.DaftarSumbu[i].Kelompok), s.Mentah[0].Skor)
		}
		if math.Abs(total/8-k.Indeks) > 1e-9 {
			t.Errorf("%s: rata posisi %v, indeks %v", k.ID, total/8, k.Indeks)
		}
	}
}

func TestSelisihPasangan(t *testing.T) {
	h := susunHalaman(susunBawaan(t))
	for _, p := range h.Data.Pasangan {
		baris := h.Selisih(p)
		if len(baris) != 8 {
			t.Fatalf("%s: %d baris", p.Fokal, len(baris))
		}
		for _, b := range baris {
			if p.Fokal == "kartu-pos" && b.Nama == "Kebersamaan dan ritual" {
				if b.Fokal != 1 || b.Lawan != 3 || b.Arah != "berlawanan" {
					t.Errorf("kebersamaan kartu pos: %+v", b)
				}
			}
			if p.Fokal == "tungku-kayu" && b.Nama == "Keterlibatan tubuh" && b.Arah != "tergeser" {
				t.Errorf("tubuh tungku: %+v", b)
			}
		}
	}
}

// Titik yang berdekatan di spektrum ditempatkan pada lajur berbeda.
func TestTitikSpektrumTidakBertumpuk(t *testing.T) {
	titik := susunHalaman(susunBawaan(t)).Titik()
	for i, a := range titik {
		for _, b := range titik[i+1:] {
			if a.Lajur == b.Lajur && math.Abs(a.Indeks-b.Indeks) < 0.16 {
				t.Errorf("%s dan %s bertumpuk di lajur %d", a.ID, b.ID, a.Lajur)
			}
		}
	}
}

func TestKolomPenilaiTambahan(t *testing.T) {
	d := susunBawaan(t)
	d.Ringkasan.Penilai = 2
	k := &d.Kasus[0]
	for i := range k.Skor {
		selisih := 1
		k.Skor[i].Mentah = append(k.Skor[i].Mentah, SkorMentah{"penilai-a", 2, "alasan penilai a"})
		k.Skor[i].Rentang = &selisih
	}
	k.HasilPenilai = append(k.HasilPenilai, HasilPenilai{"penilai-a", 0, "di tengah"})
	var b bytes.Buffer
	if err := TulisHTML(&b, d); err != nil {
		t.Fatal(err)
	}
	statis := skrip.ReplaceAllString(b.String(), "")
	for _, wajib := range []string{"penilai-a", "alasan penilai a", "Median", "Rentang", "2 Penilai"} {
		if !strings.Contains(statis, wajib) {
			t.Errorf("tidak memuat %q", wajib)
		}
	}
}
