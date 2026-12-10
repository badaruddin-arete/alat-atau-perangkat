// Program alat-atau-perangkat menilai praktik sehari-hari fiktif di antara
// benda fokal dan perangkat menurut Albert Borgmann.
package main

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/badaruddin-arete/alat-atau-perangkat/kasus"
	"github.com/badaruddin-arete/alat-atau-perangkat/laporan"
	"github.com/badaruddin-arete/alat-atau-perangkat/penilai"
	"github.com/badaruddin-arete/alat-atau-perangkat/rubrik"
	"github.com/badaruddin-arete/alat-atau-perangkat/situs"
)

func main() {
	os.Exit(jalankan(os.Args[1:], os.Stdout, os.Stderr))
}

const bantuan = `Pemakaian: alat-atau-perangkat <perintah> [id]

  daftar        semua kasus beserta posisinya di spektrum
  nilai <id>    rincian skor dan alasan satu kasus
  banding <id>  bandingkan kasus dengan pasangannya: apa yang didapat, apa yang tergeser
  kepekaan      seberapa tahan hasil bila bobot sumbu diubah
  laporan       laporan perbandingan lengkap dalam Markdown
  lembar        lembar isian kosong (CSV) untuk penilai lain
  kisah         kisah semua kasus untuk penilai, tanpa skor
  antarpenilai  bandingkan skor penilai lain di folder penilaian (atau folder lain) dengan skor penyusun
  sumbu         delapan sumbu rubrik
  situs [folder-keluaran] [folder-penilai]
                bangun halaman statis dan dataset JSON (bawaan: _site dan penilaian)
  bantuan       pesan ini
`

// jalankan dipisah dari main supaya perintah bisa diuji tanpa keluar dari proses.
func jalankan(arg []string, keluar, galat io.Writer) int {
	if len(arg) == 0 || arg[0] == "bantuan" {
		fmt.Fprint(keluar, bantuan)
		return 0
	}
	if arg[0] == "sumbu" {
		cetakSumbu(keluar)
		return 0
	}
	daftar, err := kasus.Semua()
	if err != nil {
		fmt.Fprintln(galat, "gagal memuat kasus:", err)
		return 1
	}
	switch arg[0] {
	case "daftar":
		cetakDaftar(keluar, daftar)
		return 0
	case "laporan":
		laporan.Tulis(keluar, daftar, kasus.Pasangan(daftar))
		return 0
	case "lembar":
		if err := penilai.TulisLembar(keluar, daftar); err != nil {
			fmt.Fprintln(galat, err)
			return 1
		}
		return 0
	case "kisah":
		penilai.TulisKisah(keluar, daftar)
		return 0
	case "antarpenilai":
		dir := "penilaian"
		if len(arg) > 1 {
			dir = arg[1]
		}
		semua, err := penilai.MuatSemua(os.DirFS(dir), ".", daftar)
		if err != nil {
			fmt.Fprintln(galat, "gagal membaca penilai:", err)
			return 1
		}
		cetakAntarpenilai(keluar, penilai.Bandingkan(semua, daftar, kasus.Pasangan(daftar)))
		return 0
	case "situs":
		return bangunSitus(arg[1:], daftar, keluar, galat)
	case "kepekaan":
		cetakKepekaan(keluar, daftar)
		return 0
	case "nilai", "banding":
		if len(arg) < 2 {
			fmt.Fprintf(galat, "perintah %s butuh id kasus; lihat: daftar\n", arg[0])
			return 2
		}
		k, ada := kasus.Cari(daftar, arg[1])
		if !ada {
			fmt.Fprintf(galat, "kasus tidak dikenal: %q; lihat: daftar\n", arg[1])
			return 2
		}
		if arg[0] == "nilai" {
			cetakNilai(keluar, rubrik.Nilai(k, nil))
			return 0
		}
		p, ada := kasus.Cari(daftar, k.Pasangan)
		if !ada {
			fmt.Fprintf(galat, "kasus %q tidak punya pasangan\n", k.ID)
			return 2
		}
		cetakBanding(keluar, rubrik.Bandingkan(k, p, nil))
		return 0
	default:
		fmt.Fprintf(galat, "perintah tidak dikenal: %q\n", arg[0])
		return 2
	}
}

// bangunSitus menulis halaman statis dan dataset JSON. Folder penilai bawaan
// boleh tidak ada; folder yang disebut eksplisit harus ada.
func bangunSitus(arg []string, daftar []rubrik.Kasus, keluar, galat io.Writer) int {
	tujuan, asal := "_site", "penilaian"
	if len(arg) > 0 {
		tujuan = arg[0]
	}
	if len(arg) > 1 {
		asal = arg[1]
	}
	lain, err := penilai.MuatSemua(os.DirFS(asal), ".", daftar)
	if err != nil && (len(arg) > 1 || !errors.Is(err, fs.ErrNotExist)) {
		fmt.Fprintln(galat, "gagal membaca penilai:", err)
		return 1
	}
	data := situs.Susun(daftar, lain)
	if err := situs.Bangun(tujuan, data); err != nil {
		fmt.Fprintln(galat, "gagal membangun situs:", err)
		return 1
	}
	fmt.Fprintf(keluar, "Terbangun: %s dan %s (%d kasus, %d penilai)\n",
		filepath.Join(tujuan, "index.html"), filepath.Join(tujuan, situs.NamaDataset), data.Ringkasan.Kasus, data.Ringkasan.Penilai)
	return 0
}

