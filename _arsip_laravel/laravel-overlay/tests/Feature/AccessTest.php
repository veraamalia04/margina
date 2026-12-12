<?php

namespace Tests\Feature;

class AccessTest extends VeraTestCase
{
    /** TC-06 */
    public function test_student_cannot_open_another_students_response(): void
    {
        $a = $this->assignmentWithIndicators();
        $owner = $this->user('mahasiswa');
        $other = $this->user('mahasiswa');
        $response = $this->submittedResponse($a, $owner);

        $this->actingAs($other)->get(route('mahasiswa.responses.result', $response))->assertForbidden();
        $this->actingAs($owner)->get(route('mahasiswa.responses.result', $response))->assertOk();
    }

    public function test_student_cannot_reach_dosen_pages(): void
    {
        $a = $this->assignmentWithIndicators();
        $mhs = $this->user('mahasiswa');
        $r = $this->submittedResponse($a, $mhs);
        $this->actingAs($mhs)->get(route('dosen.assignments.index'))->assertForbidden();
        $this->actingAs($mhs)->get(route('dosen.responses.show', $r))->assertForbidden();
        $this->actingAs($mhs)->get(route('export', $a))->assertForbidden();
    }

    public function test_dosen_can_manage_assignment_indicators(): void
    {
        $dosen = $this->user('dosen');
        $this->actingAs($dosen)->post(route('dosen.assignments.store'), ['title' => 'T', 'max_chars' => 500])->assertRedirect();
        $a = \App\Models\Assignment::first();
        $this->actingAs($dosen)->post(route('dosen.indicators.store', $a), [
            'name' => 'Indikator A', 'keywords' => 'satu, dua',
            'levels' => [0 => 'nol', 1 => 'satu', 2 => 'dua'],
        ])->assertSessionHasNoErrors();
        $ind = $a->indicators()->first();
        $this->assertSame(['satu', 'dua'], $ind->keywords);
        $this->assertSame(3, $ind->levels()->count());
    }
}
