<?php

namespace Database\Seeders;

use App\Models\AiOutput;
use App\Models\Assignment;
use App\Models\FinalRating;
use App\Models\HumanRating;
use App\Models\StudentResponse;
use App\Models\User;
use Illuminate\Database\Seeder;

/**
 * DATA DEMO SINTETIS. Bukan data penelitian. Dipakai agar seluruh alur dapat dicoba.
 * Semua akun berkata sandi "password".
 */
class DatabaseSeeder extends Seeder
{
    private array $indicators = [
        [
            'name' => 'Evaluasi akurasi dan kualitas output AI',
            'keywords' => ['akurat', 'salah', 'keliru', 'benar', 'kesalahan'],
            'levels' => [
                'Tidak menilai output AI atau menerimanya begitu saja.',
                'Menyebut bahwa output AI mungkin benar atau salah tanpa alasan yang jelas.',
                'Menilai akurasi output AI dengan alasan dan menunjukkan bagian yang keliru atau kurang tepat.',
            ],
            'text' => [
                0 => 'Jawaban dari AI terlihat bagus dan saya langsung memakainya.',
                1 => 'Menurut saya jawaban AI kurang akurat di beberapa bagian.',
                2 => 'Jawaban AI keliru pada bentuk normal ketiga karena menyebut ketergantungan transitif sebagai ketergantungan parsial.',
            ],
        ],
        [
            'name' => 'Verifikasi dengan sumber lain',
            'keywords' => ['sumber', 'jurnal', 'buku', 'referensi', 'verifikasi', 'membandingkan'],
            'levels' => [
                'Tidak memeriksa jawaban AI dengan sumber lain.',
                'Menyebut perlunya memeriksa sumber lain secara umum.',
                'Membandingkan output AI dengan sumber yang disebutkan secara spesifik seperti jurnal, buku, atau dokumen resmi.',
            ],
            'text' => [
                0 => 'Saya tidak sempat mencari bahan lain untuk tugas ini.',
                1 => 'Sebaiknya jawaban seperti ini diperiksa dengan sumber lain.',
                2 => 'Saya membandingkan penjelasan tersebut dengan buku Silberschatz dan jurnal yang dirujuk dosen, lalu menemukan perbedaan definisi.',
            ],
        ],
        [
            'name' => 'Identifikasi keterbatasan dan bias',
            'keywords' => ['bias', 'keterbatasan', 'data latih', 'konteks', 'halusinasi'],
            'levels' => [
                'Tidak menyebut keterbatasan atau bias output AI.',
                'Menyebut bahwa AI memiliki keterbatasan secara umum.',
                'Menjelaskan keterbatasan atau bias tertentu pada output AI, misalnya data latih, konteks, atau halusinasi, dengan contoh.',
            ],
            'text' => [
                0 => 'AI sangat membantu dan cepat menjawab.',
                1 => 'AI memang punya keterbatasan dalam menjawab.',
                2 => 'AI memiliki keterbatasan karena data latihnya tidak mengikuti kurikulum kampus dan kadang menghasilkan halusinasi referensi.',
            ],
        ],
        [
            'name' => 'Pertimbangan dan keputusan akhir',
            'keywords' => ['memutuskan', 'kesimpulan', 'alternatif', 'pertimbangan', 'revisi'],
            'levels' => [
                'Tidak menyatakan keputusan atau penggunaan hasil AI.',
                'Menyatakan memakai atau menolak hasil AI tanpa pertimbangan.',
                'Memutuskan memakai, merevisi, atau menolak hasil AI dengan pertimbangan dan alternatif yang jelas.',
            ],
            'text' => [
                0 => 'Tugas selesai dan dikumpulkan.',
                1 => 'Akhirnya jawaban AI saya pakai saja.',
                2 => 'Akhirnya saya memutuskan merevisi jawaban AI dan memakai definisi dari buku sebagai pertimbangan utama.',
            ],
        ],
    ];

    public function run(): void
    {
        $admin = User::create(['name' => 'Admin VERA', 'email' => 'admin@vera.test', 'password' => 'password', 'role' => 'admin']);
        $d1 = User::create(['name' => 'Dosen Satu', 'email' => 'dosen@vera.test', 'password' => 'password', 'role' => 'dosen']);
        $d2 = User::create(['name' => 'Dosen Dua', 'email' => 'dosen2@vera.test', 'password' => 'password', 'role' => 'dosen']);

        $assignment = Assignment::create([
            'user_id' => $d1->id,
            'title' => 'Evaluasi penjelasan normalisasi basis data dari ChatGPT',
            'description' => 'Gunakan ChatGPT untuk menjelaskan normalisasi basis data, lalu nilai hasilnya secara kritis.',
            'prompt_text' => 'Jelaskan normalisasi basis data sampai bentuk normal ketiga beserta contohnya.',
            'max_chars' => 3000,
        ]);
        AiOutput::create([
            'assignment_id' => $assignment->id,
            'title' => 'Jawaban ChatGPT (contoh)',
            'content' => "Normalisasi adalah proses merapikan struktur tabel untuk mengurangi redundansi.\n1NF: setiap kolom atomik. 2NF: tidak ada ketergantungan parsial pada kunci. 3NF: tidak ada ketergantungan parsial antar atribut non-kunci.",
        ]);

        $inds = [];
        foreach ($this->indicators as $pos => $def) {
            $ind = $assignment->indicators()->create(['name' => $def['name'], 'keywords' => $def['keywords'], 'position' => $pos + 1]);
            foreach ($def['levels'] as $lv => $desc) {
                $ind->levels()->create(['level' => $lv, 'description' => $desc]);
            }
            $inds[] = $ind;
        }

        // 12 mahasiswa dengan respons sintetis bertingkat yang bervariasi.
        for ($i = 1; $i <= 12; $i++) {
            $mhs = User::create([
                'name' => sprintf('Mahasiswa %02d', $i),
                'email' => sprintf('mhs%02d@vera.test', $i),
                'password' => 'password',
                'role' => 'mahasiswa',
            ]);
            $intended = [];
            $sentences = ['Saya menggunakan ChatGPT untuk menjelaskan konsep normalisasi basis data.'];
            foreach ($this->indicators as $k => $def) {
                $lv = ($i * 7 + $k * 3 + intdiv($i, 4)) % 3;
                $intended[$k] = $lv;
                $sentences[] = $def['text'][$lv];
            }
            $response = StudentResponse::create([
                'assignment_id' => $assignment->id,
                'participant_code' => $mhs->participantCode(),
                'content' => implode(' ', $sentences),
                'submitted_at' => now()->subDays(13 - $i),
            ]);

            // Dua penilai sintetis: penilai kedua berbeda satu tingkat pada sebagian kecil kasus.
            foreach ($inds as $k => $ind) {
                HumanRating::create(['response_id' => $response->id, 'indicator_id' => $ind->id, 'rater_id' => $d1->id, 'level' => $intended[$k]]);
                $shift = (($i + $k) % 7 === 0) ? ($intended[$k] === 2 ? -1 : 1) : 0;
                $second = $intended[$k] + $shift;
                HumanRating::create(['response_id' => $response->id, 'indicator_id' => $ind->id, 'rater_id' => $d2->id, 'level' => $second]);
                if ($shift !== 0 && $i % 2 === 0) {
                    FinalRating::create([
                        'response_id' => $response->id, 'indicator_id' => $ind->id, 'level' => $intended[$k],
                        'decided_by' => $d1->id, 'note' => 'Diputuskan setelah diskusi (data demo).',
                    ]);
                }
            }
        }
    }
}
