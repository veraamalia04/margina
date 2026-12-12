<?php

namespace Tests\Feature;

use App\Models\Assignment;
use App\Models\StudentResponse;
use App\Models\User;
use Illuminate\Foundation\Testing\RefreshDatabase;
use Illuminate\Support\Facades\Http;
use Tests\TestCase;

abstract class VeraTestCase extends TestCase
{
    use RefreshDatabase;

    protected function user(string $role): User
    {
        return User::factory()->create(['role' => $role]);
    }

    protected function assignmentWithIndicators(int $max = 300): Assignment
    {
        $dosen = $this->user('dosen');
        $a = Assignment::create(['user_id' => $dosen->id, 'title' => 'Tugas uji', 'max_chars' => $max]);
        foreach (['Evaluasi akurasi', 'Verifikasi sumber'] as $pos => $name) {
            $i = $a->indicators()->create(['name' => $name, 'keywords' => ['akurat'], 'position' => $pos + 1]);
            foreach ([0, 1, 2] as $lv) {
                $i->levels()->create(['level' => $lv, 'description' => "deskripsi $lv"]);
            }
        }

        return $a->fresh('indicators');
    }

    protected function fakeNlp(array $levels = [2, 1]): void
    {
        Http::fake(function ($request) use ($levels) {
            $inds = $request->data()['indicators'];
            $results = [];
            foreach ($inds as $k => $ind) {
                $results[] = [
                    'indicator_id' => $ind['id'], 'indicator' => $ind['name'], 'level' => $levels[$k] ?? 0,
                    'evidence' => 'kalimat bukti', 'score_level1' => 0.3, 'score_level2' => 0.5,
                    'confidence' => 0.5, 'method' => $request->data()['method'],
                ];
            }

            return Http::response(['model_version' => 'baseline-test', 'method' => $request->data()['method'], 'n_sentences' => 1, 'thresholds' => [], 'results' => $results]);
        });
    }

    protected function submittedResponse(Assignment $a, ?User $mhs = null, string $text = 'Jawaban AI keliru dan saya periksa sumber lain.'): StudentResponse
    {
        $mhs ??= $this->user('mahasiswa');

        return StudentResponse::create([
            'assignment_id' => $a->id, 'participant_code' => $mhs->participantCode(),
            'content' => $text, 'submitted_at' => now(),
        ]);
    }
}