func cetakSumbu(w io.Writer) {
	for _, k := range []rubrik.Kelompok{rubrik.Keterlibatan, rubrik.Ketersediaan} {
		fmt.Fprintf(w, "[%s]\n", k)
		for _, s := range rubrik.SumbuKelompok(k) {
			fmt.Fprintf(w, "  %-13s %s\n", s.Kode, s.Pertanyaan)
		}
	}
}

// garis menggambar posisi indeks pada spektrum selebar 21 kolom.
func garis(indeks float64) string {
	const lebar = 21
	pos := int((indeks+1)/2*(lebar-1) + 0.5)
	return "fokal [" + strings.Repeat("-", pos) + "o" + strings.Repeat("-", lebar-1-pos) + "] perangkat"
}

func cetakDaftar(w io.Writer, daftar []rubrik.Kasus) {
	hasil := make([]rubrik.Hasil, len(daftar))
	for i, k := range daftar {
		hasil[i] = rubrik.Nilai(k, nil)
	}
	// Urut dari paling fokal ke paling perangkat; ID memecah seri.
	sort.SliceStable(hasil, func(i, j int) bool { return hasil[i].Indeks < hasil[j].Indeks })
	fmt.Fprintf(w, "%-17s %7s  %-20s %s\n", "ID", "INDEKS", "GOLONGAN", "SPEKTRUM")
	for _, h := range hasil {
		k := h.Kasus
		fmt.Fprintf(w, "%-17s %+7.2f  %-20s %s\n", k.ID, h.Indeks, h.Golongan, garis(h.Indeks))
	}
}

func cetakNilai(w io.Writer, h rubrik.Hasil) {
	fmt.Fprintf(w, "%s (%s)\n\n%s\n\n", h.Kasus.Nama, h.Kasus.ID, h.Kasus.Kisah)
	for _, kel := range []rubrik.Kelompok{rubrik.Keterlibatan, rubrik.Ketersediaan} {
		fmt.Fprintf(w, "[%s]\n", kel)
		for _, s := range rubrik.SumbuKelompok(kel) {
			p := h.Kasus.Penilaian[s.Kode]
			fmt.Fprintf(w, "  %-13s %d/%d  %s\n", s.Kode, p.Skor, rubrik.SkorMaks, p.Alasan)
		}
	}
	fmt.Fprintf(w, "\nKeterlibatan %.2f, ketersediaan %.2f (skala 0..4)\n", h.Keterlibatan, h.Ketersediaan)
	fmt.Fprintf(w, "Indeks %+.2f: %s\n%s\n", h.Indeks, h.Golongan, garis(h.Indeks))
}

func cetakBanding(w io.Writer, p rubrik.Perbandingan) {
	fmt.Fprintf(w, "%s (%+.2f) menuju %s (%+.2f)\n", p.Fokal.Kasus.Nama, p.Fokal.Indeks, p.Lawan.Kasus.Nama, p.Lawan.Indeks)
	cetakSelisih(w, "\nYang didapat", p.Didapat)
	cetakSelisih(w, "\nYang tergeser", p.Tergeser)
	var bergerak []rubrik.Selisih
	for _, s := range p.Lainnya {
		if s.Beda != 0 {
			bergerak = append(bergerak, s)
		}
	}
	cetakSelisih(w, "\nBergerak berlawanan dengan dugaan", bergerak)
}

func cetakSelisih(w io.Writer, judul string, xs []rubrik.Selisih) {
	if len(xs) == 0 {
		return
	}
	fmt.Fprintf(w, "%s:\n", judul)
	for _, s := range xs {
		fmt.Fprintf(w, "  %s %d -> %d: %s\n", s.Sumbu.Nama, s.Fokal.Skor, s.Lawan.Skor, s.Lawan.Alasan)
	}
}

func cetakKepekaan(w io.Writer, daftar []rubrik.Kasus) {
	pasangan := kasus.Pasangan(daftar)
	rentang, kp := rubrik.Kepekaan(daftar, pasangan)
	fmt.Fprintf(w, "Bobot tiap sumbu 0.5, 1, atau 2: %d kombinasi.\n\n", kp[0].JumlahBobot)
	fmt.Fprintln(w, "Pasangan (urutan bertahan, titik balik dalam poin skor):")
	for _, p := range kp {
		fmt.Fprintf(w, "  %-17s -> %-17s %5.1f%%  %d poin\n", p.Fokal.ID, p.Lawan.ID,
			100*float64(p.Bertahan)/float64(p.JumlahBobot), rubrik.TitikBalik(p.Fokal, p.Lawan))
	}
	fmt.Fprintln(w, "\nKasus (rentang indeks, golongan tetap):")
	for _, r := range rentang {
		fmt.Fprintf(w, "  %-17s %+.2f .. %+.2f  %5.1f%%\n", r.Kasus.ID, r.Min, r.Maks,
			100*float64(r.GolonganTetap)/float64(r.JumlahBobot))
	}
}

func cetakAntarpenilai(w io.Writer, rs []penilai.Ringkasan) {
	if len(rs) == 0 {
		fmt.Fprintln(w, "Belum ada lembar penilai lain. Lihat penilaian/PETUNJUK.md.")
		return
	}
	fmt.Fprintf(w, "%-14s %6s %13s %14s %16s\n", "PENILAI", "KASUS", "SELISIH RATA", "BEDA >=2 POIN", "URUTAN PASANGAN")
	for _, r := range rs {
		fmt.Fprintf(w, "%-14s %6d %13.2f %8d/%-5d %10d/%d sama\n", r.Nama, r.Kasus, r.SelisihRata, r.JauhBerbeda, r.Sumbu, r.PasanganSama, r.PasanganDinilai)
	}
}
