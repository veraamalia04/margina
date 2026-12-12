<?php

namespace Tests\Feature;

use App\Models\Analysis;
use App\Models\FinalRating;
use App\Models\HumanRating;
use App\Services\ReferenceData;

class RatingAndComparisonTest extends VeraTestCase
{
    /** TC-07 */
    public function test_rating_outside_range_is_rejected(): void
    {
        $a = $this->assignmentWithIndicators();
        $r = $this->submittedResponse($a);
        $dosen = $this->user('dosen');
        [$i1, $i2] = $a->indicators->pluck('id')->all();

        $this->actingAs($dosen)->from('/x')->post(route('dosen.ratings.store', $r), ['levels' => [$i1 => 3, $i2 => 1]])
            ->assertSessionHasErrors();
        $this->assertSame(0, HumanRating::count());

        $this->actingAs($dosen)->post(route('dosen.ratings.store', $r), ['levels' => [$i1 => 2, $i2 => 1]])
            ->assertSessionHasNoErrors();
        $this->assertSame(2, HumanRating::count());
    }

    public function test_rating_form_does_not_reveal_system_output(): void
    {
        $this->fakeNlp([2, 2]);
        $a = $this->assignmentWithIndicators();
        $r = $this->submittedResponse($a);
        app(\App\Services\AnalysisService::class)->run($r);
        $this->actingAs($this->user('dosen'))->get(route('dosen.ratings.edit', $r))->assertOk()->assertDontSee('kalimat bukti');
    }

    private function seedRatings(): array
    {
        $a = $this->assignmentWithIndicators();
        [$i1, $i2] = $a->indicators->pluck('id')->all();
        $d1 = $this->user('dosen');
        $d2 = $this->user('dosen');
        $rows = [
            // [rater1, rater2, sistem] per indikator
            [[2, 2, 2], [1, 1, 0]],
            [[0, 0, 0], [2, 2, 2]],
            [[1, 2, 1], [0, 0, 1]],  // indikator 1 berbeda antarpenilai (belum acuan)
        ];
        $responses = [];
        foreach ($rows as $row) {
            $resp = $this->submittedResponse($a);
            $responses[] = $resp;
            foreach ([$i1, $i2] as $k => $iid) {
                [$h1, $h2, $s] = $row[$k];
                HumanRating::create(['response_id' => $resp->id, 'indicator_id' => $iid, 'rater_id' => $d1->id, 'level' => $h1]);
                HumanRating::create(['response_id' => $resp->id, 'indicator_id' => $iid, 'rater_id' => $d2->id, 'level' => $h2]);
                Analysis::create(['response_id' => $resp->id, 'indicator_id' => $iid, 'level' => $s, 'method' => 'baseline', 'model_version' => 't']);
            }
        }

        return [$a, $responses, $d1, $i1];
    }

    public function test_reference_requires_agreement_or_final_decision(): void
    {
        [$a, $responses, $d1, $i1] = $this->seedRatings();
        $ref = ReferenceData::reference($a);
        $this->assertCount(5, $ref['levels']);   // 6 pasangan, 1 belum sepakat
        $this->assertCount(1, $ref['pending']);

        $this->actingAs($d1)->post(route('dosen.ratings.adjudicate.store', $responses[2]), ['levels' => [$i1 => 2]])
            ->assertSessionHasNoErrors();
        $this->assertSame(1, FinalRating::count());
        $ref = ReferenceData::reference($a);
        $this->assertCount(6, $ref['levels']);
        $this->assertCount(0, $ref['pending']);
    }

    /** TC-08 */
    public function test_comparison_page_shows_agreement_measures(): void
    {
        [$a, $responses, $d1, $i1] = $this->seedRatings();
        $this->actingAs($d1)->post(route('dosen.ratings.adjudicate.store', $responses[2]), ['levels' => [$i1 => 1]]);

        $res = $this->actingAs($d1)->get(route('dosen.comparison', $a))->assertOk();
        $res->assertSee('Weighted kappa sistem vs acuan')->assertSee('Confusion matrix')->assertSee('Analisis kesalahan');
        $pairs = ReferenceData::pairs($a, 'baseline');
        $this->assertCount(6, $pairs);
    }

    public function test_export_contains_participant_code_and_no_identity(): void
    {
        [$a, $responses, $d1] = $this->seedRatings();
        $csv = $this->actingAs($d1)->get(route('export', $a))->assertOk()->streamedContent();
        $this->assertStringContainsString($responses[0]->participant_code, $csv);
        $this->assertStringContainsString('skor_acuan', $csv);
        $this->assertStringNotContainsString('@example', $csv);
    }
}
