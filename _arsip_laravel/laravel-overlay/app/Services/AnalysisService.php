<?php

namespace App\Services;

use App\Models\Analysis;
use App\Models\StudentResponse;

class AnalysisService
{
    public function __construct(private NlpClient $nlp)
    {
    }

    /** Menganalisis satu respons dan menyimpan hasil per indikator (KF-04, KF-05). */
    public function run(StudentResponse $response, ?string $method = null): int
    {
        $method ??= config('vera.default_method');
        $indicators = $response->assignment->indicators()->with('levels')->get();
        if ($indicators->isEmpty()) {
            return 0;
        }

        $out = $this->nlp->analyze($response->content, $indicators, $method);

        foreach ($out['results'] as $r) {
            Analysis::updateOrCreate(
                ['response_id' => $response->id, 'indicator_id' => $r['indicator_id'], 'method' => $method],
                [
                    'level' => (int) $r['level'],
                    'evidence' => $r['evidence'],
                    'confidence' => $r['confidence'],
                    'score_level1' => $r['score_level1'],
                    'score_level2' => $r['score_level2'],
                    'model_version' => $out['model_version'],
                ]
            );
        }

        return count($out['results']);
    }
}
