// Peningkatan bertahap: seluruh data sudah ada di HTML. Skrip ini menambah
// navigasi aktif, telemetri spektrum, sakelar sumbu, penyaringan, penyalinan,
// dan kalkulator.
(function () {
  "use strict";

  var data = JSON.parse(document.getElementById("data-rubrik").textContent);
  var el = function (id) { return document.getElementById(id); };
  var semua = function (pemilih, akar) {
    return Array.prototype.slice.call((akar || document).querySelectorAll(pemilih));
  };
  // Pembulatan setengah-ke-genap menyamai format "%+.2f" pada keluaran Go.
  var duaDesimal = new Intl.NumberFormat("en-US", {
    minimumFractionDigits: 2, maximumFractionDigits: 2,
    signDisplay: "always", roundingMode: "halfEven", useGrouping: false
  });
  var angka = function (x) { return duaDesimal.format(x); };
  var persen = function (x) { return (100 * x).toFixed(1) + "%"; };
  var namaKlas = { praktik_fokal: "Praktik Fokal", perangkat: "Perangkat", kasus_batas: "Kasus Batas/Ambigu" };

  var sumbu = {};
  data.sumbu.forEach(function (s, i) { sumbu[s.kode] = { nama: s.nama, kode: "S" + (i + 1), kelompok: s.kelompok }; });
  var kasus = {};
  data.kasus.forEach(function (k) { kasus[k.id] = k; });
  var daftarSumbu = function (kode) {
    return kode.length ? kode.map(function (k) { return sumbu[k].kode + " " + sumbu[k].nama; }).join(", ") : "tidak ada";
  };

  semua(".perlu-skrip").forEach(function (n) { n.hidden = false; });

  // Salin ke papan klip; cadangan untuk halaman yang dibuka dari berkas lokal.
  function salin(teks, tombol) {
    var label = tombol.getAttribute("data-label") || tombol.textContent;
    tombol.setAttribute("data-label", label);
    function lapor(berhasil) {
      tombol.textContent = berhasil ? "Tersalin" : "Gagal menyalin";
      el("umumkan").textContent = tombol.textContent;
      setTimeout(function () { tombol.textContent = label; }, 1800);
    }
    function cadangan() {
      var area = document.createElement("textarea");
      area.value = teks;
      area.setAttribute("readonly", "");
      area.className = "sr";
      document.body.appendChild(area);
      area.select();
      var berhasil = false;
      try { berhasil = document.execCommand("copy"); } catch (e) { berhasil = false; }
      document.body.removeChild(area);
      tombol.focus();
      lapor(berhasil);
    }
    if (navigator.clipboard && window.isSecureContext) {
      navigator.clipboard.writeText(teks).then(function () { lapor(true); }, cadangan);
    } else {
      cadangan();
    }
  }

  // Bilah perintah dan penanda bagian aktif.
  var bilah = el("bilah"), navigasi = el("navigasi");
  var tautan = semua("a", navigasi);
  var aktif = null;

  function ukurBilah() {
    document.documentElement.style.setProperty("--bilah", bilah.offsetHeight + "px");
  }

  function pantau() {
    var batas = bilah.offsetHeight + 80, pilih = null;
    tautan.forEach(function (a) {
      if (el(a.hash.slice(1)).getBoundingClientRect().top <= batas) { pilih = a; }
    });
    if (window.innerHeight + window.scrollY >= document.documentElement.scrollHeight - 2) {
      pilih = tautan[tautan.length - 1];
    }
    if (pilih === aktif) { return; }
    aktif = pilih;
    tautan.forEach(function (a) { a.setAttribute("aria-current", String(a === pilih)); });
    if (pilih) { navigasi.scrollLeft = pilih.offsetLeft - navigasi.offsetLeft - 16; }
  }

  window.addEventListener("scroll", pantau, { passive: true });
  window.addEventListener("resize", function () { ukurBilah(); pantau(); });
  ukurBilah();
  pantau();

  // Instrumen spektrum dan telemetri.
  var titik = semua(".titik a");
  var terpilih = 0;

  function pilih(i, fokus) {
    terpilih = (i + titik.length) % titik.length;
    var k = kasus[titik[terpilih].getAttribute("data-id")];
    titik.forEach(function (t, j) {
      t.setAttribute("aria-current", String(j === terpilih));
      t.tabIndex = j === terpilih ? 0 : -1;
    });
    el("tel-nama").textContent = k.nama;
    el("tel-indeks").textContent = angka(k.indeks);
    el("tel-klas").textContent = namaKlas[k.klasifikasi];
    el("tel-golongan").textContent = k.golongan;
    el("tel-penentu").textContent = daftarSumbu(k.sumbu_penentu_golongan);
    el("tel-bedah").setAttribute("href", "#kasus-" + k.id);
    if (fokus) { titik[terpilih].focus(); }
  }

  titik.forEach(function (t, i) {
    t.addEventListener("mouseenter", function () { pilih(i); });
    t.addEventListener("focus", function () { if (i !== terpilih) { pilih(i); } });
    t.addEventListener("click", function (e) { e.preventDefault(); pilih(i); });
  });
  el("instrumen").addEventListener("keydown", function (e) {
    if (e.key !== "ArrowLeft" && e.key !== "ArrowRight") { return; }
    e.preventDefault();
    pilih(terpilih + (e.key === "ArrowRight" ? 1 : -1), e.target.hasAttribute("data-id"));
  });
  el("tel-mundur").addEventListener("click", function () { pilih(terpilih - 1); });
  el("tel-maju").addEventListener("click", function () { pilih(terpilih + 1); });
  pilih(0);

  // Penyaringan dan pencarian kartu kasus.
  var saringan = "";
  var cari = el("cari");
  var kartu = semua("article.kasus");
  var teksKasus = {};
  data.kasus.forEach(function (k) {
    var alasan = k.skor.map(function (s) {
      return s.mentah.map(function (m) { return m.alasan; }).join(" ");
    }).join(" ");
    teksKasus["kasus-" + k.id] = (k.nama + " " + k.kisah + " " + alasan).toLowerCase();
  });

  function saring() {
    var q = cari.value.trim().toLowerCase(), tampil = 0;
    kartu.forEach(function (a) {
      var cocok = (saringan === "" || a.getAttribute("data-klasifikasi") === saringan) &&
        (q === "" || teksKasus[a.id].indexOf(q) !== -1);
      a.hidden = !cocok;
      if (cocok) { tampil++; }
    });
    semua("[data-saring]").forEach(function (t) {
      t.setAttribute("aria-pressed", String(t.getAttribute("data-saring") === saringan));
    });
    el("jumlah-tampil").textContent = tampil + " dari " + kartu.length + " kasus";
    el("kosong").hidden = tampil > 0;
  }

  semua("[data-saring]").forEach(function (tombol) {
    tombol.addEventListener("click", function () { saringan = tombol.getAttribute("data-saring"); saring(); });
  });
  cari.addEventListener("input", saring);
  saring();

  // Tautan ke kartu yang sedang tersembunyi membuka saringan lebih dulu.
  document.addEventListener("click", function (e) {
    var a = e.target.closest ? e.target.closest('a[href^="#kasus-"]') : null;
    if (!a || a.hasAttribute("data-id")) { return; }
    var tujuan = el(a.getAttribute("href").slice(1));
    if (tujuan && tujuan.hidden) { saringan = ""; cari.value = ""; saring(); }
  });

  semua("[data-salin]").forEach(function (tombol) {
    tombol.addEventListener("click", function () {
      salin(JSON.stringify({
        versi: data.versi, lisensi: data.lisensi, repositori: data.repositori,
        kasus: kasus[tombol.getAttribute("data-salin")]
      }, null, 2), tombol);
    });
  });

  // Sakelar buang satu sumbu: urutkan ulang tabel dan tandai pergeseran.
  var badan = document.querySelector("#tabel-peringkat tbody");
  var baris = semua("tr", badan);
  var teksAsli = baris.map(function (tr) { return tr.querySelector(".indeks").textContent; });

  function lepas(kode) {
    var pindah = 0;
    var urut = baris.map(function (tr, asal) {
      var sel = kode ? tr.querySelector('td[data-sumbu="' + kode + '"]') : tr;
      var kini = Number(sel.getAttribute("data-peringkat"));
      var indeks = Number(sel.getAttribute("data-indeks"));
      var semula = Number(tr.getAttribute("data-peringkat"));
      var geser = semula - kini;
      if (geser !== 0) { pindah++; }

      tr.querySelector(".peringkat").textContent = kini;
      var ubah = tr.querySelector(".ubah");
      ubah.textContent = geser > 0 ? "▲ +" + geser : geser < 0 ? "▼ " + geser : "=";
      ubah.className = "ubah" + (geser > 0 ? " naik" : geser < 0 ? " turun" : "");
      tr.querySelector(".indeks").textContent = kode ? angka(indeks) : teksAsli[asal];
      var batang = tr.querySelector(".diverging i");
      batang.className = indeks < 0 ? "negatif" : "positif";
      batang.style.left = 50 + Math.min(indeks, 0) * 50 + "%";
      batang.style.width = Math.abs(indeks) * 50 + "%";

      var k = el("kasus-" + tr.getAttribute("data-id"));
      k.querySelector(".dampak").textContent = !kode ? "" :
        "Tanpa " + sumbu[kode].kode + " " + sumbu[kode].nama + ": indeks " + angka(indeks) + ", peringkat " + kini +
        " (semula " + semula + ")" + (sel.classList.contains("berubah") ? ". " + sel.title + "." : ".");
      semua("[data-sumbu]", k).forEach(function (n) {
        n.classList.toggle("dilepas", n.getAttribute("data-sumbu") === kode);
      });
      return { tr: tr, indeks: indeks, asal: asal };
    });
    urut.sort(function (a, b) { return a.indeks - b.indeks || a.asal - b.asal; });
    urut.forEach(function (u) { badan.appendChild(u.tr); });

    semua("#tabel-peringkat [data-sumbu]").forEach(function (n) {
      n.classList.toggle("aktif", n.getAttribute("data-sumbu") === kode);
    });
    semua("[data-lepas]").forEach(function (t) {
      t.setAttribute("aria-pressed", String(t.getAttribute("data-lepas") === kode));
    });
    el("ringkas-lepas").textContent = kode
      ? "Tanpa " + sumbu[kode].kode + " " + sumbu[kode].nama + ": " + pindah + " dari " + baris.length + " kasus berpindah peringkat."
      : "Seluruh delapan sumbu dipakai.";
  }

  semua("[data-lepas]").forEach(function (t) {
    t.addEventListener("click", function () { lepas(t.getAttribute("data-lepas")); });
  });
  lepas("");

  // Kalkulator: perhitungan yang sama dengan paket rubrik.
  var form = el("form-kalkulator");
  var maks = data.skala.maks;
  var sumber = "Isian manual";
  var ringkasan = "";

  // Penggeser bernilai -2..+2: negatif ke arah praktik fokal.
  function keSkor(kode, v) { return sumbu[kode].kelompok === "ketersediaan" ? v + 2 : 2 - v; }
  function keGeser(kode, skor) { return sumbu[kode].kelompok === "ketersediaan" ? skor - 2 : 2 - skor; }

  function indeks(skor, bobot) {
    var jumlah = {}, total = {};
    data.sumbu.forEach(function (s) {
      var w = s.kode in bobot ? bobot[s.kode] : 1;
      jumlah[s.kelompok] = (jumlah[s.kelompok] || 0) + w * skor[s.kode];
      total[s.kelompok] = (total[s.kelompok] || 0) + w;
    });
    return (jumlah.ketersediaan / total.ketersediaan - jumlah.keterlibatan / total.keterlibatan) / maks;
  }

  function golongan(x) {
    var g = data.golongan.filter(function (g) {
      return x < g.batas_atas || (g.batas_atas_inklusif && x <= g.batas_atas);
    });
    return (g[0] || data.golongan[data.golongan.length - 1]).nama;
  }

  // Bagian kombinasi bobot (0,5; 1; 2 per sumbu) yang mempertahankan golongan.
  function golonganTetap(skor, bawaan) {
    var pilihan = [0.5, 1, 2], n = data.sumbu.length, total = Math.pow(pilihan.length, n), tetap = 0;
    for (var c = 0; c < total; c++) {
      var bobot = {}, sisa = c;
      for (var i = 0; i < n; i++) {
        bobot[data.sumbu[i].kode] = pilihan[sisa % pilihan.length];
        sisa = Math.floor(sisa / pilihan.length);
      }
      if (golongan(indeks(skor, bobot)) === bawaan) { tetap++; }
    }
    return tetap / total;
  }

  function hitung() {
    var skor = {}, baris = [];
    data.sumbu.forEach(function (s) {
      var v = Number(form.elements.namedItem(s.kode).value);
      skor[s.kode] = keSkor(s.kode, v);
      form.querySelector('output[data-untuk="' + s.kode + '"]').textContent = angka(v / 2) + " · skor " + skor[s.kode] + "/" + maks;
      baris.push(sumbu[s.kode].kode + " " + s.nama + ": skor " + skor[s.kode] + "/" + maks + " (posisi " + angka(v / 2) + ")");
    });
    var x = indeks(skor, {});
    var g = golongan(x);
    var tetap = golonganTetap(skor, g);
    var klas = g === "di tengah" || tetap < data.ambang_stabil ? "kasus_batas" : x < 0 ? "praktik_fokal" : "perangkat";
    var rata = function (kel) {
      var s = data.sumbu.filter(function (s) { return s.kelompok === kel; });
      return s.reduce(function (a, b) { return a + skor[b.kode]; }, 0) / s.length;
    };

    var penentu = [];
    var tubuh = el("hasil-buang");
    tubuh.textContent = "";
    data.sumbu.forEach(function (s) {
      var bobot = {};
      bobot[s.kode] = 0;
      var y = indeks(skor, bobot);
      var gy = golongan(y);
      if (gy !== g) { penentu.push(s.kode); }
      var tr = tubuh.insertRow();
      tr.insertCell().textContent = sumbu[s.kode].kode + " " + s.nama;
      var sel = tr.insertCell();
      sel.className = "mono";
      sel.textContent = angka(y);
      tr.insertCell().textContent = gy === g ? gy : gy + " (berubah)";
    });

    // Pembacaan ringkas yang menempel di layar sempit, saat panel hasil tergulir.
    document.querySelector(".intip").textContent = angka(x) + " · " + g + " · " + namaKlas[klas];
    el("hasil-sumber").textContent = sumber;
    el("hasil-indeks").textContent = angka(x);
    el("hasil-jarum").style.left = (x + 1) * 50 + "%";
    el("hasil-klasifikasi").textContent = namaKlas[klas];
    el("hasil-golongan").textContent = g;
    el("hasil-libat").textContent = rata("keterlibatan").toFixed(2);
    el("hasil-sedia").textContent = rata("ketersediaan").toFixed(2);
    el("hasil-tetap").textContent = persen(tetap);
    el("hasil-penentu").textContent = daftarSumbu(penentu);

    ringkasan = ["Alat atau Perangkat v" + data.versi + ": ringkasan skor", sumber].concat(baris, [
      "Indeks: " + angka(x),
      "Golongan: " + g,
      "Klasifikasi: " + namaKlas[klas],
      "Sumbu penentu: " + daftarSumbu(penentu),
      data.repositori + " (" + data.lisensi + ")"
    ]).join("\n");
  }

  el("contoh").addEventListener("change", function (e) {
    var k = kasus[e.target.value];
    if (!k) { return; }
    k.skor.forEach(function (s) {
      // Skor pertama adalah skor penyusun.
      form.elements.namedItem(s.sumbu).value = keGeser(s.sumbu, s.mentah[0].skor);
    });
    sumber = "Dimuat dari: " + k.nama;
    e.target.value = "";
    hitung();
  });
  el("reset").addEventListener("click", function () {
    data.sumbu.forEach(function (s) { form.elements.namedItem(s.kode).value = 0; });
    sumber = "Isian manual";
    hitung();
  });
  el("salin-ringkasan").addEventListener("click", function (e) { salin(ringkasan, e.currentTarget); });
  form.addEventListener("input", function () { sumber = "Isian manual"; hitung(); });
  form.addEventListener("submit", function (e) { e.preventDefault(); });
  hitung();
})();
