# Alat atau Perangkat: menimbang benda fokal dengan rubrik terbuka

![tests](https://github.com/badaruddin-arete/alat-atau-perangkat/actions/workflows/tests.yml/badge.svg) [![DOI](https://zenodo.org/badge/DOI/10.5281/zenodo.25048787.svg)](https://doi.org/10.5281/zenodo.25048787)

Pertanyaan penelitian: apa yang tergeser ketika sebuah praktik dibuat lebih mudah, dan dapatkah pergeseran itu dinilai secara terbuka tanpa mengklaim objektivitas?

Program Go ini menilai dua belas praktik sehari-hari fiktif, misalnya kopi tubruk di teras dan kopi kapsul di meja kantor, pada delapan sumbu. Keluarannya adalah posisi tiap praktik di antara **praktik fokal** dan **perangkat**, daftar "didapat" dan "tergeser" untuk setiap pasangan, serta uji ketahanan kesimpulan terhadap perubahan bobot, skor, dan sumbu. Setiap skor disertai alasan tertulis.

Laporan lengkap: [docs/laporan.md](docs/laporan.md).

![Peta spektrum dari praktik fokal sampai perangkat dengan dua belas kasus, empat sumbu di tiap kutub, dan kasus batas](docs/spektrum-perangkat-fokal.png)

## Gagasan

Albert Borgmann, dalam *Technology and the Character of Contemporary Life* (1984), membedakan dua pola hubungan dengan benda:

- **Benda dan praktik fokal** (*focal things and practices*) menuntut keterlibatan. Perapian atau tungku harus dinyalakan dan dijaga, sekaligus mengumpulkan orang serta membuat musim dan bahan bakar terasa.
- **Perangkat** (*devices*) menyediakan hasil, misalnya kehangatan, sebagai komoditas, sementara mesin yang menghasilkannya tersembunyi. Hasil diperoleh tanpa keterlibatan dengan dunianya. Borgmann menyebut pola ini *device paradigm*.

Kritik Borgmann tidak berupa penolakan atas perangkat. Yang dipersoalkan adalah apa yang tergeser ketika pola perangkat menjadi cara utama menjalani hidup. Karena itu rubrik ini tidak memberi nilai "baik" atau "buruk", melainkan memisahkan manfaat kemudahan dari biayanya.

Philip Brey (1997) menerapkan analisis ketersediaan Borgmann pada media informasi dan komunikasi, lalu mencatat bahwa analisis tersebut belum menjelaskan mengapa komoditas itu begitu diinginkan. Brey melengkapinya dengan penjelasan tentang individu modern. Perluasan Brey tersebut tidak dioperasionalkan dalam rubrik ini.

## Sumbu rubrik

Setiap sumbu diberi skor 0 sampai 4, dan setiap skor wajib disertai alasan.

| Kelompok | Kode | Pertanyaan |
|---|---|---|
| Keterlibatan | `tubuh` | Seberapa banyak tangan, indra, dan tenaga yang dituntut? |
| Keterlibatan | `keterampilan` | Seberapa banyak kecakapan yang perlu dilatih dan bisa tumbuh? |
| Keterlibatan | `keterlihatan` | Seberapa terlihat bahan, asal-usul, dan cara kerjanya bagi pelaku? |
| Keterlibatan | `kebersamaan` | Seberapa jauh praktik ini mengumpulkan orang atau membentuk kebiasaan bersama? |
| Ketersediaan | `instan` | Seberapa cepat hasilnya tersedia sejak diinginkan? |
| Ketersediaan | `di_mana_saja` | Seberapa lepas hasilnya dari tempat, musim, dan keadaan tertentu? |
| Ketersediaan | `aman` | Seberapa kecil risiko gagal, kotor, atau celaka bagi pemakai? |
| Ketersediaan | `mudah` | Seberapa sedikit usaha dan perhatian yang diperlukan? |

Empat sumbu ketersediaan mengikuti rumusan "instantaneous, ubiquitous, safe, and easy": instan, di mana saja, aman, dan mudah. Rumusan ini dikutip Brey (1997) dengan penunjukan halaman 41 buku Borgmann; kutipan dan nomor halaman tersebut belum dicocokkan ke teks asli. Empat sumbu keterlibatan adalah operasionalisasi penyusun atas gambaran tentang benda fokal, bukan daftar dari Borgmann.

## Kasus fiktif

Enam pasangan, seluruhnya dengan tokoh dan tempat rekaan. Dua di antaranya adalah **pasangan penguji**: ditulis belakangan, setelah empat pasangan pertama terbukti terlalu mendukung rubrik, dengan sisi perangkat yang dapat menambah kebersamaan.

| Sisi fokal | Sisi perangkat | Jenis |
|---|---|---|
| Kopi tubruk di teras | Kopi kapsul di meja kantor | biasa |
| Tungku kayu di dapur | Pemanas ruangan listrik | biasa |
| Surat tulisan tangan | Pesan instan di grup keluarga | biasa |
| Kebun sayur di pekarangan | Belanja sayur lewat aplikasi | biasa |
| Menanak nasi di dandang | Penanak nasi listrik | penguji |
| Kartu pos dari perantauan | Panggilan video keluarga | penguji |

Sebuah uji memastikan setiap pasangan penguji menaikkan sedikitnya satu sumbu keterlibatan di sisi perangkat.

## Hasil

### Empat pasangan biasa

Dengan bobot bawaan, keempat sisi fokal berada antara −0,81 dan −0,38, dan keempat sisi perangkat antara +0,75 dan +0,88. Urutan keempatnya bertahan di semua 6561 kombinasi bobot (setiap sumbu diberi bobot 0,5, 1, atau 2). Titik baliknya, yaitu jumlah perubahan skor satu poin yang diperlukan untuk menghapus selisih urutan, adalah 19 sampai 27 poin, sedangkan satu pasangan hanya memiliki 16 skor.

Ketegasan ini **tidak** membuktikan bahwa rubriknya kuat. Dari 32 perbandingan sumbu dalam empat pasangan tersebut, tidak satu pun bergerak berlawanan dengan dugaan. Hal itu mengindikasikan bahwa kasus ditulis oleh orang yang sama dengan perancang sumbu.

### Dua pasangan penguji

- **Kebersamaan dapat naik.** Penanak nasi listrik membebaskan pemasak untuk ikut makan bersama (kebersamaan 1 → 2). Panggilan video mengumpulkan seluruh keluarga setiap Minggu malam (1 → 3). Keduanya dilaporkan pada baris "berlawanan dugaan".
- **Cara lama tidak selalu fokal.** Kartu pos berada di +0,06, "di tengah".
- **Dari sisi keterlibatan saja, kartu pos dan panggilan video seri** (rata-rata keduanya 1,25). Seluruh selisih indeks berasal dari sisi ketersediaan.
- **Urutan tetap bertahan**, tetapi jauh lebih tipis. Titik baliknya 8 poin (kartu pos) dan 13 poin (nasi). Golongan penanak nasi listrik hanya tetap pada 52,6% kombinasi bobot.

### Temuan utama

Rubrik ini memiliki bias bawaan. Empat sumbu ketersediaan hampir selalu menguntungkan sisi perangkat karena demikianlah perangkat didefinisikan. Akibatnya, kenaikan kebersamaan pada satu atau dua sumbu jarang cukup untuk membalik indeks. Dengan kata lain, **indeks tunggal mengukur seberapa "perangkat" suatu praktik, bukan apa yang hilang**. Pertanyaan kedua dijawab oleh daftar "didapat", "tergeser", dan "berlawanan dugaan" pada tiap pasangan.

### Uji lain

- **Buang satu sumbu, urutan pasangan.** Tidak ada pasangan yang urutannya bergantung pada satu sumbu saja.
- **Buang satu sumbu, golongan kasus.** Golongan sebagian kasus berubah ketika satu sumbu dilepas. Situs menandai sumbu penentu untuk tiap kasus.
- **Median.** Skor 0 sampai 4 merupakan peringkat. Dengan median, urutan keenam pasangan tetap sama.
- **Antarpenilai.** Mekanismenya tersedia (`go run . antarpenilai`, lihat [penilaian/PETUNJUK.md](penilaian/PETUNJUK.md)), tetapi belum ada lembar dari penilai lain.

## Situs dan dataset

```bash
go run . situs
```

Perintah ini membangun dua artefak di `_site/`:

- `index.html`: halaman mandiri berisi rubrik, peringkat, uji buang satu sumbu, eksplorator kasus, perbandingan pasangan, dan kalkulator. Seluruh data terbaca tanpa JavaScript; telemetri spektrum, penyaringan dan pencarian, sakelar sumbu, tombol salin, serta kalkulator memerlukan JavaScript.
- `alat-atau-perangkat.json`: dataset versi 1.0.0 (CC BY 4.0) berisi definisi sumbu, kasus, skor mentah dan agregat, serta hasil uji kepekaan.

Klasifikasi pada situs: **Kasus Batas/Ambigu** adalah kasus bergolongan "di tengah" atau yang golongannya bertahan pada kurang dari 80% kombinasi bobot; selebihnya **Praktik Fokal** (indeks negatif) atau **Perangkat** (indeks positif). Ambang 80% merupakan pilihan penyusun.

![Alur pemrosesan dari rubrik dan lembar penilai menuju agregasi, uji kepekaan, laporan, dan situs](docs/arsitektur-evaluasi-rubrik.png)

## Keputusan desain

| Keputusan | Alasan |
|---|---|
| Ditulis dalam Go, hanya pustaka standar | Pengujian bawaan (`go test`), tanpa ketergantungan luar. |
| Skala 0 sampai 4 | Skala pendek memaksa setiap angka dapat dibela dengan satu kalimat; skala 0 sampai 100 memberi kesan presisi palsu. |
| Skor tanpa alasan ditolak | Penilaian harus dapat dibaca dan dibantah. |
| Bidang JSON yang tidak dikenal ditolak | Tidak ada bobot atau penyesuaian tersembunyi di data kasus. |
| Indeks = (rata ketersediaan − rata keterlibatan) / 4 | Satu angka dari −1 sampai +1, dengan kedua rata-rata tetap ditampilkan. |
| Ambang golongan −0,5, −0,15, 0,15, 0,5 | Pilihan penyusun untuk penamaan kasar, bukan batas alami. |
| Kasus selalu berpasangan | Perangkat dibaca sebagai pengganti sesuatu; pasangan menjawab apa yang didapat dan apa yang tergeser. |
| Sumbu yang bergerak berlawanan arah dilaporkan terpisah | Hasil di luar dugaan tidak disembunyikan. |
| Uji bobot menyeluruh (6561 kombinasi) | Seluruh kombinasi dapat dihitung dan hasilnya deterministik. |
| Titik balik dalam poin skor | Lebih mudah dipahami daripada selisih indeks. |
| `docs/laporan.md` dibuat program dan diuji | Uji gagal bila laporan berbeda dari keluaran program. |
| Pasangan penguji ditambahkan dan ditandai | Pembaca dapat melihat perubahan hasil ketika kasus sengaja dibuat sulit. |
| Lembar penilai tidak memuat skor penyusun | Penilai lain tidak terpancing angka yang sudah ada. |
| Nama samaran pada berkas penilai | Tidak ada data pribadi yang disimpan. |
| Kasus ditanam ke program (`go:embed`) | Program berjalan dari satu berkas. |
| Situs tanpa sumber luar dan tanpa cap waktu | Hasil bangunan dapat diulang byte demi byte dan terbaca luring. |

## Menjalankan

Memerlukan Go 1.23 atau lebih baru.

```bash
go run . daftar                # semua kasus, urut dari paling fokal
go run . nilai kopi-tubruk     # rincian skor dan alasan
go run . banding kopi-tubruk   # apa yang didapat dan apa yang tergeser
go run . kepekaan              # uji bobot dan titik balik
go run . laporan               # laporan lengkap dalam Markdown
go run . lembar                # lembar isian kosong untuk penilai lain
go run . antarpenilai          # bandingkan penilai lain dengan penyusun
go run . sumbu                 # delapan sumbu rubrik
go run . situs                 # bangun situs dan dataset ke _site/
go test ./...                  # jalankan semua uji
```

Contoh keluaran `go run . daftar`:

```
ID                 INDEKS  GOLONGAN             SPEKTRUM
tungku-kayu         -0.81  benda fokal          fokal [--o------------------] perangkat
kebun-pekarangan    -0.69  benda fokal          fokal [---o-----------------] perangkat
kopi-tubruk         -0.44  condong benda fokal  fokal [------o--------------] perangkat
surat-tangan        -0.38  condong benda fokal  fokal [------o--------------] perangkat
nasi-dandang        -0.31  condong benda fokal  fokal [-------o-------------] perangkat
kartu-pos           +0.06  di tengah            fokal [-----------o---------] perangkat
nasi-listrik        +0.50  perangkat            fokal [---------------o-----] perangkat
panggilan-video     +0.56  perangkat            fokal [----------------o----] perangkat
sayur-aplikasi      +0.75  perangkat            fokal [------------------o--] perangkat
pesan-instan        +0.81  perangkat            fokal [------------------o--] perangkat
kopi-kapsul         +0.88  perangkat            fokal [-------------------o-] perangkat
pemanas-listrik     +0.88  perangkat            fokal [-------------------o-] perangkat
```

## Susunan kode

| Paket | Isi |
|---|---|
| `rubrik` | Sumbu, data kasus dan validasinya, indeks, perbandingan pasangan, uji kepekaan, titik balik, buang satu sumbu, indeks median |
| `kasus` | Dua belas kasus JSON yang ditanam ke program, pemeriksaan pasangan |
| `penilai` | Lembar isian, pembacaan skor penilai lain, perbandingan dengan penyusun |
| `laporan` | Penyusun `docs/laporan.md` |
| `situs` | Dataset JSON dan halaman statis |
| `main` | Perintah baris perintah |

GitHub Actions menjalankan `gofmt`, `go vet`, dan `go test -race`, lalu menerbitkan `_site/` ke GitHub Pages pada setiap dorongan ke `main`.

## Keterbatasan

- **Status data.** Seluruh kasus fiktif. Skor merupakan **korpus uji kalibrasi rubrik / simulasi analitis**, bukan survei panel manusia empiris.
- **Belum ada data antarpenilai.** Hanya tersedia skor penyusun. Median per sumbu sama dengan skor penyusun dan rentang antarpenilai tidak tersedia, sehingga reliabilitas antarpenilai belum diketahui.
- **Penyusun kasus sama dengan perancang rubrik.** Pasangan penguji mengurangi masalah ini, tetapi tidak menghapusnya.
- **Ironi rubrik.** Mengubah keterlibatan menjadi angka merupakan langkah yang berpola perangkat: penilaian menjadi cepat dibaca, sementara pengalaman di balik angka tersembunyi. Rubrik ini membuat penilaian terbuka dan dapat dibantah, bukan objektif.
- **Indeks tunggal condong ke perangkat secara bawaan.** Lihat Temuan utama.
- **Uji kepekaan tidak menguji kecukupan sumbu.** Aspek penting yang tidak tercakup tidak akan tertangkap.
- **Skala diperlakukan sebagai selang.** Rata-rata mengandaikan jarak 1 ke 2 setara dengan 3 ke 4. Indeks median disertakan sebagai pembanding.
- **Perpindahan konteks.** Contoh Borgmann (perapian, jamuan keluarga) berasal dari kehidupan Amerika. Pemindahannya ke tungku dan kopi tubruk adalah tafsiran penyusun.
- **Rujukan belum dicocokkan ke buku.** Rumusan empat ciri ketersediaan dan halaman 41 bersumber dari kutipan Brey (1997). Uraian tentang benda fokal dan *device paradigm* bersandar pada pemahaman atas karya tersebut dan pembahasan sekunder, bukan kutipan.
- Program ini bukan alat untuk menilai kehidupan orang sungguhan.

## Rujukan

- Borgmann, Albert. 1984. *Technology and the Character of Contemporary Life: A Philosophical Inquiry*. Chicago: University of Chicago Press. (Belum dicocokkan langsung.)
- Brey, Philip. 1997. "New Media and the Quality of Life." *Society for Philosophy and Technology* 3 (1). https://scholar.lib.vt.edu/ejournals/SPT/v3n1/brey.html

## Sitasi

Metadata sitasi tersedia di [CITATION.cff](CITATION.cff) dan [codemeta.json](codemeta.json). GitHub menampilkannya melalui tombol "Cite this repository".

## Lisensi

Proyek ini berlisensi ganda. Rincian lengkap ada di [LICENSE](LICENSE).

| Bagian | Lisensi |
|---|---|
| Kode sumber Go dan pengujian (`*.go`, `go.mod`), aset halaman di `situs/`, alur kerja di `.github/` | MIT |
| Rubrik, korpus kasus, data penilaian, laporan, dan dataset JSON (`rubrik/`, `kasus/`, `penilai/`, `penilaian/`, `laporan/`, `docs/`) | CC BY 4.0 |

Berkas `.go` di folder mana pun, termasuk `rubrik/`, `kasus/`, `penilai/`, dan `laporan/`, tunduk pada lisensi MIT.
