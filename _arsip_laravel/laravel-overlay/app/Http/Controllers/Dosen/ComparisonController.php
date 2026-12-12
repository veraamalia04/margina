<?php

namespace App\Http\Controllers\Dosen;

use App\Http\Controllers\Controller;
use App\Models\Assignment;
use App\Services\Agreement;
use App\Services\ReferenceData;
use Illuminate\Http\Request;

class ComparisonController extends Controller
{
    /** KF-08: perbandingan hasil sistem dengan data acuan penilaian manusia. */
    public function __invoke(Request $request, Assignment $assignment)
    {
        $method = in_array($request->query('method'), ['baseline', 'embedding'], true) ? $request->query('method') : 'baseline';
        $rows = ReferenceData::pairs($assignment, $method);
        $ref = array_column($rows, 'ref');
        $sys = array_column($rows, 'sys');

        $overall = [
            'n' => count($rows),
            'kappa' => Agreement::weightedKappa($ref, $sys),
            'exact' => Agreement::exactAgreement($ref, $sys),
            'adjacent' => Agreement::adjacentAgreement($ref, $sys),
            'confusion' => Agreement::confusion($ref, $sys),
            'report' => Agreement::classReport($ref, $sys),
        ];

        $perIndicator = [];
        foreach (collect($rows)->groupBy('indicator_id') as $id => $g) {
            $r = $g->pluck('ref')->all();
            $s = $g->pluck('sys')->all();
            $perIndicator[] = [
                'name' => $g->first()['indicator'],
                'n' => count($r),
                'kappa' => Agreement::weightedKappa($r, $s),
                'exact' => Agreement::exactAgreement($r, $s),
                'confusion' => Agreement::confusion($r, $s),
            ];
        }

        [$ra, $rb] = ReferenceData::interRaterPairs($assignment);
        $inter = [
            'n' => count($ra),
            'kappa' => Agreement::weightedKappa($ra, $rb),
            'exact' => Agreement::exactAgreement($ra, $rb),
        ];

        $diff = collect($rows)->filter(fn ($r) => $r['ref'] !== $r['sys'])->values();
        $same = collect($rows)->filter(fn ($r) => $r['ref'] === $r['sys']);
        $lengths = [
            'diff' => $diff->count() ? round($diff->avg('length')) : null,
            'same' => $same->count() ? round($same->avg('length')) : null,
        ];

        $pendingCount = count(ReferenceData::reference($assignment)['pending']);

        return view('dosen.comparison', compact('assignment', 'method', 'overall', 'perIndicator', 'inter', 'diff', 'lengths', 'pendingCount'));
    }
}
