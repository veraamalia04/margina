<?php

namespace Tests\Unit;

use App\Services\Agreement;
use PHPUnit\Framework\TestCase;

class AgreementTest extends TestCase
{
    public function test_perfect_agreement_has_kappa_one(): void
    {
        $a = [0, 1, 2, 2, 1, 0];
        $this->assertEqualsWithDelta(1.0, Agreement::weightedKappa($a, $a), 1e-9);
    }

    public function test_known_value_matches_scikit_learn(): void
    {
        // cohen_kappa_score(a, b, weights='quadratic') = 0.763158 untuk pasangan berikut.
        $a = [0, 0, 1, 1, 2, 2, 2, 1, 0, 2, 1, 1];
        $b = [0, 1, 1, 1, 2, 2, 1, 1, 0, 2, 2, 1];
        $this->assertEqualsWithDelta(0.763158, Agreement::weightedKappa($a, $b), 1e-5);
        $this->assertEqualsWithDelta(0.75, Agreement::exactAgreement($a, $b), 1e-9);
        $this->assertEqualsWithDelta(1.0, Agreement::adjacentAgreement($a, $b), 1e-9);
    }

    public function test_two_level_gap_is_penalized_more_than_one(): void
    {
        $ref = [0, 1, 2, 0, 1, 2];
        $near = [1, 1, 2, 0, 1, 1];
        $far = [2, 1, 2, 0, 1, 0];
        $this->assertGreaterThan(Agreement::weightedKappa($ref, $far), Agreement::weightedKappa($ref, $near));
    }

    public function test_undefined_kappa_returns_null(): void
    {
        $this->assertNull(Agreement::weightedKappa([1, 1, 1], [1, 1, 1]));
        $this->assertNull(Agreement::weightedKappa([], []));
    }

    public function test_class_report(): void
    {
        $r = Agreement::classReport([0, 0, 1, 2], [0, 1, 1, 2]);
        $this->assertEqualsWithDelta(0.5, $r['classes'][0]['recall'], 1e-9);
        $this->assertEqualsWithDelta(1.0, $r['classes'][0]['precision'], 1e-9);
        $this->assertNotNull($r['macro_f1']);
    }
}
