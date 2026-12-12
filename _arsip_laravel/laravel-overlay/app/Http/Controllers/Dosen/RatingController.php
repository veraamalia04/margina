<?php

namespace App\Http\Controllers\Dosen;

use App\Http\Controllers\Controller;
use App\Models\Assignment;
use App\Models\FinalRating;
use App\Models\HumanRating;
use App\Models\StudentResponse;
use App\Services\AnalysisService;
use App\Services\ReferenceData;
use Illuminate\Http\Request;
use Illuminate\Validation\Rule;

class RatingController extends Controller
{
    public function index(Request $request, Assignment $assignment)
    {
        $assignment->load('indicators');
        $nInd = $assignment->indicators->count();
        $responses = $assignment->responses()
            ->withCount([
                'humanRatings as my_ratings' => fn ($q) => $q->where('rater_id', $request->user()->id),
                'humanRatings as all_ratings',
                'analyses',
            ])->orderBy('participant_code')->get();
        $ref = ReferenceData::reference($assignment);

        return view('dosen.responses.index', [
            'assignment' => $assignment,
            'responses' => $responses,
            'nInd' => $nInd,
            'pending' => collect(array_keys($ref['pending']))->map(fn ($k) => (int) explode('-', $k)[0])->countBy(),
        ]);
    }

    /** Tampilan hasil sistem dan penilaian manusia untuk satu respons (KF-07). */
    public function show(StudentResponse $response)
    {
        $response->load(['assignment.indicators.levels', 'humanRatings.rater', 'finalRatings']);
        $analyses = $response->analyses()->get()->groupBy('method')->map->keyBy('indicator_id');

        return view('dosen.responses.show', compact('response', 'analyses'));
    }

    public function reanalyze(Request $request, StudentResponse $response, AnalysisService $analysis)
    {
        $method = $request->validate(['method' => ['required', Rule::in(['baseline', 'embedding'])]])['method'];
        try {
            $analysis->run($response, $method);
        } catch (\Throwable $e) {
            return back()->withErrors(['method' => 'Analisis gagal: '.$e->getMessage()]);
        }

        return back()->with('status', "Analisis ulang ($method) selesai.");
    }

    /** Form penilaian manusia. Keluaran sistem sengaja tidak ditampilkan agar penilaian tidak bias. */
    public function edit(Request $request, StudentResponse $response)
    {
        $response->load('assignment.indicators.levels');
        $mine = $response->humanRatings()->where('rater_id', $request->user()->id)->pluck('level', 'indicator_id');

        return view('dosen.responses.rate', compact('response', 'mine'));
    }

    public function store(Request $request, StudentResponse $response)
    {
        $indicators = $response->assignment->indicators()->pluck('id');
        $rules = ['levels' => ['required', 'array']];
        foreach ($indicators as $id) {
            $rules["levels.$id"] = ['required', 'integer', 'between:0,2'];
        }
        $data = $request->validate($rules, [
            'levels.*.between' => 'Skor harus bernilai 0, 1, atau 2.',
            'levels.*.required' => 'Setiap indikator wajib dinilai.',
            'levels.*.integer' => 'Skor harus bernilai 0, 1, atau 2.',
        ]);

        foreach ($indicators as $id) {
            HumanRating::updateOrCreate(
                ['response_id' => $response->id, 'indicator_id' => $id, 'rater_id' => $request->user()->id],
                ['level' => (int) $data['levels'][$id]]
            );
        }

        return redirect()->route('dosen.responses.index', $response->assignment_id)->with('status', 'Penilaian tersimpan.');
    }

    /** Penyelesaian perbedaan antarpenilai (adjudikasi). */
    public function adjudicateEdit(StudentResponse $response)
    {
        $response->load(['assignment.indicators.levels', 'humanRatings.rater', 'finalRatings']);
        $byInd = $response->humanRatings->groupBy('indicator_id');
        $disagree = $response->assignment->indicators->filter(
            fn ($i) => ($byInd[$i->id] ?? collect())->count() >= 2 && ($byInd[$i->id])->pluck('level')->unique()->count() > 1
        );

        return view('dosen.responses.adjudicate', compact('response', 'byInd', 'disagree'));
    }

    public function adjudicateStore(Request $request, StudentResponse $response)
    {
        $data = $request->validate([
            'levels' => ['required', 'array'],
            'levels.*' => ['required', 'integer', 'between:0,2'],
            'notes' => ['nullable', 'array'],
            'notes.*' => ['nullable', 'string', 'max:1000'],
        ], ['levels.*.between' => 'Skor harus bernilai 0, 1, atau 2.']);

        $valid = $response->assignment->indicators()->pluck('id')->all();
        foreach ($data['levels'] as $indicatorId => $level) {
            if (! in_array((int) $indicatorId, $valid, true)) {
                continue;
            }
            FinalRating::updateOrCreate(
                ['response_id' => $response->id, 'indicator_id' => (int) $indicatorId],
                ['level' => (int) $level, 'decided_by' => $request->user()->id, 'note' => $data['notes'][$indicatorId] ?? null]
            );
        }

        return redirect()->route('dosen.responses.index', $response->assignment_id)->with('status', 'Keputusan akhir tersimpan.');
    }
}
