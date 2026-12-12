<?php

namespace Tests\Feature;

use App\Models\Analysis;
use App\Models\StudentResponse;

class ResponseSubmissionTest extends VeraTestCase
{
    /** TC-03 */
    public function test_empty_response_is_rejected(): void
    {
        $a = $this->assignmentWithIndicators();
        $this->actingAs($this->user('mahasiswa'))
            ->from('/x')->post(route('mahasiswa.responses.store', $a), ['content' => ''])
            ->assertSessionHasErrors(['content' => 'Respons wajib diisi.']);
        $this->assertSame(0, StudentResponse::count());
    }

    /** TC-04 */
    public function test_length_boundary(): void
    {
        $this->fakeNlp();
        $a = $this->assignmentWithIndicators(300);
        $ok = $this->user('mahasiswa');
        $this->actingAs($ok)->post(route('mahasiswa.responses.store', $a), ['content' => str_repeat('a', 300)])
            ->assertSessionHasNoErrors();
        $this->assertSame(1, StudentResponse::count());

        $over = $this->user('mahasiswa');
        $this->actingAs($over)->from('/x')->post(route('mahasiswa.responses.store', $a), ['content' => str_repeat('a', 301)])
            ->assertSessionHasErrors('content');
        $this->assertSame(1, StudentResponse::count());
    }

    /** TC-05 */
    public function test_valid_response_is_analyzed_and_stored_per_indicator(): void
    {
        $this->fakeNlp([2, 1]);
        $a = $this->assignmentWithIndicators();
        $mhs = $this->user('mahasiswa');
        $this->actingAs($mhs)->post(route('mahasiswa.responses.store', $a), ['content' => 'Jawaban AI keliru, saya periksa buku.'])
            ->assertRedirect();
        $response = StudentResponse::first();
        $this->assertSame($mhs->participantCode(), $response->participant_code);
        $this->assertSame(2, Analysis::where('response_id', $response->id)->count());
        $this->assertSame([1, 2], Analysis::orderBy('level')->pluck('level')->all());
        $this->assertSame('baseline-test', Analysis::first()->model_version);
        $this->actingAs($mhs)->get(route('mahasiswa.responses.result', $response))->assertOk()->assertSee('kalimat bukti');
    }

    public function test_response_is_kept_when_nlp_service_is_down(): void
    {
        \Illuminate\Support\Facades\Http::fake(fn () => \Illuminate\Support\Facades\Http::response('x', 500));
        $a = $this->assignmentWithIndicators();
        $this->actingAs($this->user('mahasiswa'))->post(route('mahasiswa.responses.store', $a), ['content' => 'Jawaban saya.'])
            ->assertRedirect();
        $this->assertSame(1, StudentResponse::count());
        $this->assertSame(0, Analysis::count());
    }

    public function test_second_submission_is_rejected(): void
    {
        $this->fakeNlp();
        $a = $this->assignmentWithIndicators();
        $mhs = $this->user('mahasiswa');
        $this->actingAs($mhs)->post(route('mahasiswa.responses.store', $a), ['content' => 'Pertama.']);
        $this->actingAs($mhs)->from('/x')->post(route('mahasiswa.responses.store', $a), ['content' => 'Kedua.'])->assertSessionHasErrors('content');
        $this->assertSame(1, StudentResponse::count());
    }
}
