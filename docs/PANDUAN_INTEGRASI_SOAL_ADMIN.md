# Panduan Integrasi Upload Soal di Aplikasi Administrasi Sekolah

Panduan ini untuk developer **aplikasi administrasi sekolah** (Laravel + MySQL, `apps.smkn2semarang.sch.id`) yang akan membuat fitur agar bapak/ibu guru bisa menulis soal ujian langsung di aplikasi administrasi.

Ruang lingkup:
- Aplikasi administrasi **hanya menyimpan soal dan kunci jawaban**, lalu mengekspornya ke file Excel.
- Pengerjaan ujian, pengacakan, dan penilaian **seluruhnya** dilakukan di aplikasi ujian (backend ini). Aplikasi administrasi tidak perlu menghitung nilai.

Ikuti bagian-bagian di bawah secara berurutan. Format yang tertulis di sini harus diikuti persis, karena aplikasi ujian memvalidasinya saat import.

---

## Daftar Isi

1. [Gambaran Alur](#1-gambaran-alur)
2. [Aturan 3 Jenis Soal](#2-aturan-3-jenis-soal)
3. [Desain Tabel (MySQL + Migration Laravel)](#3-desain-tabel-mysql--migration-laravel)
4. [Penyimpanan Gambar](#4-penyimpanan-gambar)
5. [Form Input untuk Guru](#5-form-input-untuk-guru)
6. [Validasi di Laravel](#6-validasi-di-laravel)
7. [Export ke Excel](#7-export-ke-excel)
8. [Import di Aplikasi Ujian](#8-import-di-aplikasi-ujian)
9. [Hal yang Perlu Diperhatikan](#9-hal-yang-perlu-diperhatikan)
10. [Checklist dan Kasus Uji](#10-checklist-dan-kasus-uji)

---

## 1. Gambaran Alur

```
 APLIKASI ADMINISTRASI (Laravel)                     APLIKASI UJIAN (Go, backend ini)
 ─────────────────────────────────                   ─────────────────────────────────
 [Guru] tulis soal + kunci + gambar
        │
        ▼
 Simpan ke MySQL (ujian_bank_soal, ujian_soal)
 Gambar → storage publik
   https://apps.smkn2semarang.sch.id/ujian/soal/{file}
        │
        ▼
 Tombol "Export untuk Ujian"  ──► file .xlsx ───────►  [Operator ujian]
                                                        1. Pilih/buat bank soal
                                                        2. POST /api/soal/import
                                                           (id_bank_soal + file)
                                                        3. Server mengunduh gambar dari
                                                           URL publik di atas → MinIO
                                                        4. Cek ringkasan import
```

Yang **harus** dibuat di aplikasi administrasi:
1. Dua tabel: bank soal dan soal (bagian 3).
2. Upload gambar ke folder publik (bagian 4).
3. Form input soal untuk guru, dengan 3 jenis soal (bagian 5 dan 6).
4. Export bank soal ke `.xlsx` dengan layout kolom yang tepat (bagian 7).

Yang **tidak perlu** dibuat: pengerjaan ujian, jadwal, penilaian, pengacakan soal/opsi.

---

## 2. Aturan 3 Jenis Soal

Kolom `jenis` berisi salah satu kode berikut (huruf kecil):

| `jenis` | Nama | Opsi yang dipakai | Format `kunci` | Contoh |
|---|---|---|---|---|
| `pg` | Pilihan Ganda | `opsi_a`–`opsi_e` | Tepat 1 huruf A–E | `C` |
| `pgk` | Pilihan Ganda Kompleks | `opsi_a`–`opsi_e` | Minimal 2 huruf **berbeda** A–E, urut abjad, tanpa pemisah | `AC`, `BDE` |
| `bs` | Benar/Salah | `opsi_a`, `opsi_b`, `opsi_c` = pernyataan 1, 2, 3 | Tepat 3 karakter, masing-masing `B` (Benar) atau `S` (Salah), sesuai urutan pernyataan | `BSB` |

Aturan tambahan:
- **pg**: huruf kunci harus menunjuk opsi yang ada isinya.
- **pgk**: setiap huruf di kunci **wajib** punya teks opsi atau gambar opsi. Contoh: kunci `AD` berarti opsi A dan opsi D harus terisi.
- **bs**: **wajib tepat 3 pernyataan** (opsi A, B, C semuanya terisi teks atau gambar). Opsi D dan E **tidak dipakai** dan harus dikosongkan.
- Soal tanpa `jenis` (kosong) dianggap `pg`.

Informasi penilaian (dihitung di aplikasi ujian, ditampilkan ke guru sebagai keterangan saja):

| Jenis | Poin maksimal | Cara penilaian |
|---|---|---|
| `pg` | 1 | Benar 1, salah 0 |
| `pgk` | 1 | 1 hanya jika **semua** pilihan peserta sama persis dengan kunci, selain itu 0 |
| `bs` | 2 | 3 pernyataan benar → 2, 2 benar → 1, 0–1 benar → 0 |

Nilai akhir peserta = total poin ÷ total poin maksimal × 100.

---

## 3. Desain Tabel (MySQL + Migration Laravel)

Nama kolom di tabel `ujian_soal` **sengaja disamakan** dengan tabel `soal` di aplikasi ujian, supaya proses export tinggal memetakan kolom 1:1.

### 3.1 Tabel `ujian_bank_soal`

Satu bank soal = satu paket soal untuk satu mapel (mis. "PAS Matematika X Ganjil 2026").

| Kolom | Tipe | Keterangan |
|---|---|---|
| `id` | bigint unsigned, PK | |
| `mapel_id` | bigint unsigned, FK, nullable | Sesuaikan dengan tabel mapel yang sudah ada di aplikasi administrasi |
| `guru_id` | bigint unsigned, FK → `users.id` | Guru pemilik bank soal |
| `nama_bank_soal` | varchar(255) | |
| `deskripsi` | text, nullable | |
| `status` | enum(`draft`, `final`), default `draft` | Hanya bank soal `final` yang boleh diekspor |
| `created_at`, `updated_at` | timestamp | |
| `deleted_at` | timestamp, nullable | Soft delete |

### 3.2 Tabel `ujian_soal`

| Kolom | Tipe | Keterangan |
|---|---|---|
| `id` | bigint unsigned, PK | |
| `bank_soal_id` | bigint unsigned, FK → `ujian_bank_soal.id` | |
| `no_soal` | int unsigned | Nomor urut dalam bank soal, mulai 1. **Unik per bank soal** |
| `jenis` | enum(`pg`, `pgk`, `bs`), default `pg` | |
| `soal` | longText | Teks soal, boleh HTML dari rich text editor |
| `opsi_a` … `opsi_e` | text, nullable | Untuk `bs`: `opsi_a`–`opsi_c` = pernyataan 1–3; `opsi_d`, `opsi_e` = NULL |
| `gambar_soal` | varchar(255), nullable | **Nama file saja** (lihat bagian 4) |
| `gambar_a` … `gambar_e` | varchar(255), nullable | Gambar per opsi/pernyataan |
| `kunci` | varchar(5) | Format sesuai bagian 2 (`C`, `AC`, `BSB`) |
| `created_at`, `updated_at` | timestamp | |
| `deleted_at` | timestamp, nullable | Soft delete |

Index unik: `(bank_soal_id, no_soal)`.

### 3.3 Migration Laravel

`database/migrations/2026_10_21_000001_create_ujian_bank_soal_table.php`

```php
<?php

use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;

return new class extends Migration {
    public function up(): void
    {
        Schema::create('ujian_bank_soal', function (Blueprint $table) {
            $table->id();
            $table->foreignId('mapel_id')->nullable()->constrained('mapel'); // sesuaikan nama tabel mapel
            $table->foreignId('guru_id')->constrained('users');
            $table->string('nama_bank_soal');
            $table->text('deskripsi')->nullable();
            $table->enum('status', ['draft', 'final'])->default('draft');
            $table->timestamps();
            $table->softDeletes();
        });
    }

    public function down(): void
    {
        Schema::dropIfExists('ujian_bank_soal');
    }
};
```

`database/migrations/2026_10_21_000002_create_ujian_soal_table.php`

```php
<?php

use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;

return new class extends Migration {
    public function up(): void
    {
        Schema::create('ujian_soal', function (Blueprint $table) {
            $table->id();
            $table->foreignId('bank_soal_id')->constrained('ujian_bank_soal')->cascadeOnDelete();
            $table->unsignedInteger('no_soal');
            $table->enum('jenis', ['pg', 'pgk', 'bs'])->default('pg');
            $table->longText('soal');
            foreach (['a', 'b', 'c', 'd', 'e'] as $h) {
                $table->text("opsi_{$h}")->nullable();
            }
            $table->string('gambar_soal')->nullable();
            foreach (['a', 'b', 'c', 'd', 'e'] as $h) {
                $table->string("gambar_{$h}")->nullable();
            }
            $table->string('kunci', 5);
            $table->timestamps();
            $table->softDeletes();

            $table->unique(['bank_soal_id', 'no_soal']);
        });
    }

    public function down(): void
    {
        Schema::dropIfExists('ujian_soal');
    }
};
```

> Catatan soft delete: dengan unique index biasa, `no_soal` dari soal yang sudah di-soft-delete tetap "terpakai". Pilih salah satu: (a) hapus soal secara permanen (`forceDelete`), atau (b) saat validasi unik abaikan baris yang `deleted_at` tidak NULL **dan** hapus unique index di atas. Opsi (a) lebih sederhana.

### 3.4 Model Eloquent

`app/Models/UjianBankSoal.php`

```php
<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\Eloquent\SoftDeletes;

class UjianBankSoal extends Model
{
    use SoftDeletes;

    protected $table = 'ujian_bank_soal';
    protected $fillable = ['mapel_id', 'guru_id', 'nama_bank_soal', 'deskripsi', 'status'];

    public function soal()
    {
        return $this->hasMany(UjianSoal::class, 'bank_soal_id')->orderBy('no_soal');
    }
}
```

`app/Models/UjianSoal.php`

```php
<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Model;

class UjianSoal extends Model
{
    public const JENIS_PG  = 'pg';   // pilihan ganda, kunci 1 huruf
    public const JENIS_PGK = 'pgk';  // pilihan ganda kompleks, kunci >= 2 huruf
    public const JENIS_BS  = 'bs';   // benar/salah, 3 pernyataan, kunci 3 karakter B/S

    public const LABEL_JENIS = [
        self::JENIS_PG  => 'Pilihan Ganda',
        self::JENIS_PGK => 'Pilihan Ganda Kompleks',
        self::JENIS_BS  => 'Benar/Salah',
    ];

    protected $table = 'ujian_soal';
    protected $fillable = [
        'bank_soal_id', 'no_soal', 'jenis', 'soal',
        'opsi_a', 'opsi_b', 'opsi_c', 'opsi_d', 'opsi_e',
        'gambar_soal', 'gambar_a', 'gambar_b', 'gambar_c', 'gambar_d', 'gambar_e',
        'kunci',
    ];

    public function bankSoal()
    {
        return $this->belongsTo(UjianBankSoal::class, 'bank_soal_id');
    }
}
```

---

## 4. Penyimpanan Gambar

Saat import, aplikasi ujian mengunduh setiap gambar dari:

```
{SOAL_IMAGE_SOURCE_URL}{isi kolom gambar}
default SOAL_IMAGE_SOURCE_URL = https://apps.smkn2semarang.sch.id/ujian/soal/
```

Contoh: kolom `gambar_a` berisi `2026/10/1729500000_ab12cd34.png` → diunduh dari
`https://apps.smkn2semarang.sch.id/ujian/soal/2026/10/1729500000_ab12cd34.png`.

Ketentuan:
1. Folder tersebut **harus bisa diakses publik tanpa login** (HTTP 200) dari server aplikasi ujian.
2. Database hanya menyimpan **nama file relatif** terhadap URL di atas (boleh berisi subfolder), **bukan** URL lengkap.
3. Format yang diizinkan: `jpg`, `jpeg`, `png`, `gif`, `webp`. Ukuran maksimal 5 MB per file.
4. Nama file harus punya ekstensi (dipakai untuk menamai file di MinIO) dan sebaiknya unik, tanpa spasi.

Contoh konfigurasi Laravel (`config/filesystems.php`), dengan asumsi URL `/ujian/soal/` dilayani dari folder `public/ujian/soal`:

```php
'disks' => [
    // ...
    'soal_ujian' => [
        'driver' => 'local',
        'root' => public_path('ujian/soal'),
        'url' => env('APP_URL') . '/ujian/soal',
        'visibility' => 'public',
    ],
],
```

Menyimpan file:

```php
$path = $request->file('gambar_a')->store(date('Y/m'), 'soal_ujian'); // hasil: "2026/10/xxxx.png"
$soal->gambar_a = $path;
```

> **Gambar di dalam teks soal (rich text editor):** jika editor menyisipkan `<img src="...">` ke dalam HTML soal, gambar tersebut **tidak** diunduh oleh aplikasi ujian. Pastikan `src` berupa **URL absolut** yang bisa diakses publik, atau batasi editor agar gambar soal diunggah lewat field `gambar_soal`.

Jika lokasi gambar dipindah, operator aplikasi ujian cukup mengubah env `SOAL_IMAGE_SOURCE_URL` di server ujian.

---

## 5. Form Input untuk Guru

Form satu soal berisi: No Soal, Jenis Soal, Teks Soal (+ gambar), lalu bagian opsi dan kunci yang **berubah sesuai jenis**:

| Jenis | Tampilan opsi | Tampilan kunci | Nilai yang disimpan ke `kunci` |
|---|---|---|---|
| Pilihan Ganda | 5 isian opsi A–E (+ gambar) | Radio button A–E | 1 huruf, mis. `C` |
| Pilihan Ganda Kompleks | 5 isian opsi A–E (+ gambar) | Checkbox A–E, minimal 2 dicentang | Huruf yang dicentang, digabung & diurutkan, mis. `AC` |
| Benar/Salah | 3 isian **Pernyataan 1–3** (+ gambar). Opsi D & E disembunyikan | Untuk tiap pernyataan: radio **Benar** / **Salah** | Gabungan 3 karakter, mis. `BSB` |

Contoh Blade + Alpine.js (disederhanakan, gambar & styling dihilangkan):

```blade
<form method="POST" action="{{ route('ujian-soal.store', $bankSoal) }}" enctype="multipart/form-data"
      x-data="{ jenis: '{{ old('jenis', $soal->jenis ?? 'pg') }}' }">
    @csrf

    <label>No Soal <input type="number" name="no_soal" min="1" value="{{ old('no_soal', $soal->no_soal ?? '') }}" required></label>

    <label>Jenis Soal
        <select name="jenis" x-model="jenis">
            @foreach (\App\Models\UjianSoal::LABEL_JENIS as $kode => $label)
                <option value="{{ $kode }}">{{ $label }}</option>
            @endforeach
        </select>
    </label>

    <label>Soal <textarea name="soal" required>{{ old('soal', $soal->soal ?? '') }}</textarea></label>

    {{-- Opsi A-E: label berubah menjadi "Pernyataan" untuk benar/salah; D & E disembunyikan --}}
    @foreach (['a', 'b', 'c', 'd', 'e'] as $i => $h)
        <div x-show="jenis !== 'bs' || {{ $i }} < 3">
            <label>
                <span x-text="jenis === 'bs' ? 'Pernyataan {{ $i + 1 }}' : 'Opsi {{ strtoupper($h) }}'"></span>
                <textarea name="opsi_{{ $h }}">{{ old("opsi_$h", $soal->{"opsi_$h"} ?? '') }}</textarea>
            </label>
            <input type="file" name="gambar_{{ $h }}" accept=".jpg,.jpeg,.png,.gif,.webp">

            {{-- Kunci --}}
            <template x-if="jenis === 'pg'">
                <label><input type="radio" name="kunci_pg" value="{{ strtoupper($h) }}"> Kunci</label>
            </template>
            <template x-if="jenis === 'pgk'">
                <label><input type="checkbox" name="kunci_pgk[]" value="{{ strtoupper($h) }}"> Kunci</label>
            </template>
            <template x-if="jenis === 'bs' && {{ $i }} < 3">
                <span>
                    <label><input type="radio" name="kunci_bs[{{ $i }}]" value="B"> Benar</label>
                    <label><input type="radio" name="kunci_bs[{{ $i }}]" value="S"> Salah</label>
                </span>
            </template>
        </div>
    @endforeach

    <button type="submit">Simpan</button>
</form>
```

Input kunci dikirim dalam 3 nama berbeda (`kunci_pg`, `kunci_pgk[]`, `kunci_bs[]`) lalu digabung menjadi satu string di server (bagian 6). Saat mengedit soal, isi kembali radio/checkbox dari nilai `kunci` yang tersimpan (mis. `str_contains($soal->kunci, 'A')` untuk pgk, `$soal->kunci[0]` untuk pernyataan 1 bs).

---

## 6. Validasi di Laravel

Validasi di aplikasi administrasi **harus sama** dengan validasi di aplikasi ujian, agar soal yang lolos disimpan pasti lolos saat import.

### 6.1 Helper normalisasi kunci

`app/Support/KunciSoal.php`

```php
<?php

namespace App\Support;

use App\Models\UjianSoal;
use InvalidArgumentException;

class KunciSoal
{
    /**
     * Normalisasi & validasi kunci sesuai jenis soal.
     * Sama dengan NormalizeKunci di aplikasi ujian (internal/utils/soal_jenis.go).
     *
     * @throws InvalidArgumentException
     */
    public static function normalize(string $jenis, string $kunci): string
    {
        $k = strtoupper(str_replace([' ', ',', ';'], '', $kunci));

        switch ($jenis) {
            case UjianSoal::JENIS_PGK:
                if ($k === '' || !preg_match('/^[A-E]+$/', $k)) {
                    throw new InvalidArgumentException('kunci pilihan ganda kompleks harus minimal 2 huruf berbeda dari A-E, mis. AC');
                }
                $huruf = array_unique(str_split($k));
                sort($huruf);
                if (count($huruf) < 2) {
                    throw new InvalidArgumentException('kunci pilihan ganda kompleks harus minimal 2 huruf berbeda dari A-E, mis. AC');
                }
                return implode('', $huruf);

            case UjianSoal::JENIS_BS:
                if (!preg_match('/^[BS]{3}$/', $k)) {
                    throw new InvalidArgumentException('soal benar/salah harus berisi tepat 3 karakter B atau S, mis. BSB');
                }
                return $k;

            default: // pg
                if (!preg_match('/^[A-E]$/', $k)) {
                    throw new InvalidArgumentException('kunci harus A, B, C, D, atau E');
                }
                return $k;
        }
    }

    /**
     * Pastikan opsi sesuai jenis. $opsi & $adaGambar berindeks 0-4 (A-E).
     * Sama dengan ValidateOpsiSoal di aplikasi ujian.
     *
     * @throws InvalidArgumentException
     */
    public static function validateOpsi(string $jenis, string $kunci, array $opsi, array $adaGambar): void
    {
        $terisi = fn (int $i) => trim((string) ($opsi[$i] ?? '')) !== '' || !empty($adaGambar[$i]);

        if ($jenis === UjianSoal::JENIS_BS) {
            for ($i = 0; $i < 3; $i++) {
                if (!$terisi($i)) {
                    throw new InvalidArgumentException('soal benar/salah wajib berisi 3 pernyataan di opsi_a, opsi_b, dan opsi_c');
                }
            }
            return;
        }

        // pg & pgk: setiap huruf kunci harus menunjuk opsi yang terisi.
        // (Aplikasi ujian hanya mengecek ini untuk pgk; untuk pg ini pengaman tambahan.)
        foreach (str_split($kunci) as $huruf) {
            if (!$terisi(ord($huruf) - ord('A'))) {
                throw new InvalidArgumentException($jenis === UjianSoal::JENIS_PGK
                    ? "opsi {$huruf} pada kunci pilihan ganda kompleks tidak boleh kosong"
                    : "opsi {$huruf} pada kunci tidak boleh kosong");
            }
        }
    }
}
```

### 6.2 FormRequest

`app/Http/Requests/SimpanUjianSoalRequest.php`

```php
<?php

namespace App\Http\Requests;

use App\Models\UjianSoal;
use App\Support\KunciSoal;
use Illuminate\Foundation\Http\FormRequest;
use Illuminate\Validation\Rule;
use InvalidArgumentException;

class SimpanUjianSoalRequest extends FormRequest
{
    public function rules(): array
    {
        $bankSoalId = $this->route('bankSoal')->id;
        $soalId = $this->route('soal')?->id;

        $gambar = ['nullable', 'image', 'mimes:jpg,jpeg,png,gif,webp', 'max:5120'];

        return [
            'no_soal' => [
                'required', 'integer', 'min:1',
                Rule::unique('ujian_soal')->where('bank_soal_id', $bankSoalId)->ignore($soalId),
            ],
            'jenis'       => ['required', Rule::in([UjianSoal::JENIS_PG, UjianSoal::JENIS_PGK, UjianSoal::JENIS_BS])],
            'soal'        => ['required', 'string'],
            'opsi_a'      => ['nullable', 'string'],
            'opsi_b'      => ['nullable', 'string'],
            'opsi_c'      => ['nullable', 'string'],
            'opsi_d'      => ['nullable', 'string'],
            'opsi_e'      => ['nullable', 'string'],
            'gambar_soal' => $gambar,
            'gambar_a'    => $gambar,
            'gambar_b'    => $gambar,
            'gambar_c'    => $gambar,
            'gambar_d'    => $gambar,
            'gambar_e'    => $gambar,
            'kunci_pg'    => ['nullable', 'string'],
            'kunci_pgk'   => ['nullable', 'array'],
            'kunci_bs'    => ['nullable', 'array'],
        ];
    }

    /** Gabungkan input kunci sesuai jenis menjadi satu string mentah. */
    public function kunciMentah(): string
    {
        return match ($this->input('jenis')) {
            UjianSoal::JENIS_PGK => implode('', (array) $this->input('kunci_pgk', [])),
            UjianSoal::JENIS_BS  => implode('', array_map(
                fn ($i) => $this->input("kunci_bs.$i", ''),
                [0, 1, 2]
            )),
            default => (string) $this->input('kunci_pg', ''),
        };
    }

    public function withValidator($validator): void
    {
        $validator->after(function ($validator) {
            if ($validator->errors()->isNotEmpty()) {
                return;
            }

            $jenis = $this->input('jenis');
            $soal = $this->route('soal'); // null saat create

            $opsi = array_map(fn ($h) => $this->input("opsi_$h"), ['a', 'b', 'c', 'd', 'e']);
            $adaGambar = array_map(
                fn ($h) => $this->hasFile("gambar_$h") || !empty($soal?->{"gambar_$h"}),
                ['a', 'b', 'c', 'd', 'e']
            );

            try {
                $kunci = KunciSoal::normalize($jenis, $this->kunciMentah());
                KunciSoal::validateOpsi($jenis, $kunci, $opsi, $adaGambar);
                $this->merge(['kunci' => $kunci]);
            } catch (InvalidArgumentException $e) {
                $validator->errors()->add('kunci', $e->getMessage());
            }
        });
    }
}
```

Di controller, saat menyimpan:
- Ambil kunci dari `$request->input('kunci')` (sudah dinormalisasi).
- Jika `jenis = bs`, set `opsi_d`, `opsi_e`, `gambar_d`, `gambar_e` menjadi `null` (dan hapus file gambarnya bila ada).

```php
public function store(SimpanUjianSoalRequest $request, UjianBankSoal $bankSoal)
{
    $data = $request->only(['no_soal', 'jenis', 'soal', 'opsi_a', 'opsi_b', 'opsi_c', 'opsi_d', 'opsi_e', 'kunci']);

    foreach (['soal', 'a', 'b', 'c', 'd', 'e'] as $h) {
        if ($request->hasFile("gambar_$h")) {
            $data["gambar_$h"] = $request->file("gambar_$h")->store(date('Y/m'), 'soal_ujian');
        }
    }

    if ($data['jenis'] === UjianSoal::JENIS_BS) {
        $data['opsi_d'] = $data['opsi_e'] = $data['gambar_d'] = $data['gambar_e'] = null;
    }

    $bankSoal->soal()->create($data);

    return redirect()->route('ujian-bank-soal.show', $bankSoal)->with('success', 'Soal tersimpan');
}
```

---

## 7. Export ke Excel

Ini bagian **paling penting**. Aplikasi ujian membaca kolom berdasarkan **posisi**, bukan nama header.

### 7.1 Layout kolom

| Kolom | Isi | Wajib | Keterangan |
|---|---|---|---|
| A | `no_soal` | ✅ | Angka bulat (1, 2, 3, …) |
| B | `soal` | ✅ | Teks/HTML soal |
| C | `opsi_a` | | `bs`: pernyataan 1 |
| D | `opsi_b` | | `bs`: pernyataan 2 |
| E | `opsi_c` | | `bs`: pernyataan 3 |
| F | `opsi_d` | | Kosong untuk `bs` |
| G | `opsi_e` | | Kosong untuk `bs` |
| H | `kunci` | ✅ | `C` / `AC` / `BSB` — **format teks** |
| I | `jenis` | ✅ | `pg` / `pgk` / `bs` (kosong dianggap `pg`) |
| J | `gambar_soal` | | Nama file (bagian 4) |
| K | *(kosong)* | | **Tidak dipakai, tapi kolomnya harus tetap ada** |
| L | `gambar_a` | | |
| M | `gambar_b` | | |
| N | `gambar_c` | | |
| O | `gambar_d` | | Kosong untuk `bs` |
| P | `gambar_e` | | Kosong untuk `bs` |

Ketentuan file:
- Format **`.xlsx`** (jangan `.xls` lama). Maksimal 10 MB.
- Hanya **sheet pertama** yang dibaca.
- **Baris 1 = header** dan dilewati. Data mulai baris 2.
- Jangan ada baris kosong di antara data (baris kosong dianggap error "kunci tidak boleh kosong").
- Urutan dan jumlah kolom **tidak boleh diubah**. Kolom K harus tetap ada walau kosong.

Template resmi bisa diunduh dari aplikasi ujian: `GET /api/soal/template` (butuh login). Header di template sama dengan tabel di atas.

### 7.2 Contoh kode (Laravel Excel / Maatwebsite)

Install: `composer require maatwebsite/excel`

`app/Exports/BankSoalUjianExport.php`

```php
<?php

namespace App\Exports;

use App\Models\UjianBankSoal;
use App\Models\UjianSoal;
use Maatwebsite\Excel\Concerns\FromCollection;
use Maatwebsite\Excel\Concerns\WithColumnFormatting;
use Maatwebsite\Excel\Concerns\WithHeadings;
use Maatwebsite\Excel\Concerns\WithMapping;
use PhpOffice\PhpSpreadsheet\Style\NumberFormat;

class BankSoalUjianExport implements FromCollection, WithHeadings, WithMapping, WithColumnFormatting
{
    public function __construct(private UjianBankSoal $bankSoal) {}

    public function collection()
    {
        return $this->bankSoal->soal()->get(); // sudah urut no_soal
    }

    public function headings(): array
    {
        return [
            'no_soal', 'soal', 'opsi_a', 'opsi_b', 'opsi_c', 'opsi_d', 'opsi_e', 'kunci',
            'jenis', 'gambar_soal', '(tidak digunakan)',
            'gambar_a', 'gambar_b', 'gambar_c', 'gambar_d', 'gambar_e',
        ];
    }

    /** @param UjianSoal $s */
    public function map($s): array
    {
        $bs = $s->jenis === UjianSoal::JENIS_BS;

        return [
            $s->no_soal,                      // A
            $s->soal,                         // B
            $s->opsi_a ?? '',                 // C
            $s->opsi_b ?? '',                 // D
            $s->opsi_c ?? '',                 // E
            $bs ? '' : ($s->opsi_d ?? ''),    // F
            $bs ? '' : ($s->opsi_e ?? ''),    // G
            $s->kunci,                        // H
            $s->jenis,                        // I
            $s->gambar_soal ?? '',            // J
            '',                               // K (tidak dipakai)
            $s->gambar_a ?? '',               // L
            $s->gambar_b ?? '',               // M
            $s->gambar_c ?? '',               // N
            $bs ? '' : ($s->gambar_d ?? ''),  // O
            $bs ? '' : ($s->gambar_e ?? ''),  // P
        ];
    }

    public function columnFormats(): array
    {
        // Kunci & jenis dipaksa teks agar tidak dikonversi Excel
        return [
            'H' => NumberFormat::FORMAT_TEXT,
            'I' => NumberFormat::FORMAT_TEXT,
        ];
    }
}
```

Controller:

```php
use App\Exports\BankSoalUjianExport;
use Maatwebsite\Excel\Facades\Excel;
use Illuminate\Support\Str;

public function export(UjianBankSoal $bankSoal)
{
    abort_unless($bankSoal->status === 'final', 422, 'Bank soal belum final');

    $nama = Str::slug($bankSoal->nama_bank_soal, '_') . '.xlsx';
    return Excel::download(new BankSoalUjianExport($bankSoal), $nama, \Maatwebsite\Excel\Excel::XLSX);
}
```

### 7.3 Contoh isi file (3 jenis)

| A | B | C | D | E | F | G | H | I | J | K | L | M | N | O | P |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| no_soal | soal | opsi_a | opsi_b | opsi_c | opsi_d | opsi_e | kunci | jenis | gambar_soal | (tidak digunakan) | gambar_a | gambar_b | gambar_c | gambar_d | gambar_e |
| 1 | 2 + 2 = … | 3 | 4 | 5 | 6 | 7 | B | pg | | | | | | | |
| 2 | Manakah bilangan prima? | 2 | 4 | 5 | 9 | 10 | AC | pgk | | | | | | | |
| 3 | Tentukan benar/salah pernyataan berikut. | Matahari terbit dari timur | 1 jam = 100 menit | Air mendidih pada 100°C (tekanan 1 atm) | | | BSB | bs | | | | | | | |

---

## 8. Import di Aplikasi Ujian

Dilakukan oleh operator aplikasi ujian (bukan guru).

1. **Login** ke aplikasi ujian (akun admin) → dapat token JWT.
   ```bash
   curl -X POST https://<host-ujian>/api/auth/login \
     -H "Content-Type: application/json" \
     -d '{"username":"admin","password":"<password>"}'
   ```
2. **Buat bank soal** tujuan (jika belum ada), catat `id`-nya.
   ```bash
   curl -X POST https://<host-ujian>/api/bank-soal \
     -H "Authorization: Bearer <token>" -H "Content-Type: application/json" \
     -d '{"nama_bank_soal":"PAS Matematika X Ganjil 2026","id_mapel":"<uuid mapel>","jml_soal":40}'
   ```
3. **Upload file** hasil export:
   ```bash
   curl -X POST https://<host-ujian>/api/soal/import \
     -H "Authorization: Bearer <token>" \
     -F "id_bank_soal=<uuid bank soal>" \
     -F "file=@PAS_Matematika_X.xlsx"
   ```
4. **Baca hasil**:
   ```json
   {
     "success": true,
     "message": "Import soal berhasil",
     "data": {
       "total_processed": 40,
       "total_success": 39,
       "total_failed": 1,
       "errors": [
         { "row": 12, "error": "kunci pilihan ganda kompleks harus minimal 2 huruf berbeda dari A-E, mis. AC" }
       ]
     }
   }
   ```
   `row` = nomor baris di Excel (baris 1 = header). Perbaiki soal tersebut di aplikasi administrasi, export ulang, lalu import ulang.

Perilaku import yang perlu diketahui:
- **Import ulang aman.** Soal dengan `no_soal` yang sama di bank soal yang sama akan **diperbarui** (bukan dobel).
- **Penghapusan tidak ikut tersinkron.** Soal yang dihapus di aplikasi administrasi tetap ada di aplikasi ujian sampai dihapus manual di aplikasi ujian.
- Mengubah `no_soal` di aplikasi administrasi lalu import ulang akan membuat soal **baru** dengan nomor tersebut, dan soal nomor lama tetap ada.
- Jangan import ulang bank soal yang **sedang dipakai ujian berjalan**, karena kunci dan isi soal langsung berubah.

---

## 9. Hal yang Perlu Diperhatikan

| Masalah | Akibat | Pencegahan |
|---|---|---|
| Gambar tidak bisa diunduh (404, butuh login, URL salah) | **Tidak ada error**; soal tetap masuk tapi tanpa gambar | Pastikan URL `https://apps.smkn2semarang.sch.id/ujian/soal/{file}` bisa dibuka tanpa login sebelum import. Setelah import, cek beberapa soal bergambar di aplikasi ujian |
| Kolom `kunci` diformat angka/tanggal oleh Excel | Kunci berubah dan soal gagal diimport | Format kolom H sebagai teks (bagian 7.2) |
| Urutan kolom berubah / kolom K dihapus | Semua kolom setelahnya tergeser, data rusak | Selalu pakai kelas export di bagian 7.2, jangan ubah manual |
| Kunci `pgk` ditulis `C,A` atau `ca` | Diterima, otomatis jadi `AC` | Tetap simpan dalam format normal di aplikasi administrasi |
| Soal `bs` berisi opsi D/E | Opsi & gambar D/E dikosongkan saat import | Kosongkan saat menyimpan (bagian 6.2) |
| Soal `bs` hanya 2 pernyataan | Baris ditolak saat import | Validasi form (bagian 6) |
| `<img>` di dalam teks soal memakai path relatif | Gambar tidak tampil di aplikasi ujian | Gunakan URL absolut publik |
| File `.xls` (format lama) | Gagal dibaca | Selalu export `.xlsx` |

---

## 10. Checklist dan Kasus Uji

### 10.1 Checklist implementasi

- [ ] Migration `ujian_bank_soal` dan `ujian_soal` dibuat dan dijalankan
- [ ] Model `UjianBankSoal`, `UjianSoal` + konstanta jenis
- [ ] Disk `soal_ujian` dan URL `https://apps.smkn2semarang.sch.id/ujian/soal/` bisa diakses publik
- [ ] Form soal menampilkan input kunci sesuai jenis (radio / checkbox / Benar-Salah ×3)
- [ ] `KunciSoal::normalize` dan `KunciSoal::validateOpsi` dipakai di FormRequest
- [ ] Opsi & gambar D/E dikosongkan untuk soal `bs`
- [ ] Export menghasilkan 16 kolom (A–P), kolom H & I berformat teks
- [ ] File contoh (bagian 7.3) berhasil diimport ke aplikasi ujian dengan `total_success = 3`

### 10.2 Kasus uji validasi (harus sama hasilnya di kedua aplikasi)

| # | jenis | Opsi terisi | kunci input | Hasil yang diharapkan |
|---|---|---|---|---|
| 1 | pg | A–E | `b` | ✅ disimpan `B` |
| 2 | pg | A–E | `AB` | ❌ kunci harus A, B, C, D, atau E |
| 3 | pgk | A–E | `C,A` | ✅ disimpan `AC` |
| 4 | pgk | A–E | `A` | ❌ minimal 2 huruf berbeda |
| 5 | pgk | A–E | `AA` | ❌ minimal 2 huruf berbeda |
| 6 | pgk | A–C saja | `AE` | ❌ opsi E pada kunci pilihan ganda kompleks tidak boleh kosong |
| 7 | bs | A–C | `bsb` | ✅ disimpan `BSB` |
| 8 | bs | A–C | `BS` | ❌ tepat 3 karakter B atau S |
| 9 | bs | A–C | `BSX` | ❌ tepat 3 karakter B atau S |
| 10 | bs | A, B saja | `BSB` | ❌ wajib 3 pernyataan |
| 11 | (kosong) | A–E | `C` | ✅ dianggap `pg` |
| 12 | `essay` | A–E | `C` | ❌ jenis soal harus salah satu dari: pg, pgk, bs |

### 10.3 Uji end-to-end

1. Buat 1 bank soal di aplikasi administrasi berisi 3 soal (pg, pgk, bs), salah satunya bergambar.
2. Export → buka file, cek 16 kolom dan isi kolom H/I.
3. Import ke aplikasi ujian → `total_success = 3`, `errors` kosong.
4. `GET /api/soal/bank/<id_bank_soal>` → cek `jenis`, `kunci`, dan URL gambar terisi.
5. Ubah teks satu soal di aplikasi administrasi, export & import ulang → jumlah soal tetap 3, teks ikut berubah.
