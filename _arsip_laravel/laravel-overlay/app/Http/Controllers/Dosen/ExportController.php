<?php

namespace App\Http\Controllers\Dosen;

use App\Http\Controllers\Controller;
use App\Models\Analysis;
use App\Models\Assignment;
use App\Models\HumanRating;
use App\Services\ReferenceData;
use Symfony\Component\HttpFoundation\StreamedResponse;

class ExportController extends Controller
{
    /** KF-09: ekspor data respons dan hasil dalam CSV. Hanya kode partisipan, tanpa identitas. */
    public function __invoke(Assignment $assignment): StreamedResponse
    {
        $assignment->load('indicators');
        $responses = $assignment->responses()->orderBy('participant_code')->get();
        $ids = $responses->pluck('id');
        $analyses = Analysis::whereIn('response_id', $ids)->get()->groupBy(fn ($a) => $a->response_id.'-'.$a->indicator_id);
        $ratings = HumanRating::whereIn('response_id', $ids)->orderBy('rater_id')->get()->groupBy(fn ($r) => $r->response_id.'-'.$r->indicator_id);
        $ref = ReferenceData::reference($assignment)['levels'];

        $safe = fn ($v) => (is_string($v) && $v !== '' && in_array($v[0], ['=', '+', '-', '@', "\t", "\r"], true)) ? "'".$v : $v;

        return response()->streamDownload(function () use ($responses, $assignment, $analyses, $ratings, $ref, $safe) {
            $out = fopen('php://output', 'w');
            fwrite($out, "\xEF\xBB\xBF");
            fputcsv($out, ['kode_partisipan', 'indikator', 'panjang_respons', 'skor_penilai', 'skor_acuan',
                'skor_sistem_baseline', 'skor_sistem_embedding', 'bukti_sistem', 'versi_model', 'respons']);
            foreach ($responses as $r) {
                foreach ($assignment->indicators as $ind) {
                    $key = $r->id.'-'.$ind->id;
                    $a = ($analyses[$key] ?? collect())->keyBy('method');
                    fputcsv($out, [
                        $r->participant_code,
                        $safe($ind->name),
                        mb_strlen($r->content),
                        isset($ratings[$key]) ? $ratings[$key]->pluck('level')->implode(';') : '',
                        $ref[$key] ?? '',
                        $a['baseline']->level ?? '',
                        $a['embedding']->level ?? '',
                        $safe($a['baseline']->evidence ?? ($a['embedding']->evidence ?? '')),
                        ($a['baseline']->model_version ?? '').(isset($a['embedding']) ? ';'.$a['embedding']->model_version : ''),
                        $safe($r->content),
                    ]);
                }
            }
            fclose($out);
        }, 'vera-'.$assignment->id.'-data.csv', ['Content-Type' => 'text/csv; charset=UTF-8']);
    }
}
